package service

import (
	"context"
	"errors"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

// inputGuidePromptMaxRunes 送给快速模型的系统提示词截断上限（引导只需要抓「要什么输入」，全文没必要）。
const inputGuidePromptMaxRunes = 6000

// GenerateInputGuide 用快速模型生成「输入引导」——用户选中该智能体后，聊天输入框的 placeholder。
// 目标是让用户不用想就知道第一条消息发什么：点名要哪些信息、给一个具体示例。
// 与 GenerateCapability 同范式（编辑页系统提示词变更后自动调用 + 批量补全共用）。
func (s *agt) GenerateInputGuide(ctx context.Context, name, description, systemPrompt string) (string, error) {
	prompt := strings.TrimSpace(systemPrompt)
	if prompt == "" {
		return "", errors.New("系统提示词为空")
	}
	if r := []rune(prompt); len(r) > inputGuidePromptMaxRunes {
		prompt = string(r[:inputGuidePromptMaxRunes])
	}

	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	if n := strings.TrimSpace(name); n != "" {
		sb.WriteString("智能体名称：" + n + "\n")
	}
	if d := strings.TrimSpace(description); d != "" {
		sb.WriteString("智能体简介：" + d + "\n")
	}
	sb.WriteString("系统提示词：\n" + prompt)

	out, err := chatModel.Generate(ctx, []*schema.Message{
		{
			Role: schema.System,
			Content: "你为一个 AI 智能体的聊天输入框写 placeholder 输入引导，告诉用户第一条消息该发什么。要求：" +
				"1) 简体中文一句话，30~60 字，不换行；" +
				"2) 以动作开头（如「发我」「贴上」「描述」），点名该智能体需要用户提供的关键信息项；" +
				"3) 结尾用「如：…」带一个具体到能直接照抄的极简示例；" +
				"4) 只要智能体推断不出来的信息，不写「请输入您的问题」这类废话；" +
				"5) 直接输出引导文本本身，不要引号、前缀或解释。",
		},
		{Role: schema.User, Content: sb.String()},
	})
	if err != nil {
		return "", err
	}
	guide := strings.TrimSpace(out.Content)
	if guide == "" {
		return "", errors.New("生成结果为空")
	}
	return guide, nil
}

// BackfillInputGuideItem 批量补全的单条结果（成功带 guide，失败带 error，逐条留痕不吞错）。
type BackfillInputGuideItem struct {
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
	Guide string `json:"guide,omitempty"`
	Error string `json:"error,omitempty"`
}

// BackfillInputGuideResult 批量补全汇总。
type BackfillInputGuideResult struct {
	Total   int                      `json:"total"`   // 待补全的智能体数（启用 + 缺引导 + 有系统提示词）
	Filled  int                      `json:"filled"`  // 本次生成并写入
	Skipped int                      `json:"skipped"` // 无系统提示词，无法生成
	Failed  int                      `json:"failed"`  // 生成或写入失败
	Items   []BackfillInputGuideItem `json:"items"`
}

// BackfillInputGuides 给所有「缺输入引导」的启用智能体批量生成（仅超管）。
// 已有引导的一律不覆盖——幂等可重跑；单条失败不阻断整批，逐条记录原因。
func (s *agt) BackfillInputGuides(c *gin.Context) (*BackfillInputGuideResult, error) {
	if !orgService.Service.Organizational.IsSuperAdmin(c) {
		return nil, errors.New("仅超级管理员可批量补全输入引导")
	}
	// 与请求断连解耦：生产 50+ agent 整批可达数分钟，前端 100s 超时断连会取消 request context，
	// 剩余条目将全部以误导性错误记失败。批量补全幂等且逐条落库，断连后继续跑完并以日志兜底汇总。
	return s.runInputGuideBackfill(context.WithoutCancel(c.Request.Context()))
}

// runInputGuideBackfill 批量补全的纯 context 实现：给所有「启用 + 缺引导 + 有系统提示词」的智能体逐个生成。
// 已有引导一律不覆盖（幂等可重跑）；单条失败不阻断整批，逐条记录原因并留痕。
// 供 API 层（BackfillInputGuides，鉴权后调用）与开机一次性种子（SeedInputGuidesIfMissing）共用。
func (s *agt) runInputGuideBackfill(ctx context.Context) (*BackfillInputGuideResult, error) {
	var agents []model.Agent
	if err := global.GVA_DB.
		Where("status = 1 AND (input_guide IS NULL OR btrim(input_guide) = '')").
		Order("id ASC").
		Find(&agents).Error; err != nil {
		return nil, err
	}

	result := &BackfillInputGuideResult{Total: len(agents), Items: make([]BackfillInputGuideItem, 0, len(agents))}
	for i := range agents {
		a := &agents[i]
		item := BackfillInputGuideItem{UUID: a.UUID.String()}
		if a.Name != nil {
			item.Name = *a.Name
		}

		sysPrompt := ""
		if a.SystemPrompt != nil {
			sysPrompt = strings.TrimSpace(*a.SystemPrompt)
		}
		if sysPrompt == "" {
			result.Skipped++
			item.Error = "无系统提示词，跳过"
			result.Items = append(result.Items, item)
			continue
		}

		name, desc := "", ""
		if a.Name != nil {
			name = *a.Name
		}
		if a.Description != nil {
			desc = *a.Description
		}
		guide, err := s.GenerateInputGuide(ctx, name, desc, sysPrompt)
		if err != nil {
			result.Failed++
			item.Error = err.Error()
			result.Items = append(result.Items, item)
			global.GVA_LOG.Warn("补全输入引导失败",
				zap.String("agentUUID", a.UUID.String()), zap.String("name", name), zap.Error(err))
			continue
		}
		if err := global.GVA_DB.Model(&model.Agent{}).
			Where("id = ?", a.ID).
			Update("input_guide", guide).Error; err != nil {
			result.Failed++
			item.Error = "写入失败: " + err.Error()
			result.Items = append(result.Items, item)
			global.GVA_LOG.Warn("写入输入引导失败",
				zap.String("agentUUID", a.UUID.String()), zap.String("name", name), zap.Error(err))
			continue
		}
		result.Filled++
		item.Guide = guide
		result.Items = append(result.Items, item)
	}
	// 客户端可能已超时断连收不到响应：汇总必须落日志，保证结果可追溯
	global.GVA_LOG.Info("批量补全输入引导完成",
		zap.Int("total", result.Total), zap.Int("filled", result.Filled),
		zap.Int("skipped", result.Skipped), zap.Int("failed", result.Failed))
	return result, nil
}

// SeedInputGuidesIfMissing 开机一次性补全存量智能体的输入引导（幂等，异步，不阻塞启动）。
// 一次性闸：只要库里已有任一智能体填过输入引导，就认定「已补全过」，直接返回——
// 无需额外标记表，天然满足：首次部署自动补全、全部失败下次启动可重试、
// 管理员日后手动清空某条引导不会被重新刷上（此时闸已因其它引导存在而关闭）。
// 生成走快速模型，逐条落库并留痕；失败只降级为通用占位文案，不阻断任何业务。
func (s *agt) SeedInputGuidesIfMissing() {
	if global.GVA_DB == nil {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.GVA_LOG.Error("输入引导开机种子 panic", zap.Any("recover", r))
			}
		}()

		var seeded int64
		if err := global.GVA_DB.Model(&model.Agent{}).
			Where("input_guide IS NOT NULL AND btrim(input_guide) <> ''").
			Count(&seeded).Error; err != nil {
			global.GVA_LOG.Warn("检查输入引导种子状态失败，跳过本次开机补全", zap.Error(err))
			return
		}
		if seeded > 0 {
			return // 已补全过（含人工编辑），一次性闸关闭
		}

		var pending int64
		if err := global.GVA_DB.Model(&model.Agent{}).
			Where("status = 1 AND (input_guide IS NULL OR btrim(input_guide) = '')").
			Count(&pending).Error; err != nil {
			global.GVA_LOG.Warn("统计待补全输入引导失败，跳过本次开机补全", zap.Error(err))
			return
		}
		if pending == 0 {
			return
		}

		global.GVA_LOG.Info("开机一次性补全存量智能体输入引导", zap.Int64("pending", pending))
		if _, err := s.runInputGuideBackfill(context.Background()); err != nil {
			global.GVA_LOG.Warn("开机补全输入引导失败", zap.Error(err))
		}
	}()
}
