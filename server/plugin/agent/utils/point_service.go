package utils

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
)

// 计费来源/交易类型
const (
	SourceChat      = "agent_chat" // 对话费用来源
	TransactionChat = "对话消耗"       // 交易类型展示名
)

// DeductTokenPoints 对话消费结算（人民币，分）。
// 按会话所属 agent **绑定的模型** 的真实输入价/输出价 × 服务商倍率算金额（billing.LLMCostForModel），
// cachedTokens 为 promptTokens 中缓存命中的部分，按模型 CachedInputRatio 打折计价并入流水（账单透明）。
// 落消费明细（模型名 + token 数 + 金额）。匿名/未配价不扣。best-effort：由调用方吞错，不阻断对话。
func DeductTokenPoints(ctx context.Context, sessionID string, promptTokens, completionTokens, cachedTokens int, remarks string) error {
	_ = ctx
	if promptTokens <= 0 && completionTokens <= 0 {
		return nil
	}

	// 1. 会话 → 组织归属
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}
	if err := global.GVA_DB.Where("session_id = ?", sessionUUID).First(&session).Error; err != nil {
		return fmt.Errorf("获取会话信息失败: %v", err)
	}
	// 匿名会话（对外分享）不结算
	if session.IsAnonymous || session.CreatedBy == nil {
		return nil
	}
	if session.AgentUUID == nil {
		return fmt.Errorf("会话未关联Agent")
	}

	// 2. agent → 绑定模型（含 provider 倍率）
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ?", session.AgentUUID.String()).First(&agent).Error; err != nil {
		return fmt.Errorf("获取Agent信息失败: %v", err)
	}

	// 2.1 结算方 = 「谁在用」所属的企业，而不是「智能体归谁」。
	// 平台预置的通用助手/创作助手等 org_id 都是平台自己的根节点，若按 agent.OrgID 结算，
	// 客户企业员工每次对话都由平台账户买单（生产实测：正心 ai 新的老板对话，账扣在了平台节点 1）。
	// 余额池挂在企业根节点上（子部门余额为 0），故要上溯到使用者所属企业的根节点再扣。
	billingOrgID, err := resolveBillingOrgID(*session.CreatedBy)
	if err != nil {
		return err
	}
	if billingOrgID == 0 {
		return nil // 使用者无企业归属（历史个人账号）：不扣、不留流水，与原先无组织归属口径一致
	}
	// 计费必须用「实际调用的模型」：会话切换过模型(session.LLMID override)优先，否则 agent 绑定的默认模型。
	effectiveLLMID := agent.LlmID
	if session.LLMID != nil && *session.LLMID > 0 {
		effectiveLLMID = session.LLMID
	}
	var llm mmModel.Model
	if err := global.GVA_DB.Where("id = ?", effectiveLLMID).First(&llm).Error; err != nil {
		return fmt.Errorf("获取LLM信息失败: %v", err)
	}
	var prov mmModel.ModelProvider
	if global.GVA_DB.Where("id = ?", llm.ProviderId).First(&prov).Error == nil {
		llm.Provider = prov
	}

	// 3. 按模型真实输入价/输出价 × 倍率算金额（分）
	cents, modelName := mmService.LLMCostForModel(llm, promptTokens, completionTokens, cachedTokens)
	if cents <= 0 {
		return nil // 未配价 / 免费模型：不扣、不留流水
	}

	// 4. 扣费 + 落消费明细
	pointsReq := orgReqModel.PointsRequest{
		OrgNodeId:       billingOrgID,
		Points:          cents,
		TransactionType: TransactionChat,
		OperatorID:      *session.CreatedBy,
		Source:          SourceChat,
		Remarks:         remarks,
		OperatorType:    "user",
		ModelName:       modelName,
		InputTokens:     promptTokens,
		OutputTokens:    completionTokens,
		CachedTokens:    cachedTokens,
		Quantity:        float64(promptTokens + completionTokens),
		Unit:            "token",
	}
	return orgService.Service.Organizational.DeductPoints(pointsReq)
}

// resolveBillingOrgID 结算节点 = 该用户所属企业的根节点。
//
// 为什么不能直接用 sys_users.org_id：余额池只挂在企业根节点上，部门节点余额恒为 0，
// 直接扣部门会让部门里的员工一对话就报「组织积分不足」。
// 返回 0 表示该用户没有企业归属（历史个人账号），调用方据此跳过计费。
func resolveBillingOrgID(userID uint) (uint, error) {
	var user system.SysUser
	if err := global.GVA_DB.Select("id", "org_id").First(&user, userID).Error; err != nil {
		return 0, fmt.Errorf("获取用户组织归属失败: %v", err)
	}
	if user.OrgId == 0 {
		return 0, nil
	}
	companyID, ok := orgService.PermissionService.GetNodeCompanyID(user.OrgId)
	if !ok || companyID == 0 {
		// 缓存未命中（新建节点尚未刷新等）时回落到用户所在节点，宁可扣错层级也不静默漏账；
		// 漏账在流水里查不出来，扣错层级至少有记录可追。
		return user.OrgId, nil
	}
	return companyID, nil
}
