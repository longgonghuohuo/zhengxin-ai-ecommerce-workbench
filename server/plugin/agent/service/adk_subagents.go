package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	"go.uber.org/zap"
)

// buildSubAgents 根据一组子 Agent UUID 构建 []adk.Agent，供 adk.SetSubAgents 使用。
//
// 约定（见任务说明）：
//   - 只展开一层：不读取子 agent 自己的 SubAgentUUIDs，避免多级 handoff 与环。
//   - 防自引用：跳过 parentUUID 自身。
//   - 去重：同一 UUID 只构建一次。
//   - 不存在/构建失败：记日志后跳过，不影响主链路（不返回 error）。
//   - Name 全树唯一：用 子agent名 + "-" + UUID 前 8 位。
//   - Description：用子 agent 的 name/description（systemPrompt 摘要兜底），供主管 LLM 路由决策。
//
// history 为主会话的历史消息，会注入每个子 agent，让专家接管本轮时仍能看到此前的对话上下文
// （与主管 agent 共享同一份历史，保证多轮对话连贯）。
//
// projectKBIDs 为会话所属项目的「项目级知识库」ID（组长已通过 MergeContext 拿到）。这里把它并入
// 每个专家自己的知识库，让专家也能检索项目级知识——否则专家只看得到自己绑定的 KB，拿不到项目共享资料。
//
// 返回构建好的子 agent 列表，以及它们各自持有的工具（toolsToCleanup）。
// 调用方必须 defer tools.CleanupTools(toolsToCleanup) 以释放 MCP 等外部连接，避免泄漏。
func buildSubAgents(ctx context.Context, sessionID string, parentUUID string, hostName string, subAgentUUIDs []string, projectKBIDs []uint, history []*schema.Message) (subAgents []adk.Agent, toolsToCleanup []tool.BaseTool) {
	if len(subAgentUUIDs) == 0 {
		return nil, nil
	}

	// 会话变量池：群聊(项目多agent)里组长/专家共享同一份会话变量值，
	// 各专家按自己定义的变量 key 匹配渲染 —— 变量在成员间按 key 传递。
	sessionVars := resolveSessionVariables(ctx, sessionID, nil)

	parentNormalized := strings.ToLower(strings.TrimSpace(parentUUID))
	seen := make(map[string]struct{}, len(subAgentUUIDs))
	// 子 agent 名称必须用「干净的 agent 名」——主管 LLM 调 transfer_to_agent 时按这个名字找人，
	// 不能带 uuid 后缀（否则 LLM 用干净名调用 → ADK 找不到 → 交接失败）。仅在重名时加序号消歧。
	usedNames := make(map[string]int)

	for _, rawUUID := range subAgentUUIDs {
		uuidStr := strings.ToLower(strings.TrimSpace(rawUUID))
		if uuidStr == "" {
			continue
		}
		// 防自引用
		if uuidStr == parentNormalized {
			global.GVA_LOG.Warn("跳过自引用子Agent", zap.String("uuid", uuidStr))
			continue
		}
		// 去重
		if _, ok := seen[uuidStr]; ok {
			continue
		}
		seen[uuidStr] = struct{}{}

		// 1) 子 agent 的运行时配置（不读取其 SubAgentUUIDs —— 只展开一层）
		subCfg, err := agent_builder.GetAgentConfig(ctx, uuidStr)
		if err != nil {
			global.GVA_LOG.Warn("加载子Agent配置失败，跳过", zap.String("uuid", uuidStr), zap.Error(err))
			continue
		}
		// 专家的开场变量：用会话共享变量池渲染(按 key 匹配)，池里没有的按默认值兜底。
		subCfg.ApplyVariables(sessionVars)

		// 2) 子 agent 各自独立的工具集（知识库/MCP/技能/图像生成）
		//    把项目级知识库并入专家自己的 KB（去重），让专家也能检索项目共享资料。
		subTools, err := tools.GetAgentTools(
			ctx,
			mergeKBIDs(subCfg.KnowledgeIDs, projectKBIDs),
			subCfg.McpIDs,
			subCfg.SkillNames,
			subCfg.ImageGenLLMID,
			subCfg.WorkflowIDs,
			subCfg.EnableUI,
		)
		if err != nil {
			global.GVA_LOG.Warn("加载子Agent工具失败，跳过", zap.String("uuid", uuidStr), zap.Error(err))
			continue
		}
		// 专家也能产出 artifact(渲染在右侧面板)；与组长共享同一会话的版本栈。
		subTools.Tools = append(subTools.Tools, buildArtifactTool(sessionID))
		// render_ui 换成会话感知版本：question 走提问面板，其余大块 UI 作为「造物」进右侧面板。
		replaceRenderUITool(ctx, subTools.Tools, sessionID)
		// image_generator 同样换成会话感知版(与组长一致)：@主体按组织解析、按用户/组织计费。
		// 身份从 ctx 取(chat.go WithUserScope 注入)；无身份的通道 → 0，等价通用版。
		subUserID, subOrgID := tools.UserIdentityFromCtx(ctx)
		replaceImageGeneratorTool(ctx, subTools.Tools, sessionID, subUserID, subOrgID)

		// 专家定义了变量时：追加变量协议(推断→save_variables 落库→全群按 key 共享)，
		// 并挂 save_variables 工具；确定不了的由专家用 render_ui question 卡片问用户。
		if len(subCfg.Variables) > 0 {
			subCfg.SystemPrompt += agent_builder.BuildVariablesProtocol(subCfg.Variables, sessionVars)
			subTools.Tools = append(subTools.Tools, buildSaveVariablesTool(sessionID, subCfg.Variables))
		}

		// 专家与组长共享同一会话的 artifact 版本栈：同样注入交付纪律(正文优先/反拖延)与
		// 已有 artifacts 当前内容——否则专家跨轮修改一样「失明」(update 必失败 → 盲 rewrite)。
		subCfg.SystemPrompt += agent_builder.DeliveryDisciplinePrompt
		subCfg.SystemPrompt += agent_builder.ToneBaselinePrompt
		subCfg.SystemPrompt += Service.Artifact.BuildContextPrompt(ctx, sessionID)

		// 3) 子 agent 各自独立的工具调用模型
		subModel := agent_builder.NewChatModelWithConfig(
			ctx,
			subCfg.LLMID,
			subCfg.ModelConfig,
			agent_builder.ReasoningModeOff,
		)

		// 4) 构建 ADK 子 agent（Name=干净 agent 名，供主管 LLM transfer_to_agent 精确匹配；Description 供路由）
		subName := uniqueSubAgentName(subCfg.AgentName, usedNames)
		subAgent, err := agent_builder.BuildADKAgent(ctx, agent_builder.ADKAgentParams{
			Name:        subName,
			Description: subAgentDescription(subCfg),
			Model:       subModel,
			Tools:       subTools.Tools,
			ReturnDirectly: map[string]bool{
				"image_generator": true,
				"ask_question":    true, // 提问即终结本轮(专家提问同样停下等回答)
				"AskUserQuestion": true, // Claude 原生别名同样终结本轮
			},
			// 注入「专家纪律」：完成本职后必须 transfer 交回组长，把产出留在回复里，别自行收尾。
			// 否则专家会直接答用户并结束本轮，组长拿不到控制权、无法继续编排（spike 已验证）。
			SystemPrompt: appendExpertDirective(subCfg.SystemPrompt, hostName),
			History:      history, // 与主管共享主会话历史，专家接管本轮时仍能看到上文
		})
		if err != nil {
			global.GVA_LOG.Warn("构建子Agent失败，跳过", zap.String("uuid", uuidStr), zap.Error(err))
			// 构建失败也要清理本次已创建的工具，防泄漏
			tools.CleanupTools(subTools.Tools)
			continue
		}

		// orchestrator-worker 正解：给专家挂 HistoryRewriter，让它「只见组长派给它的子任务」，
		// 不见原始完整用户问题——否则专家看到大任务会越权全包(实测 gpt-4.1 把别的专家的活也干了)。
		// 组长在 transfer 前会写明该专家的子任务，rewriter 丢弃 IsUserInput(原始用户消息)即可聚焦。
		wrapped := adk.AgentWithOptions(ctx, subAgent, adk.WithHistoryRewriter(focusedExpertRewriter))

		subAgents = append(subAgents, wrapped)
		toolsToCleanup = append(toolsToCleanup, subTools.Tools...)
		global.GVA_LOG.Info("子Agent构建成功",
			zap.String("uuid", uuidStr),
			zap.String("name", subName))
	}

	return subAgents, toolsToCleanup
}

// focusedExpertRewriter 是专家(子 agent)的历史重写器：丢弃原始用户输入(IsUserInput)，
// 只保留组长/前序环节产生的消息——让专家「只见组长派给它的那个子任务」，而非完整大任务。
// 这样即使专家模型很强，也不会越权去答别的专家该做的部分(orchestrator-worker 的关键)。
// 组长侧已被注入纪律：transfer 前必须用文字写明该专家的子任务，故这里丢掉原始用户问题后，
// 专家仍能从组长的指令里拿到自己要做什么。debug 日志记录专家实际收到的消息，便于调参。
func focusedExpertRewriter(_ context.Context, entries []*adk.HistoryEntry) ([]adk.Message, error) {
	msgs := make([]adk.Message, 0, len(entries))
	dropped := 0
	for _, e := range entries {
		if e == nil || e.Message == nil {
			continue
		}
		if e.IsUserInput {
			dropped++ // 不让专家看原始完整用户问题
			continue
		}
		msgs = append(msgs, e.Message)
	}
	global.GVA_LOG.Info("专家历史聚焦(focusedExpertRewriter)",
		zap.Int("keptMessages", len(msgs)), zap.Int("droppedUserInput", dropped))
	return msgs, nil
}

// mergeKBIDs 把专家自身知识库与项目级知识库合并并去重（保持专家自身 KB 在前的稳定顺序）。
func mergeKBIDs(own []uint, extra []uint) []uint {
	if len(extra) == 0 {
		return own
	}
	seen := make(map[uint]struct{}, len(own)+len(extra))
	merged := make([]uint, 0, len(own)+len(extra))
	for _, id := range own {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		merged = append(merged, id)
	}
	for _, id := range extra {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		merged = append(merged, id)
	}
	return merged
}

// uniqueSubAgentName 返回子 agent 在本次 handoff 树内唯一的「干净」名称。
// 主管 LLM 调 transfer_to_agent 时按此名字精确匹配，所以**不能带 uuid 等噪声后缀**；
// 仅当出现重名时才追加序号消歧（如「数学专家」「数学专家 2」）。
func uniqueSubAgentName(name string, used map[string]int) string {
	base := strings.TrimSpace(name)
	if base == "" {
		base = "子助理"
	}
	used[base]++
	if used[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s %d", base, used[base])
}

// subAgentDescription 生成子 agent 描述，供主管 LLM 决定是否交接。
// 优先级：name + systemPrompt 摘要 > name；保证非空。
func subAgentDescription(cfg agent_builder.RuntimeConfig) string {
	name := strings.TrimSpace(cfg.AgentName)
	// 优先用结构化「能力声明」作为路由 Description（组长据此精准派活）；
	// 为空时退回 system prompt 摘要（向后兼容，旧 agent 行为不变）。
	desc := strings.TrimSpace(cfg.Capability)
	if desc == "" {
		// system prompt 可能很长，截断成摘要；能力声明本就是为路由写的，原样使用不截断。
		prompt := strings.TrimSpace(cfg.SystemPrompt)
		const maxLen = 200
		if len([]rune(prompt)) > maxLen {
			prompt = string([]rune(prompt)[:maxLen]) + "…"
		}
		desc = prompt
	}
	if desc != "" {
		if name != "" {
			return fmt.Sprintf("%s：%s", name, desc)
		}
		return desc
	}
	if name != "" {
		return name
	}
	return "专家子助理"
}
