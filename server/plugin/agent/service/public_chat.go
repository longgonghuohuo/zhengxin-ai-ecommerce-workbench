package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	agentutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/utils"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

var PublicChat = new(publicChat)

type publicChat struct{}

// GetPublicAgentInfo 获取公开Agent信息（支持对外发布 token 与旧版 UUID 直链）。
// 返回解析到的 Agent 与对外发布凭证（凭证为 nil 表示旧版 is_public 直链）。
func (s *publicChat) GetPublicAgentInfo(shareCode string) (*model.Agent, *model.AgentShare, error) {
	share, agent, err := Service.AgentShare.ResolvePublicAgent(shareCode)
	if err != nil {
		return nil, nil, err
	}
	return agent, share, nil
}

// CreatePublicSession 为匿名用户创建会话（创建前做完整访问校验：口令/有效期/调用上限）。
func (s *publicChat) CreatePublicSession(req request.PublicCreateSessionRequest) (string, error) {
	share, agent, err := Service.AgentShare.ValidateAccess(req.ShareCode, req.Password)
	if err != nil {
		return "", err
	}

	// 创建会话（统一用解析到的真实 Agent UUID，绑定来源发布凭证）
	sessionUUID := uuid.New()
	sessionIDStr := sessionUUID.String()
	agentUUID := agent.UUID
	tenantID, orgID, err := resolveAgentEnterpriseScope(&agentUUID)
	if err != nil {
		return "", err
	}

	session := &model.AgentSession{
		SessionID:   &sessionUUID,
		AgentUUID:   &agentUUID,
		EndUserID:   &req.EndUserID,
		IsAnonymous: true,
		CreatedBy:   nil, // 匿名用户没有登录用户ID
		TenantID:    &tenantID,
		OrgID:       &orgID,
	}
	if share != nil {
		session.ShareID = &share.ID
	}

	if err := global.GVA_DB.Create(session).Error; err != nil {
		return "", fmt.Errorf("创建会话失败: %v", err)
	}

	return sessionIDStr, nil
}

// GetPublicSessions 获取匿名用户的会话列表
func (s *publicChat) GetPublicSessions(req request.PublicGetSessionsRequest) ([]model.AgentSession, error) {
	_, agent, err := Service.AgentShare.ResolvePublicAgent(req.ShareCode)
	if err != nil {
		return nil, err
	}

	sessions := make([]model.AgentSession, 0)
	err = global.GVA_DB.Where("agent_uuid = ? AND end_user_id = ? AND is_anonymous = ?",
		agent.UUID, req.EndUserID, true).
		Order("created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, fmt.Errorf("获取会话列表失败: %v", err)
	}

	return sessions, nil
}

// GetPublicMessages 获取会话消息历史
func (s *publicChat) GetPublicMessages(req request.PublicGetMessagesRequest) ([]model.AgentMessage, error) {
	// 验证会话属于该匿名用户
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(req.SessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	err = global.GVA_DB.Where("session_id = ? AND end_user_id = ? AND is_anonymous = ?",
		sessionUUID, req.EndUserID, true).First(&session).Error
	if err != nil {
		return nil, errors.New("会话不存在或无权访问")
	}

	messages := make([]model.AgentMessage, 0)
	err = global.GVA_DB.Where("session_id = ?", sessionUUID).
		Order("created_at ASC").
		Find(&messages).Error
	if err != nil {
		return nil, fmt.Errorf("获取消息历史失败: %v", err)
	}

	return messages, nil
}

// GetSharedByNickName 按会话创建者查询分享者昵称（用于前端「Shared by xxx」），查不到时返回空串。
func (s *publicChat) GetSharedByNickName(createdBy uint) string {
	var u struct{ NickName string }
	if err := global.GVA_DB.Table("sys_users").Select("nick_name").
		Where("id = ?", createdBy).Scan(&u).Error; err != nil {
		return ""
	}
	return u.NickName
}

// ValidatePublicChatRequest 验证公开聊天请求
func (s *publicChat) ValidatePublicChatRequest(req request.PublicChatRequest) (*model.AgentSession, *model.Agent, error) {
	// 验证会话属于该匿名用户
	var session model.AgentSession
	sessionUUID, err := agentuuid.Parse(req.SessionID, "sessionID")
	if err != nil {
		return nil, nil, err
	}

	err = global.GVA_DB.Where("session_id = ? AND end_user_id = ? AND is_anonymous = ?",
		sessionUUID, req.EndUserID, true).First(&session).Error
	if err != nil {
		return nil, nil, errors.New("会话不存在或无权访问")
	}
	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return nil, nil, errors.New("会话未关联公开Agent")
	}

	// 会话来自对外发布凭证：复验凭证仍有效（停用/过期/超限时立即拦截）。
	if session.ShareID != nil {
		var share model.AgentShare
		if err := global.GVA_DB.First(&share, *session.ShareID).Error; err != nil {
			return nil, nil, errors.New("分享链接不存在")
		}
		if share.IsRevoked() {
			return nil, nil, errors.New("该分享链接已停用")
		}
		if share.IsExpired() {
			return nil, nil, errors.New("该分享链接已过期")
		}
		if share.ReachedLimit() {
			return nil, nil, errors.New("该分享链接调用次数已达上限")
		}
	}

	// 获取Agent信息：凭证型会话由 share 授权(不要求 is_public)，旧版直链仍要求 is_public。
	agentQuery := global.GVA_DB.Where("uuid::text = ?", session.AgentUUID.String())
	if session.ShareID == nil {
		agentQuery = agentQuery.Where("is_public = ?", true)
	}
	var agent model.Agent
	err = agentQuery.
		Preload("LLM").
		Preload("KBs").
		Preload("McpServers").
		First(&agent).Error
	if err != nil {
		return nil, nil, errors.New("Agent不存在或未开放公开访问")
	}

	return &session, &agent, nil
}

// PublicAgentSSEHandler 公开聊天SSE处理（匿名用户）
func PublicAgentSSEHandler(c *gin.Context, req request.PublicChatRequest) {
	// 验证请求
	session, _, err := PublicChat.ValidatePublicChatRequest(req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if session.OrgID == nil {
		c.JSON(503, gin.H{"error": "检查组织积分失败: 公开会话缺少组织上下文"})
		return
	}
	if _, err := orgService.RequirePositiveAIBalance(c.Request.Context(), *session.OrgID); err != nil {
		status := 503
		if errors.Is(err, orgService.ErrOrgPointsDepleted) {
			status = 402
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	// 凭证型会话：原子消费一次调用额度（达上限拒绝），实现「调用次数上限」控制。
	if session.ShareID != nil {
		if err := Service.AgentShare.ConsumeCall(*session.ShareID); err != nil {
			c.JSON(403, gin.H{"error": err.Error()})
			return
		}
	}

	// 初始化SSE
	srw, ok := agent_builder.NewSSEResponseWriter(c.Writer)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	// 获取历史消息
	oldMsgs, _ := AgentMessage.GetHistory(c, req.SessionID, 10)
	// 与内部聊天链路一致：归一化历史（文件URL转文本 + 保证 Content/MultiContent 互斥），
	// 否则历史中的「双字段」消息会让 openai 客户端报 "can't use both Content and MultiContent"。
	agent_builder.ProcessHistoryMessages(ctx, oldMsgs)

	// 获取Agent配置
	runtimeConfig, err := agent_builder.GetAgentConfig(ctx, session.AgentUUID.String())
	if err != nil {
		srw.SendEventHelper(ctx, req.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("获取代理配置失败: %v", err)})
		return
	}

	// 开场变量：与内部聊天一致——首条消息带的值持久化到会话，每轮渲染提示词 {{key}}。
	// 公开页有开场表单，但用户可能跳过非必填项；追加变量协议让模型能推断/追问兜底。
	sessionVars := resolveSessionVariables(ctx, req.SessionID, req.Variables)
	runtimeConfig.ApplyVariables(sessionVars)
	if len(runtimeConfig.Variables) > 0 {
		runtimeConfig.SystemPrompt += agent_builder.BuildVariablesProtocol(runtimeConfig.Variables, sessionVars)
	}

	// 注入交付纪律：思考只规划不打草稿、多交付物逐个完成且每步间汇报进展。
	runtimeConfig.SystemPrompt += agent_builder.DeliveryDisciplinePrompt
	runtimeConfig.SystemPrompt += agent_builder.ToneBaselinePrompt

	// 运行环境注入：公开页无联网开关，web_search 默认挂载，恒按开启注入日期+搜索纪律。
	runtimeConfig.SystemPrompt += agent_builder.BuildRuntimeEnvPrompt(true)

	// 调试日志
	global.GVA_LOG.Info("公开Agent配置",
		zap.String("sessionID", req.SessionID),
		zap.Uint("llmID", runtimeConfig.LLMID),
		zap.String("endUserID", req.EndUserID))

	// 获取代理工具
	toolsList, err := tools.GetAgentTools(
		ctx,
		runtimeConfig.KnowledgeIDs,
		runtimeConfig.McpIDs,
		runtimeConfig.SkillNames,
		runtimeConfig.ImageGenLLMID,
		runtimeConfig.WorkflowIDs,
		runtimeConfig.EnableUI,
	)
	if err != nil {
		srw.SendEventHelper(ctx, req.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("获取工具失败: %v", err)})
		return
	}
	defer tools.CleanupTools(toolsList.Tools)

	// 注入 save_variables 工具(仅当 agent 定义了变量)：模型推断出变量值后落库到会话。
	if len(runtimeConfig.Variables) > 0 {
		toolsList.Tools = append(toolsList.Tools, buildSaveVariablesTool(req.SessionID, runtimeConfig.Variables))
	}

	// render_ui 换成会话感知版本：question 走提问面板，其余大块 UI 作为「造物」进右侧面板。
	replaceRenderUITool(ctx, toolsList.Tools, req.SessionID)

	// 生图计费：谁分享的扣谁积分——分享记录归属(share.CreatedBy/OrgID)优先，
	// 旧版 is_public 直链回落 agent 归属(与对话消耗按 agent.OrgID 的口径一致)。
	// 只带计费身份，不开 @主体/artifact(防匿名访客消费分享者组织资产)。
	billUserID, billOrgID := agentBillingIdentity(session.AgentUUID.String())
	if session.ShareID != nil {
		var share model.AgentShare
		if err := global.GVA_DB.Select("created_by", "org_id").First(&share, *session.ShareID).Error; err == nil && share.CreatedBy > 0 {
			billUserID = share.CreatedBy
			if share.OrgID != nil {
				billOrgID = *share.OrgID
			}
		}
	}
	replaceImageGeneratorToolBilling(ctx, toolsList.Tools, billUserID, billOrgID)

	// 修复工具schema
	toolsList = agent_builder.FixToolSchemas(ctx, toolsList)

	// 处理用户输入内容
	originalMessage, processedMessage := agent_builder.ProcessUserContent(ctx, req.Content, req.SessionID, srw)

	// 视觉转述桥：主模型不识图时把历史+当轮的图片转述成文字，保证对话不断流。
	agent_builder.BridgeVisionMessages(ctx, runtimeConfig.LLMID, append(append([]*schema.Message{}, oldMsgs...), processedMessage))
	// 保存原始用户消息到数据库
	AgentMessage.SaveAgentMessage(ctx, req.SessionID, originalMessage)

	// 更新会话函数
	updateSessionFunc := func(ctx context.Context, reqUpdate interface{}) error {
		if updateReq, ok := reqUpdate.(request.AgentSessionUpdate); ok {
			return AgentSession.UpdateAgentSession(c, updateReq)
		}
		if reqMap, ok := reqUpdate.(map[string]*string); ok {
			return AgentSession.UpdateAgentSession(c, request.AgentSessionUpdate{
				SessionID: reqMap["SessionID"],
				Title:     reqMap["Title"],
			})
		}
		return fmt.Errorf("无效的更新请求类型")
	}

	// Eino ADK 为唯一运行时：构建 ADK 主 agent 并通过 runner 流式处理。
	global.GVA_LOG.Info("公开聊天使用 ADK 运行时", zap.String("sessionID", req.SessionID))
	adkModel := agent_builder.NewChatModelWithConfig(ctx, runtimeConfig.LLMID, runtimeConfig.ModelConfig, req.ReasoningMode)
	adkAgent, err := agent_builder.BuildADKAgent(ctx, agent_builder.ADKAgentParams{
		Name:           "nuwa-agent",
		Model:          adkModel,
		Tools:          toolsList.Tools,
		ReturnDirectly: map[string]bool{"image_generator": true, "ask_question": true},
		SystemPrompt:   runtimeConfig.SystemPrompt,
		History:        oldMsgs,
	})
	if err != nil {
		global.GVA_LOG.Error("创建ADK代理失败", zap.Error(err))
		srw.SendEventHelper(ctx, req.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("创建代理失败: %v", err)})
		return
	}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: adkAgent, EnableStreaming: true})
	iter := runner.Run(ctx, []adk.Message{processedMessage})
	if err := agent_builder.HandleADKAgentStreamWithHost(
		ctx,
		req.SessionID,
		"nuwa-agent",
		srw,
		iter,
		AgentMessage.SaveAgentMessage,
		AgentMessage.UpdateMessageReasoning,
		AgentMessage.SaveLastToolCalls,
		AgentMessage.SaveMessageSteps,
		AgentMessage.Summary,
		updateSessionFunc,
		agentutils.DeductTokenPoints,
		// 多 agent：交接标记落库（单 agent 不会触发 transfer，行为不变）
		AgentMessage.SaveAgentTransferMarker,
	); err != nil {
		global.GVA_LOG.Error("ADK事件流处理失败", zap.Error(err), zap.String("sessionID", req.SessionID))
	}
}
