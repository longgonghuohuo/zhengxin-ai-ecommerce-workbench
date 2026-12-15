package service

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/utils"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	"go.uber.org/zap"
)

// runADKChat 是后台 SSE 主链路（AgentSSEHandler）的 ADK 版执行体。
//
// 它接管 AgentSSEHandler 在「完成会话/配置/工具/用户输入解析」之后的部分，
// 用 ADK runner 替代 react.NewAgent + ragent.Stream，并用 HandleADKAgentStream
// 桥接产出与 react 路径逐字一致的 SSE 事件序列与落库行为。
//
// 入参均为 AgentSSEHandler 已经准备好的“事实来源”，确保与 react 路径同模型、
// 同工具集、同 system prompt（含项目记忆）、同历史。
func runADKChat(
	c *gin.Context,
	ctx context.Context,
	srw *agent_builder.SSEResponseWriter,
	info request.ChatRequest,
	runtimeConfig *agent_builder.RuntimeConfig,
	toolsList compose.ToolsNodeConfig,
	oldMsgs []*schema.Message,
	processedMessage *schema.Message,
) {
	// 兜底：ADK 链路在 SSE header 已发出后若 panic，gin.Recovery 无法再写 500，
	// 默认只把堆栈打到 stdout，连接被直接掐断、日志里查不到——前端只看到「消息处理失败」。
	// 这里捕获 panic 并落 zap 错误日志(含堆栈) + 下发 error 事件，避免静默掉线。
	defer func() {
		if r := recover(); r != nil {
			global.GVA_LOG.Error("ADK 链路 panic",
				zap.String("sessionID", info.SessionID),
				zap.Any("panic", r),
				zap.ByteString("stack", debug.Stack()))
			srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("AI处理遇到问题: %v", r)})
		}
	}()

	// 客户端断流(浏览器关闭 SSE 连接)不应中断本轮生成与落库：
	// 原本 ctx = c.Request.Context()，客户端一断 ctx 立刻 canceled，eino 流被掐断、
	// 只存下半截甚至空消息(实测存成 " ")。这里改用脱离请求生命周期的 ctx 跑 LLM + 落库，
	// 即便前端断开，后端也会把整条回答生成完并存库，刷新即可见完整内容。
	// SendEventHelper 向已断开连接写入会静默失败(无 panic)，不影响生成与保存。
	// 加超时兜底，避免 LLM 真卡死时 goroutine 泄漏。
	genCtx, cancelGen := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancelGen()
	ctx = genCtx

	// 「取消本轮生成」用 eino v0.9 的一等取消能力(见下方 adk.WithCancel)，本轮结束后注销。
	defer unregisterChatCancel(info.SessionID)

	// 1) 复用 react 路径同款工具调用模型
	model := agent_builder.NewChatModelWithConfig(
		ctx,
		runtimeConfig.LLMID,
		runtimeConfig.ModelConfig,
		info.ReasoningMode,
	)

	// 2) 构建 ADK 主 agent（GenModelInput 复刻 CombineMessages(BuildSystemPrompt, history, input)）
	//    多 agent 场景下，主 agent 作为「主管」，其 Description 需有意义（用主 agent 名），
	//    否则 SetSubAgents 注入的交接说明里主管自身没有描述。
	hostName := mainAgentName(runtimeConfig.AgentName)

	// 先确定子 agent 集合（主 agent 自带 SubAgentUUIDs ∪ 项目「拉群」群成员，去重并排除主持人自身），
	// 据此判断是否进入「编排模式」——决定要不要给组长注入编排纪律、设步数上限。
	// 项目成员只在会话归属项目时存在；取不到则当无成员（只读降级，不影响主链路）。
	// v2：专家只来自项目关联的「团队专家」；单个 agent 不再有子 agent（agent.SubAgentUUIDs 不参与编排）。
	// 因此只有「会话归属项目且项目配了专家」时才进编排模式，host 此时即项目组长。
	subAgentUUIDs := mergeSubAgentUUIDs(
		info.AgentUUID,
		nil,
		Project.GetSessionProjectMemberUUIDs(ctx, info.SessionID),
	)
	if runtimeConfig.ManagedBy == "operations_analysis" {
		subAgentUUIDs = runtimeConfig.ManagedExperts
	}
	isOrchestrating := len(subAgentUUIDs) > 0

	systemPrompt := runtimeConfig.SystemPrompt
	// 编排模式：给组长(host)注入「编排纪律」——一次只派一个专家、等交回再派下一个、
	// 严禁一次性多派、所有专家完成后汇总。否则组长会一次性多派/不汇总（spike 已验证）。
	if isOrchestrating {
		systemPrompt = appendOrchestratorDirective(systemPrompt, resolveExpertNames(ctx, subAgentUUIDs))
	}
	// @专家：若本轮指定了 TargetAgent（agent 名或 uuid），把它解析成「干净的专家名」，
	// 并在系统提示词末尾追加一条强指令，让主管立刻 transfer_to_agent 交接给该专家回答。
	// 无 TargetAgent 时 systemPrompt 不变，行为与改动前逐字一致。
	if targetName := resolveTargetAgentName(ctx, info.TargetAgent); targetName != "" {
		systemPrompt = appendTargetAgentDirective(systemPrompt, targetName)
		global.GVA_LOG.Info("本轮已指定 @专家",
			zap.String("sessionID", info.SessionID),
			zap.String("targetAgent", targetName))
	}

	// 步数上限。
	//
	// ⚠️ 传 0 【不是不限】：eino ADK 的 MaxIterations 缺省值是 20（chatmodel.go「Defaults to 20」），
	// 到顶直接 NodeRunError: exceeds max iterations、整轮对话被截断。实测踩过——仿写官等生成时
	// 连续轮询状态，20 轮很容易用光，用户看到的就是回复中断、只剩一个「继续」。
	// 所以这里显式给一个宽裕的上限，而不是依赖缺省值。
	maxIterations := singleAgentMaxIterations
	if isOrchestrating {
		maxIterations = orchestratorMaxIterations
	}

	mainAgent, err := agent_builder.BuildADKAgent(ctx, agent_builder.ADKAgentParams{
		Name:        hostName,
		Description: mainAgentDescription(runtimeConfig.AgentName),
		Model:       model,
		Tools:       toolsList.Tools,
		ReturnDirectly: map[string]bool{
			"image_generator": true, // 与 react 的 ToolReturnDirectly 对齐
			"ask_question":    true, // 提问即终结本轮(Claude 规范：先对话、后提问、提问即停下等回答)
			"AskUserQuestion": true, // Claude 原生别名同样终结本轮
		},
		SystemPrompt:  systemPrompt,
		History:       oldMsgs,
		MaxIterations: maxIterations,
	})
	if err != nil {
		global.GVA_LOG.Error("创建ADK代理失败", zap.Error(err))
		srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: fmt.Sprintf("创建代理失败: %v", err)})
		return
	}

	global.GVA_LOG.Info("ADK Agent创建成功，准备开始流式调用",
		zap.String("sessionID", info.SessionID),
		zap.Int("historyMsgLen", len(oldMsgs)))

	// 2.1) 多 agent：构建子 agents 并用 SetSubAgents 包装主 agent。
	//      SetSubAgents 会自动给主管加 transfer_to_agent 工具与交接说明。
	//      runnerAgent 默认是主 agent；有子 agent 时替换为包装后的 ResumableAgent（满足 adk.Agent 接口）。
	var runnerAgent adk.Agent = mainAgent
	if isOrchestrating {
		// 项目级知识库：组长已通过 MergeContext 拿到；这里再取一次并下发给每个专家，
		// 让专家也能检索项目共享资料（取不到则空，专家只用自身 KB，行为不回归）。
		var projectKBIDs []uint
		if projCtx, projErr := Project.GetSessionProjectContext(ctx, info.SessionID); projErr != nil {
			global.GVA_LOG.Warn("读取项目知识库失败，专家将仅用自身知识库",
				zap.Error(projErr), zap.String("sessionID", info.SessionID))
		} else {
			projectKBIDs = projCtx.KnowledgeIDs
		}
		expertHistory := oldMsgs
		if runtimeConfig.ManagedBy == "operations_analysis" {
			expertHistory = append(append([]*schema.Message{}, oldMsgs...), processedMessage)
		}
		subAgents, subTools := buildSubAgents(ctx, info.SessionID, info.AgentUUID, hostName, subAgentUUIDs, projectKBIDs, expertHistory)
		// 子 agent 工具务必清理（MCP 等外部连接），避免泄漏
		defer tools.CleanupTools(subTools)
		if runtimeConfig.ManagedBy == "operations_analysis" && len(subAgents) != len(subAgentUUIDs) {
			global.GVA_LOG.Error("项目专家组装不完整", zap.String("sessionID", info.SessionID))
			srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: "部分专家启动失败，请检查配置后重试"})
			return
		}

		if len(subAgents) > 0 {
			parentWrapped, setErr := adk.SetSubAgents(ctx, mainAgent, subAgents)
			if setErr != nil {
				if runtimeConfig.ManagedBy == "operations_analysis" {
					global.GVA_LOG.Error("项目专家交接失败", zap.Error(setErr), zap.String("sessionID", info.SessionID))
					srw.SendEventHelper(ctx, info.SessionID, "error", agent_builder.SSEMessage{Error: "专家交接启动失败，请重试"})
					return
				}
				global.GVA_LOG.Error("配置多Agent(SetSubAgents)失败，回退单Agent",
					zap.Error(setErr), zap.String("sessionID", info.SessionID))
			} else {
				runnerAgent = parentWrapped
				global.GVA_LOG.Info("多Agent模式已启用",
					zap.String("sessionID", info.SessionID),
					zap.Int("subAgentCount", len(subAgents)))
			}
		}
	}

	// 3) Runner 流式运行
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           runnerAgent,
		EnableStreaming: true,
	})

	userMsg := processedMessage

	// eino v0.9 一等取消：WithCancel 返回运行选项 + 取消函数。把取消函数按会话注册，
	// /agent/chat/cancel 调用时立即取消(并递归取消子 agent)，eino 以 CancelError 优雅收尾，
	// 已生成部分仍会落库(由 adk_stream 的取消分支处理)。
	cancelOpt, agentCancel := adk.WithCancel()
	registerChatCancel(info.SessionID, func() { agentCancel(adk.WithRecursive()) })

	iter := runner.Run(ctx, []adk.Message{userMsg}, cancelOpt)

	// 4) 会话标题更新回调（与 react 路径一致：透传 AgentSession.UpdateAgentSession）
	updateSessionFunc := func(ctx context.Context, req interface{}) error {
		if updateReq, ok := req.(request.AgentSessionUpdate); ok {
			return AgentSession.UpdateAgentSession(c, updateReq)
		}
		if reqMap, ok := req.(map[string]*string); ok {
			return AgentSession.UpdateAgentSession(c, request.AgentSessionUpdate{
				SessionID: reqMap["SessionID"],
				Title:     reqMap["Title"],
			})
		}
		return fmt.Errorf("无效的更新请求类型")
	}

	// 5) ADK 事件流 → SSE 桥，回调与 react 路径完全一致
	if err := agent_builder.HandleADKAgentStreamWithHost(
		ctx,
		info.SessionID,
		hostName,
		srw,
		iter,
		AgentMessage.SaveAgentMessage,
		AgentMessage.UpdateMessageReasoning,
		AgentMessage.SaveLastToolCalls,
		AgentMessage.SaveMessageSteps,
		AgentMessage.Summary,
		updateSessionFunc,
		utils.DeductTokenPoints,
		// 多 agent：交接标记落库（单 agent 不会触发 transfer，行为不变）
		AgentMessage.SaveAgentTransferMarker,
	); err != nil {
		global.GVA_LOG.Error("ADK事件流处理失败", zap.Error(err), zap.String("sessionID", info.SessionID))
	}

	// 6) 一轮对话结束后异步沉淀项目记忆（与 react 路径一致）。
	// 用户全局记忆不逐轮抽取：由 UserMemory.StartIdleConsolidator 在会话闲置 1 小时后整段规整（对齐 Claude）。
	Project.AutoExtractMemoryAsync(info.SessionID)
}

// mergeSubAgentUUIDs 合并「主 agent 自带子 agent」与「项目群成员」，去重并排除主持人自身。
// 保持顺序：主 agent 自带的在前，项目群成员在后。空切片表示无子 agent（行为退回单 agent）。
func mergeSubAgentUUIDs(hostUUID string, owned []string, members []string) []string {
	hostNormalized := strings.ToLower(strings.TrimSpace(hostUUID))
	seen := make(map[string]struct{}, len(owned)+len(members))
	merged := make([]string, 0, len(owned)+len(members))
	for _, list := range [][]string{owned, members} {
		for _, raw := range list {
			normalized := strings.ToLower(strings.TrimSpace(raw))
			if normalized == "" || normalized == hostNormalized {
				continue
			}
			if _, ok := seen[normalized]; ok {
				continue
			}
			seen[normalized] = struct{}{}
			merged = append(merged, normalized)
		}
	}
	return merged
}

// mainAgentName 主 agent 名称（树内唯一根节点）。无名时退回 "nuwa-agent"。
func mainAgentName(name string) string {
	if n := strings.TrimSpace(name); n != "" {
		return n
	}
	return "nuwa-agent"
}

// mainAgentDescription 主 agent（主管）描述，供 SetSubAgents 注入的交接说明使用。
func mainAgentDescription(name string) string {
	if n := strings.TrimSpace(name); n != "" {
		return fmt.Sprintf("%s（主管助理，负责理解用户需求并在必要时交接给专家子助理）", n)
	}
	return "主管助理，负责理解用户需求并在必要时交接给专家子助理"
}

// resolveTargetAgentName 把请求里的 TargetAgent（可能是 agent 名，也可能是 uuid）
// 解析成「干净的专家名」——与 buildSubAgents/uniqueSubAgentName 给子 agent 的命名一致，
// 这样写进强指令里的名字能被主管 LLM 用来精确 transfer_to_agent。
//   - 空 → 返回 ""（不指定）。
//   - 是合法 uuid → 用 GetAgentConfig 取该 agent 的 AgentName；取不到则退回原串。
//   - 非 uuid → 视作 agent 名，原样返回（trim 后）。
func resolveTargetAgentName(ctx context.Context, target string) string {
	t := strings.TrimSpace(target)
	if t == "" {
		return ""
	}
	// 尝试按 uuid 解析；成功则查该 agent 的名字。
	if parsed, err := agentuuid.Parse(t, "targetAgent"); err == nil {
		if cfg, cfgErr := agent_builder.GetAgentConfig(ctx, parsed.String()); cfgErr == nil {
			if name := strings.TrimSpace(cfg.AgentName); name != "" {
				return name
			}
		}
		// uuid 合法但取名失败，退回原串（让 LLM 尽力匹配）
		return t
	}
	// 非 uuid，按名字处理
	return t
}

// orchestratorMaxIterations 编排模式下组长的最大迭代轮数（约等于派活/汇总的总步数上限），
// 防止动态编排循环不收敛、token 爆炸。约 12 轮派活 + 收口。
const orchestratorMaxIterations = 24

// singleAgentMaxIterations 单 agent 的工具循环步数上限。
//
// 为什么要显式设、且要给得宽：eino 缺省 20，而一个正常的业务流程很容易超——
// 光「查状态等生成」就可能占十几轮，再加上前面的入库/拆解/建稿/复查，20 根本不够，
// 到顶就是整轮被截断（exceeds max iterations）。这里给 60：够长流程跑完，
// 又仍是个防跑飞的兜底（真到 60 说明模型陷在循环里了，该断）。
const singleAgentMaxIterations = 60

// appendOrchestratorDirective 给组长(host)注入「编排纪律」。
// 动态多 agent 编排时，默认 prompt 会让组长一次性 transfer 给多个专家、且不汇总（spike 已验证）；
// 必须由系统注入这套纪律，用户只需配每个专家「擅长什么」，不用自己写编排规则。
// expertNames 为本项目可调度专家的【准确名称】——必须写进提示，否则组长可能自创英文名/简称
// (实测 gpt-4.1 会把「数学专家」叫成 "math" → transfer 找不到人报错)。
func appendOrchestratorDirective(systemPrompt string, expertNames []string) string {
	directive := "【多专家编排纪律】你是组长，手下有若干专家(见 transfer_to_agent 的可选专家及其能力说明)。" +
		"处理需要多个专家协作的任务时，严格遵守：" +
		"1) 一次只用 transfer_to_agent 派给【一个】专家，严禁在一步里同时派给多个专家；" +
		"2) 该专家完成并把控制权交回给你之后，你再根据已有产出决定是否派给下一个专家；" +
		"3) 按专家能力把任务拆成合适的子任务，依次推进；" +
		"4) 【关键】每个专家只能看到你交给它的子任务，看不到用户的完整问题。所以在调用 transfer_to_agent 之前，" +
		"你必须先用一段清晰的文字写明【交给该专家的具体子任务】(只写它这一份，把所需的上下文/输入也一并写清楚)，然后再 transfer；" +
		"5) 所有需要的专家都完成后，由你把各专家的产出【汇总成最终答案】回复用户，不要让某个专家替你收尾。"
	if len(expertNames) > 0 {
		directive += "\n6) 本项目可调度的专家：" + strings.Join(expertNames, "、") +
			"。调用 transfer_to_agent 时，agent_name 必须与上述名字【完全一致】(原样照抄)，禁止自创英文名、翻译或简称。"
	}
	if strings.TrimSpace(systemPrompt) == "" {
		return directive
	}
	return systemPrompt + "\n\n" + directive
}

// resolveExpertNames 解析专家 uuid 列表对应的 agent 名称，供组长编排纪律里列出准确名字。
// 与 buildSubAgents 各调一次 GetAgentConfig（专家数量很小，开销可忽略）；重名场景 buildSubAgents
// 会加序号消歧，此处列基名即可（绝大多数不重名）。
func resolveExpertNames(ctx context.Context, uuids []string) []string {
	names := make([]string, 0, len(uuids))
	for _, u := range uuids {
		if cfg, err := agent_builder.GetAgentConfig(ctx, u); err == nil {
			if n := strings.TrimSpace(cfg.AgentName); n != "" {
				names = append(names, n)
			}
		}
	}
	return names
}

// appendExpertDirective 给专家(子 agent)注入「专家纪律」：完成本职后必须交回组长，别自行收尾。
// hostName 为组长名，专家用它 transfer_to_agent 交回控制权。
func appendExpertDirective(systemPrompt, hostName string) string {
	directive := fmt.Sprintf(
		"【协作纪律】你是「%s」组长团队里的专家，本轮由组长把一个子任务交给了你。务必遵守：\n"+
			"1) 你就是这个专家本人，直接以专家身份产出成果。【严禁】只回复「正在为你输出/请稍等/马上给你/已成功对接…专家」这类过场话或组长口吻的话——那会让本轮空转、用户什么都拿不到；\n"+
			"2) 必须在【本次回复里】一次性给出完整、可直接使用的成果（表格/步骤/文案等），不要把成果留到「下一条」；\n"+
			"3) 给完成果后，【立刻】调用 transfer_to_agent 把控制权交回给组长「%s」（把成果留在本次回复里供组长汇总）。绝不能在没产出成果、或没交回组长的情况下结束本轮；\n"+
			"4) 不要替组长对用户做最终收尾，也不要回答超出你职责范围的部分。",
		hostName, hostName,
	)
	if strings.TrimSpace(systemPrompt) == "" {
		return directive
	}
	return systemPrompt + "\n\n" + directive
}

// appendTargetAgentDirective 在系统提示词末尾追加 @专家强指令，让主管立即交接给目标专家。
func appendTargetAgentDirective(systemPrompt, targetName string) string {
	directive := fmt.Sprintf(
		"【用户指定】本轮必须立即调用 transfer_to_agent 交接给「%s」回答，不要自己回答，不要解释，直接交接。",
		targetName,
	)
	if strings.TrimSpace(systemPrompt) == "" {
		return directive
	}
	return systemPrompt + "\n\n" + directive
}
