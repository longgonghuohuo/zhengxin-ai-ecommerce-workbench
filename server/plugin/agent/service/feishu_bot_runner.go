package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/utils"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

// RunBotChatTurn 跑一轮机器人对话（通道无关：飞书/企业微信等都复用）。非流式但支持 emit 增量回调。
//
// 与后台 SSE 主链路(runADKChat)同源：会话归属项目 → host = 项目组长 + 团队专家(SetSubAgents)；
// 否则 → 单 agent。复用同一套配置/工具/编排装配，仅把「SSE 桥」换成 emit 回调，并直接落库消息。
// ctx 必须是脱离请求生命周期的后台 ctx（worker 里已是）。
func RunBotChatTurn(ctx context.Context, sessionID, userText string, emit func(delta string)) (fullContent string, usage *schema.TokenUsage, err error) {
	var session model.AgentSession
	if err := global.GVA_DB.WithContext(ctx).Select("org_id").Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		return "", nil, fmt.Errorf("检查组织积分失败: 获取机器人会话失败: %w", err)
	}
	if session.OrgID == nil {
		return "", nil, fmt.Errorf("检查组织积分失败: 机器人会话缺少组织上下文")
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *session.OrgID); err != nil {
		return "", nil, err
	}

	// 1) 解析运行配置：项目会话用组长配置；否则用 agent 配置。
	var runtimeConfig agent_builder.RuntimeConfig
	var agentUUID string
	if leaderCfg, isProject := Project.GetSessionLeaderConfig(ctx, sessionID); isProject {
		if leaderCfg.LLMID == 0 {
			return "", nil, errFeishu("项目未配置组长模型，请在项目设置里为组长选择一个 LLM")
		}
		runtimeConfig = agent_builder.RuntimeConfig{
			LLMID:        leaderCfg.LLMID,
			SystemPrompt: leaderCfg.SystemPrompt,
			AgentName:    strings.TrimSpace(leaderCfg.ProjectName + " 组长"),
		}
	} else {
		agentUUID = feishuSessionAgentUUID(ctx, sessionID)
		if agentUUID == "" {
			return "", nil, errFeishu("会话未关联 agent")
		}
		runtimeConfig, err = agent_builder.GetAgentConfig(ctx, agentUUID)
		if err != nil {
			return "", nil, err
		}
		// 机器人通道无开场填写入口：按会话已存值(如有)/默认值渲染开场变量，避免 {{key}} 裸漏给模型。
		runtimeConfig.ApplyVariables(resolveSessionVariables(ctx, sessionID, nil))
	}

	// 2) 注入项目上下文（项目指令+记忆进 prompt，项目知识库并入检索）；非项目会话原样返回。
	runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt = Project.MergeContext(
		ctx, sessionID, runtimeConfig.KnowledgeIDs, runtimeConfig.SystemPrompt,
	)

	// 3) 历史（最近 10 条，text 化）
	oldMsgs := feishuSessionHistory(ctx, sessionID, 10)

	// 4) 工具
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
		return "", nil, err
	}
	defer tools.CleanupTools(toolsList.Tools)

	// 生图计费：机器人通道扣 agent 归属人/归属组织(谁把 agent 接出去谁买单)；
	// 项目会话(agentUUID 为空)与无组织归属保持不计费，与对话消耗口径一致。
	billUserID, billOrgID := agentBillingIdentity(agentUUID)
	replaceImageGeneratorToolBilling(ctx, toolsList.Tools, billUserID, billOrgID)

	toolsList = agent_builder.FixToolSchemas(ctx, toolsList)

	// 5) 模型
	model := agent_builder.NewChatModelWithConfig(ctx, runtimeConfig.LLMID, runtimeConfig.ModelConfig, "")

	// 6) 编排判定（项目专家），与 runADKChat 一致
	subAgentUUIDs := mergeSubAgentUUIDs(agentUUID, nil, Project.GetSessionProjectMemberUUIDs(ctx, sessionID))
	isOrchestrating := len(subAgentUUIDs) > 0

	systemPrompt := runtimeConfig.SystemPrompt
	if isOrchestrating {
		systemPrompt = appendOrchestratorDirective(systemPrompt, resolveExpertNames(ctx, subAgentUUIDs))
	}
	hostName := mainAgentName(runtimeConfig.AgentName)
	// 与 adk_chat.go 同口径：0 会落到 eino 缺省的 20，长流程会被 exceeds max iterations 截断。
	maxIterations := singleAgentMaxIterations
	if isOrchestrating {
		maxIterations = orchestratorMaxIterations
	}

	mainAgent, buildErr := agent_builder.BuildADKAgent(ctx, agent_builder.ADKAgentParams{
		Name:           hostName,
		Description:    mainAgentDescription(runtimeConfig.AgentName),
		Model:          model,
		Tools:          toolsList.Tools,
		ReturnDirectly: map[string]bool{"image_generator": true},
		SystemPrompt:   systemPrompt,
		History:        oldMsgs,
		MaxIterations:  maxIterations,
	})
	if buildErr != nil {
		return "", nil, buildErr
	}

	var runnerAgent adk.Agent = mainAgent
	if isOrchestrating {
		var projectKBIDs []uint
		if projCtx, projErr := Project.GetSessionProjectContext(ctx, sessionID); projErr == nil {
			projectKBIDs = projCtx.KnowledgeIDs
		}
		subAgents, subTools := buildSubAgents(ctx, sessionID, agentUUID, hostName, subAgentUUIDs, projectKBIDs, oldMsgs)
		defer tools.CleanupTools(subTools)
		if len(subAgents) > 0 {
			if wrapped, setErr := adk.SetSubAgents(ctx, mainAgent, subAgents); setErr != nil {
				global.GVA_LOG.Error("飞书机器人配置多Agent失败，回退单Agent", zap.Error(setErr), zap.String("sessionID", sessionID))
			} else {
				runnerAgent = wrapped
			}
		}
	}

	// 7) 落库用户消息
	userMsg := &schema.Message{Role: schema.User, Content: userText}
	AgentMessage.SaveAgentMessage(ctx, sessionID, userMsg)

	// 8) 运行 + 消费（emit 增量；usage 取末帧）
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: runnerAgent, EnableStreaming: true})
	iter := runner.Run(ctx, []adk.Message{userMsg})
	fullContent, usage = consumeADKForText(ctx, iter, emit)

	// 9) 落库助手消息 + 扣分（真实 token，有则扣）+ 异步项目记忆
	if strings.TrimSpace(fullContent) != "" {
		AgentMessage.SaveAgentMessage(ctx, sessionID, agent_builder.CreateAssistantMessage(fullContent))
	}
	if usage != nil && usage.TotalTokens > 0 {
		if derr := utils.DeductTokenPoints(ctx, sessionID, usage.PromptTokens, usage.CompletionTokens, usage.PromptTokenDetails.CachedTokens, "飞书机器人对话"); derr != nil {
			global.GVA_LOG.Warn("飞书机器人扣费失败", zap.Error(derr), zap.String("sessionID", sessionID))
		}
	}
	Project.AutoExtractMemoryAsync(sessionID)

	return fullContent, usage, nil
}

// feishuSessionAgentUUID 读会话绑定的 agent uuid（非项目会话用）。
func feishuSessionAgentUUID(ctx context.Context, sessionID string) string {
	var row struct{ AgentUUID *string }
	if err := global.GVA_DB.WithContext(ctx).
		Table("agent_sessions").
		Select("agent_uuid::text as agent_uuid").
		Where("session_id = ?", sessionID).
		Scan(&row).Error; err != nil || row.AgentUUID == nil {
		return ""
	}
	return strings.TrimSpace(*row.AgentUUID)
}

// feishuSessionHistory 读最近历史并 text 化（飞书入站只接文本，历史按文本足够）。
func feishuSessionHistory(ctx context.Context, sessionID string, limit int) []*schema.Message {
	raw, err := AgentMessage.GetHistoryRaw(ctx, sessionID, limit)
	if err != nil {
		return nil
	}
	out := make([]*schema.Message, 0, len(raw))
	for _, m := range raw {
		role, _ := getStringFromMap(m, "role")
		if role == "" {
			continue
		}
		content, _ := getStringFromMap(m, "content")
		if strings.TrimSpace(content) == "" {
			// 退化：从 multi_content 抽文本
			if parts, ok := getSliceFromMap(m, "multi_content", "multiContent"); ok {
				var sb strings.Builder
				for _, p := range parts {
					if pm, ok := p.(map[string]interface{}); ok {
						if t, _ := pm["type"].(string); t == "text" {
							if txt, _ := pm["text"].(string); txt != "" {
								sb.WriteString(txt)
							}
						}
					}
				}
				content = sb.String()
			}
		}
		if strings.TrimSpace(content) == "" {
			continue
		}
		out = append(out, &schema.Message{Role: schema.RoleType(role), Content: content})
	}
	return out
}

// feishuError 轻量错误类型，便于上层判断（这里仅用作 message 载体）。
type feishuError struct{ msg string }

func (e *feishuError) Error() string { return e.msg }
func errFeishu(msg string) error     { return &feishuError{msg: msg} }
