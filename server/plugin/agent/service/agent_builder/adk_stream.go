package agent_builder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// HandleADKAgentStream 消费 ADK 的 *adk.AgentEvent 事件流，桥接为与现有 react 运行时
// (ProcessMessageStream / LoggerCallback) 逐字一致的 SSE 事件序列与落库行为。
//
// 事件协议对照（源头：agent_handler.go + callback_handler.go）：
//   - "message"      : SSEMessage{Output: <增量文本>}                （对齐 ProcessMessageStream 逐帧推送）
//   - "reasoning"    : {"type":"reasoning","content":<增量推理>}      （对齐 LoggerCallback.OnEndWithStreamOutput）
//   - "tool_start"   : {"id","type":"function","name","arguments","status":"start"}（对齐 LoggerCallback.OnStart）
//   - "tool_end"     : {"id","name","output","status":"complete"}    （对齐 LoggerCallback.OnEnd）
//   - "token_usage"  : {"total_tokens":<float64>}                    （对齐 LoggerCallback token 统计）
//   - "ui"           : <UI-JSON 字符串>                              （render_ui 生成式UI，见 handleRenderUICall）
//   - "artifact_stream": {"content","title","type"}（artifact 生成中的增量内容，边写边渲染）
//   - "artifact"     : {"artifactId","version","type","title","language","command","content"}（最终落定，见 emitArtifactAndBuildPointer）
//   - "error"        : SSEMessage{Error: ...}                        （对齐错误分支）
//   - "end"          : "[DONE]"                                       （对齐 ProcessMessageStream 收尾）
//
// 落库对照（源头：ProcessMessageStream 尾部）：
//   - saveMessageFunc   : 保存最终 assistant 文本（Role=Assistant, Name="assistant", 含 MultiContent 兜底）
//   - saveReasoningFunc : 保存累积推理内容
//   - saveToolsFunc     : 保存收集到的 toolCalls（[]ToolCall）
//   - summaryFunc/updateSessionFunc : 仅当会话无标题时生成标题
//   - deductPointsFunc  : 用累计 totalTokens 扣积分
//   - 末尾更新 agent_sessions.updated_at = NOW()
//
// 参数集合与现有 HandleAgentStream 对齐（去掉 react 专属的 *LoggerCallback / msgReader，
// 改为 ADK 的 iter；其余回调类型完全一致以便上层直接复用）。

// MessageStep 是「执行时间线」的一步：推理片段或一次工具调用，按发生顺序排列。
// 落库到 agent_message.steps(jsonb)，供前端时间轴穿插展示；历史回看也能完美还原顺序。
type MessageStep struct {
	Type      string `json:"type"`                // "reasoning" | "text" | "tool" | "artifact"
	Text      string `json:"text,omitempty"`      // reasoning：推理文本；text：正文片段(与工具穿插保序)
	Summary   string `json:"summary,omitempty"`   // reasoning：快速模型生成的动作名摘要(思考中异步生成)
	Name      string `json:"name,omitempty"`      // tool：工具名
	Arguments string `json:"arguments,omitempty"` // tool：调用参数
	Output    string `json:"output,omitempty"`    // tool：工具输出
	// artifact 步：把 artifact 的产出作为执行时间线的一步内联展示(类 Claude 的交错流)
	ArtifactID      string `json:"artifactId,omitempty"`
	ArtifactVersion int    `json:"artifactVersion,omitempty"`
	ArtifactTitle   string `json:"artifactTitle,omitempty"`
	ArtifactType    string `json:"artifactType,omitempty"`
}

func HandleADKAgentStream(
	ctx context.Context,
	sessionID string,
	srw *SSEResponseWriter,
	iter *adk.AsyncIterator[*adk.AgentEvent],
	saveMessageFunc func(context.Context, string, *schema.Message) error,
	saveReasoningFunc func(context.Context, string, string) error,
	saveToolsFunc func(context.Context, string, interface{}) error,
	saveStepsFunc func(context.Context, string, interface{}) error,
	summaryFunc func(context.Context, string) string,
	updateSessionFunc func(context.Context, interface{}) error,
	deductPointsFunc func(ctx context.Context, sessionID string, promptTokens, completionTokens, cachedTokens int, remarks string) error,
	// 多 agent（可选）：落库一条交接标记消息（from→to）。单 agent 路径传 nil 即可，行为不变。
	saveTransferFunc ...func(context.Context, string, string, string) error,
) error {
	return handleADKAgentStream(ctx, sessionID, "", srw, iter, saveMessageFunc, saveReasoningFunc,
		saveToolsFunc, saveStepsFunc, summaryFunc, updateSessionFunc, deductPointsFunc, saveTransferFunc...)
}

// HandleADKAgentStreamWithHost 与 HandleADKAgentStream 等价，但额外接收「主持人(主管/主)agent 名」。
//
// 关键：ADK 对每个事件都会设置 event.AgentName（即便单 agent 也是主 agent 名），
// 若直接据此落库会让单 agent 的 agent_name 从 NULL 变成主 agent 名（破坏单 agent 回归 +
// 历史侧会给每条消息渲染 agent 标签）。这里把「等于主持人」的段视作默认助手段（agent_name=NULL，
// 沿用历史哨兵 "assistant"），只有交接给的专家(子 agent，名字不同)才携带真实 agent 名落库。
// 这样：单 agent 行为与改动前逐字一致；多 agent 仅专家段带名，主管段不带名。
func HandleADKAgentStreamWithHost(
	ctx context.Context,
	sessionID string,
	hostAgentName string,
	srw *SSEResponseWriter,
	iter *adk.AsyncIterator[*adk.AgentEvent],
	saveMessageFunc func(context.Context, string, *schema.Message) error,
	saveReasoningFunc func(context.Context, string, string) error,
	saveToolsFunc func(context.Context, string, interface{}) error,
	saveStepsFunc func(context.Context, string, interface{}) error,
	summaryFunc func(context.Context, string) string,
	updateSessionFunc func(context.Context, interface{}) error,
	deductPointsFunc func(ctx context.Context, sessionID string, promptTokens, completionTokens, cachedTokens int, remarks string) error,
	saveTransferFunc ...func(context.Context, string, string, string) error,
) error {
	return handleADKAgentStream(ctx, sessionID, hostAgentName, srw, iter, saveMessageFunc, saveReasoningFunc,
		saveToolsFunc, saveStepsFunc, summaryFunc, updateSessionFunc, deductPointsFunc, saveTransferFunc...)
}

func handleADKAgentStream(
	ctx context.Context,
	sessionID string,
	hostAgentName string,
	srw *SSEResponseWriter,
	iter *adk.AsyncIterator[*adk.AgentEvent],
	saveMessageFunc func(context.Context, string, *schema.Message) error,
	saveReasoningFunc func(context.Context, string, string) error,
	saveToolsFunc func(context.Context, string, interface{}) error,
	saveStepsFunc func(context.Context, string, interface{}) error,
	summaryFunc func(context.Context, string) string,
	updateSessionFunc func(context.Context, interface{}) error,
	deductPointsFunc func(ctx context.Context, sessionID string, promptTokens, completionTokens, cachedTokens int, remarks string) error,
	saveTransferFunc ...func(context.Context, string, string, string) error,
) error {
	// 解出可选的交接标记落库回调（多 agent 才会传入）。
	var saveTransfer func(context.Context, string, string, string) error
	if len(saveTransferFunc) > 0 {
		saveTransfer = saveTransferFunc[0]
	}
	if iter == nil {
		global.GVA_LOG.Error("ADK 事件迭代器为 nil", zap.String("sessionID", sessionID))
		srw.SendEventHelper(ctx, sessionID, "error", SSEMessage{Error: "事件迭代器为nil"})
		return errors.New("事件迭代器为nil")
	}

	// 累积状态（对齐 ProcessMessageStream / LoggerCallback 的最终落库素材）
	// 多 agent：finalContent/finalMultiContent 表示「当前发言 agent 这一段」的累积文本，
	// 发言 agent 变化或流结束时作为一条独立 assistant 消息落库（带 segmentAgent）。
	var finalContent string         // 当前段 assistant 文本（仅累积“无工具调用”的纯文本回答）
	var finalMultiContent []schema.ChatMessagePart
	// reasoning / toolCalls 改为「按当前段累积」：flushSegment 落该段 assistant 消息后，
	// 立刻用该段累积的 reasoning/toolCalls 回填到刚存的那条消息，然后清空，开始下一段。
	// 单 agent 全程一段 → 等价于一条消息带全部 reasoning/tools（零回归）。
	var reasoningContent string     // 当前段累积推理内容
	var totalTokens int             // token 用量（取最后一次非零 usage）
	var promptTokens int            // 输入 token（取最后一次非零 usage）
	var completionTokens int        // 输出 token（取最后一次非零 usage）
	var cachedTokens int            // 输入中缓存命中的 token（随 usage 同步取，计费打折用）
	toolCalls := make([]ToolCall, 0, 8) // 当前段累积的普通工具调用（render_ui 不计入）
	// 「执行时间线」有序步骤：把推理片段与工具调用按发生顺序记成 steps，落库供前端时间轴穿插展示。
	// 连续的推理增量合并进同一个 reasoning step；工具在 tool_start 入列、tool_end 回填 output。
	steps := make([]MessageStep, 0, 8)
	toolStepIdx := make(map[string]int) // callID → steps 下标，供 tool_end 回填

	// 思考摘要(快速模型)：异步生成一句动作名（类 Claude thinking summary）。
	// 触发时机：①推理步累积过阈值(长思考提前出摘要保障落库) ②推理步【结束】时(被 text/tool/
	// artifact 步打断的瞬间)补触发——短思考也必有模型摘要，前端不再用首句启发式垫背出垃圾标题。
	// 生成完通过 "reasoning_summary" 事件即时下发给前端；flushSegment 时回填进 steps 落库。
	var summaryMu sync.Mutex
	pendingSummaries := map[int]string{} // 当前段 steps 下标 → 已生成摘要(goroutine 写入)
	summaryFired := map[int]bool{}       // 当前段已触发过摘要的推理步(只触发一次)

	// fireReasoningSummary 对指定推理步触发一次异步摘要(幂等)。
	fireReasoningSummary := func(idx int) {
		if idx < 0 || idx >= len(steps) || steps[idx].Type != "reasoning" || summaryFired[idx] {
			return
		}
		if strings.TrimSpace(steps[idx].Text) == "" {
			return
		}
		summaryFired[idx] = true
		go func(gctx context.Context, i int, text string) {
			if s := SummarizeReasoning(gctx, text); s != "" {
				summaryMu.Lock()
				pendingSummaries[i] = s
				summaryMu.Unlock()
				srw.SendEventHelper(gctx, "", "reasoning_summary", map[string]any{"stepIndex": i, "summary": s})
			}
		}(ctx, idx, steps[idx].Text)
	}
	// fireSummaryIfTailReasoning 若当前尾步是推理步(即它即将被新的动作步打断=思考结束)，补触发摘要。
	fireSummaryIfTailReasoning := func() {
		if n := len(steps); n > 0 && steps[n-1].Type == "reasoning" {
			fireReasoningSummary(n - 1)
		}
	}

	// 多 agent：跟踪「当前发言 agent」，变化时发 agent_active（首个 agent 也发一次）。
	currentAgent := ""
	// segmentAgent = 当前累积文本段所属 agent；lastSavedAgent = 最近落库的段 agent（用于标题/积分判定）。
	segmentAgent := ""

	// flushSegment 把当前累积的一段 assistant 文本作为「一条独立消息」落库（带 segmentAgent），
	// 紧接着把该段累积的 reasoning / toolCalls 回填到刚存的这条消息上，然后清空所有段累积。
	//
	// 关键顺序：saveReasoningFunc / saveToolsFunc 内部都是「更新最近一条 assistant 消息」，
	// 所以必须在 saveMessageFunc 之后立刻调用，才能落到本段这条上。
	// 单 agent 全程一段 → 只会 flush 一次 → 一条消息带全部 reasoning/tools（与改动前逐字一致）。
	flushSegment := func() {
		// 回填已生成的思考摘要(异步快速模型)到对应推理步；晚到的摘要只影响 live 显示，不再落库。
		summaryMu.Lock()
		for i, s := range pendingSummaries {
			if i >= 0 && i < len(steps) && steps[i].Type == "reasoning" {
				steps[i].Summary = s
			}
		}
		pendingSummaries = map[int]string{}
		summaryFired = map[int]bool{}
		summaryMu.Unlock()

		// 修正「工具后答复被当成 reasoning」：DeepSeek 等推理模型在工具调用之后，常把最终答复也以
		// reasoning_content 形式吐出 → content 为空、答复藏进末尾 reasoning 步(前端显示成第二个「已思考」，
		// 且因 reasoning 步不进 LLM 历史，答复会从上下文丢失)。这里把它提升为正文并从 steps 移除。
		if strings.TrimSpace(finalContent) == "" && len(finalMultiContent) == 0 && len(steps) >= 2 {
			last := steps[len(steps)-1]
			hadActionBefore := false
			for _, st := range steps[:len(steps)-1] {
				if st.Type == "tool" || st.Type == "artifact" {
					hadActionBefore = true
					break
				}
			}
			if last.Type == "reasoning" && strings.TrimSpace(last.Text) != "" && hadActionBefore {
				finalContent = last.Text
				steps = steps[:len(steps)-1]
			}
		}

		// 段内即便没有文本，只要有 reasoning/tools/artifact 步也需要承载到一条消息上。
		hasText := finalContent != "" || len(finalMultiContent) > 0
		hasReasoning := reasoningContent != ""
		savedTools := filterToolCalls(toolCalls)
		hasTools := len(savedTools) > 0
		hasArtifactStep := false
		for _, s := range steps {
			if s.Type == "artifact" {
				hasArtifactStep = true
				break
			}
		}
		if !hasText && !hasReasoning && !hasTools && !hasArtifactStep {
			return
		}
		if saveMessageFunc == nil {
			// 无法落库，至少清空累积避免泄漏到下一段
			finalContent, finalMultiContent = "", nil
			reasoningContent = ""
			toolCalls = toolCalls[:0]
			steps = steps[:0]
			toolStepIdx = make(map[string]int)
			return
		}
		msgToSave := schema.Message{
			Role:         schema.Assistant,
			Name:         segmentNameForSave(segmentAgent, hostAgentName),
			Content:      finalContent,
			MultiContent: append([]schema.ChatMessagePart(nil), finalMultiContent...),
		}
		if len(msgToSave.MultiContent) == 0 && msgToSave.Content != "" {
			msgToSave.MultiContent = []schema.ChatMessagePart{{Type: "text", Text: msgToSave.Content}}
		}
		if err := saveMessageFunc(ctx, sessionID, &msgToSave); err != nil {
			global.GVA_LOG.Error("保存助手消息失败", zap.Error(err))
			srw.SendEventHelper(ctx, sessionID, "error", SSEMessage{Error: fmt.Sprintf("保存消息失败: %v", err)})
			// 落库失败就不再回填 reasoning/tools（会错挂到别处），直接清空
			finalContent, finalMultiContent = "", nil
			reasoningContent = ""
			toolCalls = toolCalls[:0]
			steps = steps[:0]
			toolStepIdx = make(map[string]int)
			return
		}
		// 回填该段推理内容到刚存的这条 assistant 消息
		if hasReasoning && saveReasoningFunc != nil {
			if err := saveReasoningFunc(ctx, sessionID, reasoningContent); err != nil {
				global.GVA_LOG.Error("保存推理内容失败(分段)", zap.Error(err))
			}
		}
		// 回填该段工具调用（已过滤聚合 "Tools" 与 render_ui）
		if hasTools && saveToolsFunc != nil {
			if err := saveToolsFunc(ctx, sessionID, savedTools); err != nil {
				global.GVA_LOG.Error("保存工具调用失败(分段)", zap.Error(err))
			}
		}
		// 回填该段「执行时间线」有序步骤（推理/工具按发生顺序）
		if len(steps) > 0 && saveStepsFunc != nil {
			if err := saveStepsFunc(ctx, sessionID, steps); err != nil {
				global.GVA_LOG.Error("保存执行步骤失败(分段)", zap.Error(err))
			}
		}
		// 清空当前段，准备累积下一段
		finalContent = ""
		finalMultiContent = nil
		reasoningContent = ""
		toolCalls = toolCalls[:0]
		steps = steps[:0]
		toolStepIdx = make(map[string]int)
	}

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event == nil {
			continue
		}

		// 多 agent（新增事件，单 agent 下也兼容）：
		// 1) 当前发言 agent 变化时发 "agent_active"，让前端展示当前是谁在说。
		//    同时：若上一段已有累积文本，先把上一段作为一条独立消息落库（带其 agent 名），
		//    再把段归属切到新 agent，开始累积新段。单 agent 全程同名，不触发中途 flush。
		if event.AgentName != "" && event.AgentName != currentAgent {
			if event.AgentName != segmentAgent {
				flushSegment()
				segmentAgent = event.AgentName
			}
			currentAgent = event.AgentName
			// 主持人(主管/主 agent)的段不发 agent_active：单 agent 全程是主持人，
			// 发了会让前端实时给每条消息打 agent 标签，与历史侧(agent_name=NULL 不打标签)不一致。
			// 只有交接给的专家(子 agent)才发，保证实时与历史一致。
			if currentAgent != hostAgentName {
				emitAgentActive(ctx, srw, currentAgent)
			}
		}
		// 2) 交接动作：发 "agent_transfer" {from,to}，并落库一条交接标记消息（多 agent）。
		//    先 flush 当前段，保证「上一段文本 → 交接标记」的历史顺序正确。
		if event.Action != nil && event.Action.TransferToAgent != nil {
			from := event.AgentName
			to := event.Action.TransferToAgent.DestAgentName
			emitAgentTransfer(ctx, srw, from, to)
			if saveTransfer != nil {
				flushSegment()
				if err := saveTransfer(ctx, sessionID, from, to); err != nil {
					global.GVA_LOG.Error("保存交接标记失败", zap.Error(err),
						zap.String("from", from), zap.String("to", to))
				}
			}
		}

		// 1) 错误事件：发 error 并结束（对齐 OnError 的兜底分支）
		if event.Err != nil {
			var einoCancelErr *adk.CancelError
			var einoStreamCancelErr *adk.StreamCanceledError
			if errors.Is(event.Err, context.Canceled) ||
				errors.As(event.Err, &einoCancelErr) ||
				errors.As(event.Err, &einoStreamCancelErr) ||
				errors.Is(event.Err, adk.ErrStreamCanceled) ||
				event.Err.Error() == "context canceled" {
				// 用户主动取消(eino v0.9 CancelError / StreamCanceledError，或超时/断线的 context.Canceled)：
				// 不当作错误。脱离已取消的 ctx 走收尾，把已生成的部分内容落库，再优雅结束(break → flush/标题/end)。
				global.GVA_LOG.Info("生成被取消，保留已生成内容并收尾", zap.String("sessionID", sessionID))
				ctx = context.WithoutCancel(ctx)
				break
			}
			global.GVA_LOG.Error("ADK 事件流出错", zap.Error(event.Err), zap.String("sessionID", sessionID))
			srw.SendEventHelper(ctx, sessionID, "error", SSEMessage{Error: fmt.Sprintf("AI处理遇到问题: %v", event.Err)})
			break
		}

		// 2) Action：Exit 视为正常结束；Interrupted 暂记日志（后续阶段接 HITL）
		if event.Action != nil {
			if event.Action.Interrupted != nil {
				global.GVA_LOG.Warn("ADK agent 被中断（HITL 暂未实现，忽略）",
					zap.String("sessionID", sessionID),
					zap.String("agentName", event.AgentName))
			}
			if event.Action.Exit {
				global.GVA_LOG.Info("ADK agent 发出 Exit，正常结束",
					zap.String("sessionID", sessionID))
				// 不立即 break：可能与 Output 同事件，先处理 Output 再由迭代器自然结束
			}
		}

		// 3) 无消息输出的事件跳过
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}
		mv := event.Output.MessageOutput

		switch mv.Role {
		case schema.Assistant:
			c, r, t, pt, ct, cct, tc, mc := processADKAssistant(ctx, sessionID, srw, mv)
			// 【顺序】一轮模型调用的真实流序永远是 推理 → 正文 → 工具调用(思考模型的 API 帧序如此)，
			// 而 processADKAssistant 返回的是整轮聚合值——steps 必须按 r → c → tc 的顺序登记，
			// 否则「工具结果后的思考」会被排到正文后面(时间线顺序颠倒)。
			if r != "" {
				reasoningContent += r
				// 时间线：连续推理增量合并进同一个 reasoning step；被工具/正文打断后再起新的一段
				if n := len(steps); n > 0 && steps[n-1].Type == "reasoning" {
					steps[n-1].Text += r
				} else {
					steps = append(steps, MessageStep{Type: "reasoning", Text: r})
				}
				// 思考摘要①：推理步累积过阈值(约80个汉字)提前触发——长思考保障摘要能赶上落库。
				if idx := len(steps) - 1; len(steps[idx].Text) >= 240 {
					fireReasoningSummary(idx)
				}
			}
			// 始终累积文本/多模态产出（对齐 ProcessMessageStream 同时累积 Content + MultiContent）。
			// 关键：不能因为同帧带工具调用就丢掉文本——多 agent 编排时专家会「先产出文本、再调
			// transfer_to_agent 交回组长」，文本若被丢，中间产物会落库成空(空气泡)。所以文本与工具
			// 调用登记并列处理，而非二选一。
			if c != "" || len(mc) > 0 {
				finalContent += c
				finalMultiContent = append(finalMultiContent, mc...)
				// 时间线：正文也是一步——与工具/推理按真实发生顺序穿插
				// (模型「先说一句再调工具」时前端才能按序演示，而不是正文永远垫底)。
				// 连续文本合并进同一 text 步。
				if c != "" {
					fireSummaryIfTailReasoning() // 正文接管 = 上一段思考结束 → 补触发摘要
					if n := len(steps); n > 0 && steps[n-1].Type == "text" {
						steps[n-1].Text += c
					} else {
						steps = append(steps, MessageStep{Type: "text", Text: c})
					}
				}
			}
			if len(tc) > 0 {
				// 本轮 assistant 发起了工具调用：发 tool_start 并登记。
				// render_ui 是生成式UI工具，特殊处理：不发 tool_start/tool_end、不计入普通 toolCalls，
				// 而是发自定义 "ui" 事件并落库一条 ui 消息（见 handleRenderUICall）。
				for _, call := range tc {
					if isAskQuestionTool(call.Name) {
						// ask_question：终结型提问工具(ReturnDirectly 保证本轮到此结束)。
						// 把结构化参数组装成 question 组件 JSON，走与 render_ui question 相同的提问面板通道。
						if q := buildQuestionUIFromAskArgs(call.Arguments); q != "" {
							handleRenderUICall(ctx, sessionID, srw, q, segmentNameForSave(segmentAgent, hostAgentName), saveMessageFunc)
						}
						continue
					}
					if call.Name == renderUIToolName {
						// question 提问组件走「提问面板」通道(发 "ui" 事件+落 ui 消息)；
						// 其余大块 UI 走造物：service 侧工具已落库 a2ui 造物，结果阶段按 artifact 处理。
						// 模型有时把 question 嵌进 card 一起调用——摘出来各自走提问面板，剩余树照常走造物。
						_, questions, rootIsQuestion, _ := SplitRenderUIArguments(call.Arguments)
						if rootIsQuestion {
							handleRenderUICall(ctx, sessionID, srw, call.Arguments, segmentNameForSave(segmentAgent, hostAgentName), saveMessageFunc)
							continue
						}
						for _, q := range questions {
							handleRenderUICall(ctx, sessionID, srw, string(q), segmentNameForSave(segmentAgent, hostAgentName), saveMessageFunc)
						}
						continue
					}
					// artifact 在「工具结果」阶段处理（需要服务端应用 old_str/new_str 后的最终内容），
					// 此处不发 tool_start、不计入普通 toolCalls/steps，避免渲染成通用工具卡片。
					if call.Name == artifactToolName {
						continue
					}
					emitToolStart(ctx, srw, call)
					toolCalls = append(toolCalls, call)
					// 时间线：工具入列（output 等 tool_end 回填）
					fireSummaryIfTailReasoning() // 工具打断 = 上一段思考结束 → 补触发摘要
					steps = append(steps, MessageStep{Type: "tool", Name: call.Name, Arguments: call.Arguments})
					if call.ID != "" {
						toolStepIdx[call.ID] = len(steps) - 1
					}
				}
			}
			if t > 0 {
				totalTokens = t
				promptTokens = pt
				completionTokens = ct
				cachedTokens = cct
			}

		case schema.Tool:
			// 工具结果：发 tool_end，并回填对应 toolCall 的 Output
			output, callID, toolName := processADKTool(ctx, mv)
			// ask_question 的工具结果("已向用户提问…")对前端无意义，直接吞掉(问题已在调用阶段下发)。
			if isAskQuestionTool(toolName) {
				continue
			}
			// render_ui 的工具结果("UI已渲染")不下发 tool_end，也不参与普通工具回填——
			// render_ui 结果：question 的确认文本对前端无意义直接吞掉；
			// 非 question(UI 已落库为 a2ui 造物)结果是 artifact JSON → 按造物处理(事件+时间线一步)。
			if toolName == renderUIToolName {
				if !strings.HasPrefix(strings.TrimSpace(output), "{") {
					continue // question 确认文本，非 artifact JSON
				}
				if res := emitArtifactEvent(ctx, sessionID, srw, output); res != nil {
					fireSummaryIfTailReasoning() // 造物落定 = 上一段思考结束 → 补触发摘要
					steps = append(steps, MessageStep{
						Type:            "artifact",
						ArtifactID:      res.ArtifactID,
						ArtifactVersion: res.Version,
						ArtifactTitle:   res.Title,
						ArtifactType:    res.Type,
					})
				}
				continue
			}
			// artifact 工具结果：发自定义 "artifact" 事件，并把它作为「执行时间线的一步」内联进
			// 当前段的 steps（类 Claude：推理/工具/产物按发生顺序交错）。不发普通 tool_end、不回填。
			if toolName == artifactToolName {
				if res := emitArtifactEvent(ctx, sessionID, srw, output); res != nil {
					fireSummaryIfTailReasoning() // 造物落定 = 上一段思考结束 → 补触发摘要
					steps = append(steps, MessageStep{
						Type:            "artifact",
						ArtifactID:      res.ArtifactID,
						ArtifactVersion: res.Version,
						ArtifactTitle:   res.Title,
						ArtifactType:    res.Type,
					})
				}
				continue
			}
			// 业务插件注册的「artifact 产出型工具」：结果同样是 artifact JSON →
			// 发 "artifact" 事件 + 时间线内联一步造物。与通用 artifact 工具的差别是【不 continue】：
			// 这类工具先跑一段重活(抓取/拆解)才产出造物，工具卡片是必要的进度反馈，仍走 tool_end 收尾。
			if isArtifactEmittingTool(toolName) {
				if res := emitArtifactEvent(ctx, sessionID, srw, output); res != nil {
					fireSummaryIfTailReasoning()
					steps = append(steps, MessageStep{
						Type:            "artifact",
						ArtifactID:      res.ArtifactID,
						ArtifactVersion: res.Version,
						ArtifactTitle:   res.Title,
						ArtifactType:    res.Type,
					})
				}
			}
			// image_generator 工具结果直接内联渲染：结果 JSON(含 image_urls) 作为工具步 output 回填，
			// 前端在工具步里出图卡(进度→图→积分→重新生成)，不落 artifact、不进右侧面板。
			matchedID := callID
			// 回填到已登记的 toolCall（按 callID 优先，退化按名称匹配未完成项）
			for i := len(toolCalls) - 1; i >= 0; i-- {
				if (callID != "" && toolCalls[i].ID == callID) ||
					(callID == "" && toolCalls[i].Name == toolName && toolCalls[i].Output == "") {
					toolCalls[i].Output = output
					matchedID = toolCalls[i].ID
					break
				}
			}
			// 时间线：回填对应工具步骤的 output
			if idx, ok := toolStepIdx[matchedID]; ok && idx >= 0 && idx < len(steps) {
				steps[idx].Output = output
			}
			emitToolEnd(ctx, srw, matchedID, toolName, output)
		}
	}

	// ===== 收尾：落库 + 标题 + 积分 + updated_at + end，逐条对齐 ProcessMessageStream 尾部 =====

	// 落库最后一段（多 agent 时是最后发言 agent 的回答；单 agent 时即整段回答 = 一条消息）。
	// flushSegment 已内含「该段 reasoning/tools 回填」，无需在此重复保存，避免错挂或重复写入。
	lastSegmentContent := finalContent
	finalHasArtifactStep := false
	for _, s := range steps {
		if s.Type == "artifact" {
			finalHasArtifactStep = true
			break
		}
	}
	hadFinalSegment := finalContent != "" || len(finalMultiContent) > 0 ||
		reasoningContent != "" || len(filterToolCalls(toolCalls)) > 0 || finalHasArtifactStep
	if hadFinalSegment {
		flushSegment()
	} else {
		global.GVA_LOG.Warn("跳过消息保存",
			zap.String("sessionID", sessionID),
			zap.Bool("contentEmpty", true),
			zap.Bool("saveMessageFuncNil", saveMessageFunc == nil))
	}

	// 标题更新（仅当会话无标题时）。
	// 纯生图轮次(image_generator ReturnDirectly)没有 assistant 正文，lastSegmentContent 为空——
	// 退化用生图 prompt 作标题依据，避免这类会话永远停在"新对话"。
	titleBasis := lastSegmentContent
	if titleBasis == "" {
		titleBasis = imageStepTitleBasis(steps)
	}
	if titleBasis != "" && summaryFunc != nil && updateSessionFunc != nil {
		updateADKSessionTitle(ctx, sessionID, titleBasis, summaryFunc, updateSessionFunc)
	}

	// 积分扣除
	if deductPointsFunc != nil && totalTokens > 0 {
		remarks := fmt.Sprintf("AI对话消耗，会话ID: %s", sessionID)
		if err := deductPointsFunc(ctx, sessionID, promptTokens, completionTokens, cachedTokens, remarks); err != nil {
			global.GVA_LOG.Error("扣除积分失败",
				zap.Error(err),
				zap.String("sessionID", sessionID),
				zap.Int("tokens", totalTokens))
		}
	}

	// 更新会话活动时间
	if sessionUUID, parseErr := agentuuid.Parse(sessionID, "sessionID"); parseErr != nil {
		global.GVA_LOG.Error("解析会话ID失败", zap.Error(parseErr), zap.String("sessionID", sessionID))
	} else {
		if err := global.GVA_DB.Exec(
			"UPDATE agent_sessions SET updated_at = NOW() WHERE session_id = ?",
			sessionUUID,
		).Error; err != nil {
			global.GVA_LOG.Error("更新会话活动时间失败", zap.Error(err), zap.String("sessionID", sessionID))
		}
	}

	// 结束事件
	srw.SendEventHelper(ctx, "", "end", "[DONE]")
	global.GVA_LOG.Debug("ADK 对话流程结束，已发送[DONE]事件", zap.String("sessionID", sessionID))
	return nil
}

// processADKAssistant 消费一个 assistant MessageVariant：
// 推送增量 "message" / "reasoning" 与 "token_usage"，返回累积文本、推理、token、本轮工具调用。
func processADKAssistant(ctx context.Context, sessionID string, srw *SSEResponseWriter,
	mv *adk.MessageVariant) (content string, reasoning string, totalTokens int, promptTokens int, completionTokens int, cachedTokens int, toolCalls []ToolCall, multiContent []schema.ChatMessagePart) {

	// 流式工具调用按 Index 合并分片：首帧带 id/name，后续帧只追加 arguments。
	// 否则每帧都当成新工具调用 → tool_start 重复发、arguments 残缺。
	toolByIndex := make(map[int]*ToolCall)
	toolOrder := make([]int, 0, 2)
	lastArtifactContentLen := 0 // 流式 artifact：已下发的 content 长度，避免重复发同样前缀
	lastRenderUILen := 0        // 流式 render_ui(a2ui 造物)：已下发的组件树长度；-1 = 判定 question 永不发流

	emit := func(msg *schema.Message) {
		if msg == nil {
			return
		}
		// 累积 MultiContent（对齐 ProcessMessageStream：原样保留多模态分片用于落库）
		if len(msg.MultiContent) > 0 {
			multiContent = append(multiContent, msg.MultiContent...)
		}
		// message 增量（对齐 ProcessMessageStream：Content 为空则尝试 MultiContent 文本）
		text := msg.Content
		if text == "" && len(msg.MultiContent) > 0 {
			for _, part := range msg.MultiContent {
				if part.Type == "text" && part.Text != "" {
					text += part.Text
				}
			}
		}
		if text != "" {
			srw.SendEventHelper(ctx, sessionID, "message", SSEMessage{Output: text})
			content += text
		}
		// reasoning 增量（对齐 OnEndWithStreamOutput）
		if msg.ReasoningContent != "" {
			reasoning += msg.ReasoningContent
			reasoningInfo := map[string]interface{}{
				"type":    "reasoning",
				"content": msg.ReasoningContent,
			}
			if b, err := json.Marshal(reasoningInfo); err == nil {
				srw.SendEventHelper(ctx, sessionID, "reasoning", string(b))
			} else {
				global.GVA_LOG.Error("推理内容序列化失败", zap.Error(err))
			}
		}
		// token 用量（对齐 LoggerCallback：取 response_meta.usage.total_tokens 并发 token_usage）
		if msg.ResponseMeta != nil && msg.ResponseMeta.Usage != nil && msg.ResponseMeta.Usage.TotalTokens > 0 {
			totalTokens = msg.ResponseMeta.Usage.TotalTokens
			promptTokens = msg.ResponseMeta.Usage.PromptTokens
			completionTokens = msg.ResponseMeta.Usage.CompletionTokens
			// 缓存命中细分：claude 组件填 CacheReadInputTokens、openai 兼容填 prompt_tokens_details.cached_tokens
			cachedTokens = msg.ResponseMeta.Usage.PromptTokenDetails.CachedTokens
			tokenInfo := map[string]interface{}{
				"total_tokens": float64(totalTokens),
			}
			if b, err := json.Marshal(tokenInfo); err == nil {
				srw.SendEventHelper(ctx, "", "token_usage", string(b))
			}
		}
		// 收集工具调用：按 Index 合并流式分片
		for i, tc := range msg.ToolCalls {
			idx := i
			if tc.Index != nil {
				idx = *tc.Index
			}
			if existing, ok := toolByIndex[idx]; ok {
				existing.Arguments += tc.Function.Arguments
				if existing.ID == "" {
					existing.ID = tc.ID
				}
				if existing.Name == "" {
					existing.Name = tc.Function.Name
				}
			} else {
				toolByIndex[idx] = &ToolCall{
					ID:        tc.ID,
					Type:      defaultToolType(tc.Type),
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				}
				toolOrder = append(toolOrder, idx)
			}
		}
		// 流式 artifact / render_ui：把正在累积的工具参数增量下发，让右侧面板边生成边渲染。
		for _, ai := range toolOrder {
			c := toolByIndex[ai]
			if c == nil {
				continue
			}
			switch c.Name {
			case artifactToolName:
				emitArtifactStreamDelta(ctx, srw, c.Arguments, &lastArtifactContentLen)
			case renderUIToolName:
				emitRenderUIStreamDelta(ctx, srw, c.Arguments, &lastRenderUILen)
			}
		}
	}

	if mv.IsStreaming && mv.MessageStream != nil {
		for {
			frame, err := mv.MessageStream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				if err.Error() != "context canceled" {
					global.GVA_LOG.Error("ADK assistant 流接收错误", zap.Error(err), zap.String("sessionID", sessionID))
				}
				break
			}
			emit(frame)
		}
	} else {
		emit(mv.Message)
	}
	// 合并后的工具调用按出现顺序输出，每个 Index 仅一条（args 已拼全）
	for _, idx := range toolOrder {
		if c := toolByIndex[idx]; c != nil {
			toolCalls = append(toolCalls, *c)
		}
	}
	return content, reasoning, totalTokens, promptTokens, completionTokens, cachedTokens, toolCalls, multiContent
}

// processADKTool 消费一个 Tool MessageVariant，返回工具输出文本、callID、toolName。
func processADKTool(ctx context.Context, mv *adk.MessageVariant) (output string, callID string, toolName string) {
	toolName = mv.ToolName
	collect := func(msg *schema.Message) {
		if msg == nil {
			return
		}
		output += msg.Content
		if callID == "" {
			callID = msg.ToolCallID
		}
		if toolName == "" {
			toolName = msg.ToolName
		}
	}
	if mv.IsStreaming && mv.MessageStream != nil {
		for {
			frame, err := mv.MessageStream.Recv()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				if err.Error() != "context canceled" {
					global.GVA_LOG.Error("ADK tool 流接收错误", zap.Error(err))
				}
				break
			}
			collect(frame)
		}
	} else {
		collect(mv.Message)
	}
	return output, callID, toolName
}

// renderUIToolName 生成式UI(A2UI)工具名，桥侧据此特殊处理（发 "ui" 事件 + 落库 ui 消息）。
const renderUIToolName = "render_ui"

// 终结型提问工具名。桥侧在调用阶段把参数组装成 question 组件走提问面板，结果阶段吞掉确认文本；
// ReturnDirectly 保证调用后本轮即结束。含 Claude 原生别名 AskUserQuestion(开思考时常按先验调用它)。
const askQuestionToolName = "ask_question"

func isAskQuestionTool(name string) bool {
	return name == "ask_question" || name == "AskUserQuestion"
}

// buildQuestionUIFromAskArgs 把 ask_question 的结构化参数({question,options[],multiple})
// 组装成与 render_ui question 完全一致的组件 JSON({"type":"question",...})，前端零改动复用提问面板。
// 参数不合法或 question 为空则返回 ""（跳过，不下发空面板）。
func buildQuestionUIFromAskArgs(args string) string {
	var in struct {
		Question string   `json:"question"`
		Options  []string `json:"options"`
		Multiple bool     `json:"multiple"`
	}
	if err := json.Unmarshal([]byte(args), &in); err != nil {
		// 参数被截断/不合法时尝试修复（超长选项偶发写断）
		if fixed, ok := RepairPartialJSON(args); ok {
			_ = json.Unmarshal([]byte(fixed), &in)
		}
	}
	if strings.TrimSpace(in.Question) == "" {
		return ""
	}
	node := map[string]any{
		"type":     "question",
		"question": in.Question,
	}
	if len(in.Options) > 0 {
		node["options"] = in.Options
	}
	if in.Multiple {
		node["multiple"] = true
	}
	b, err := json.Marshal(node)
	if err != nil {
		return ""
	}
	return string(b)
}

// handleRenderUICall 处理 render_ui 工具调用：
//   - 发自定义 SSE 事件 "ui"，payload = 该工具调用的 arguments（即 UI-JSON 字符串）；
//   - 落库一条 ui 消息：Role=tool、multi_content[0].type="agent_ui"、text=UI-JSON。
//
// 不发普通 tool_start/tool_end，不计入普通 toolCalls，普通工具不受影响。
// segmentName 用于让该 ui 消息的 agent_name 与当前发言段一致（专家段带名，主管段为 NULL）。
// ParseRenderUIArguments 解析 render_ui 的原始入参：
// 兼容 {"ui": <组件树|字符串>} 包装与直接组件树两种形态，返回归一化后的组件树 JSON、
// 是否为 question 提问组件、以及可用作造物标题的文本(title/question)。
// 解析失败返回 tree == nil。放在 agent_builder（而非 tools 包）以避免 import 环
// （tools 已 import agent_builder），service 侧的会话感知 render_ui 工具也复用它。
func ParseRenderUIArguments(args string) (tree json.RawMessage, isQuestion bool, title string) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(args), &probe); err != nil {
		return nil, false, ""
	}
	node := probe
	raw := json.RawMessage(args)
	if _, hasType := probe["type"]; !hasType {
		if inner, ok := probe["ui"]; ok {
			// ui 可能是对象，也可能是双重编码的字符串
			var innerObj map[string]json.RawMessage
			if err := json.Unmarshal(inner, &innerObj); err == nil {
				node, raw = innerObj, inner
			} else {
				var s string
				if json.Unmarshal(inner, &s) == nil {
					if err := json.Unmarshal([]byte(s), &innerObj); err == nil {
						node, raw = innerObj, json.RawMessage(s)
					}
				}
			}
		}
	}
	var typ string
	if t, ok := node["type"]; ok {
		_ = json.Unmarshal(t, &typ)
	}
	for _, key := range []string{"title", "question"} {
		if v, ok := node[key]; ok {
			var s string
			if json.Unmarshal(v, &s) == nil && s != "" {
				title = s
				break
			}
		}
	}
	return raw, typ == "question", title
}

// SplitRenderUIArguments 在 ParseRenderUIArguments 基础上，把「嵌在大 UI 里的 question 节点」
// 摘出来（模型有时不按约定单独调用 question，而是塞进 card.children）：
//   - rootIsQuestion：整棵树就是 question（走提问面板通道，questions 为空）
//   - questions：从树里摘除的嵌套 question 节点（各自单独走提问面板）
//   - tree：摘除 question 后的剩余组件树（走造物）；可能被摘空(用 IsEmptyUITree 判断)
func SplitRenderUIArguments(args string) (tree json.RawMessage, questions []json.RawMessage, rootIsQuestion bool, title string) {
	raw, isQ, t := ParseRenderUIArguments(args)
	if raw == nil {
		return nil, nil, false, ""
	}
	if isQ {
		return raw, nil, true, t
	}
	var node map[string]any
	if err := json.Unmarshal(raw, &node); err != nil {
		return raw, nil, false, t
	}
	extracted := extractQuestionNodes(node)
	if len(extracted) == 0 {
		return raw, nil, false, t
	}
	cleaned, err := json.Marshal(node)
	if err != nil {
		return raw, nil, false, t
	}
	for _, q := range extracted {
		if b, e := json.Marshal(q); e == nil {
			questions = append(questions, b)
		}
	}
	return cleaned, questions, false, t
}

// extractQuestionNodes 深度遍历 children，摘除 type=="question" 的节点并返回（原地修改树）。
func extractQuestionNodes(node map[string]any) []map[string]any {
	out := []map[string]any{}
	children, ok := node["children"].([]any)
	if !ok {
		return out
	}
	kept := make([]any, 0, len(children))
	for _, c := range children {
		m, isMap := c.(map[string]any)
		if !isMap {
			kept = append(kept, c)
			continue
		}
		if typ, _ := m["type"].(string); typ == "question" {
			out = append(out, m)
			continue
		}
		out = append(out, extractQuestionNodes(m)...)
		kept = append(kept, m)
	}
	node["children"] = kept
	return out
}

// IsEmptyUITree 判断组件树在摘除 question 后是否已无实质内容（children 空且无 text/表格），
// 此时不值得建造物。
func IsEmptyUITree(tree json.RawMessage) bool {
	var node map[string]any
	if err := json.Unmarshal(tree, &node); err != nil {
		return false
	}
	if children, ok := node["children"].([]any); ok && len(children) > 0 {
		return false
	}
	for _, key := range []string{"text", "columns", "rows", "items"} {
		if _, ok := node[key]; ok {
			return false
		}
	}
	return true
}

func handleRenderUICall(
	ctx context.Context,
	sessionID string,
	srw *SSEResponseWriter,
	uiJSON string,
	segmentName string,
	saveMessageFunc func(context.Context, string, *schema.Message) error,
) {
	// 1) 下发 "ui" 事件：payload 直接是 UI-JSON 字符串（前端 JSON.parse 即得组件树）。
	srw.SendEventHelper(ctx, "", "ui", uiJSON)

	// 2) 落库一条 ui 消息，供历史还原（GetHistoryRaw 识别 type=="agent_ui" 平铺 isUI/ui）。
	if saveMessageFunc == nil {
		return
	}
	msg := schema.Message{
		Role: schema.Tool,
		Name: segmentName,
		MultiContent: []schema.ChatMessagePart{
			{Type: "agent_ui", Text: uiJSON},
		},
	}
	if err := saveMessageFunc(ctx, sessionID, &msg); err != nil {
		global.GVA_LOG.Error("保存生成式UI消息失败", zap.Error(err), zap.String("sessionID", sessionID))
	}
}

// artifactToolName artifact 工具名，桥侧据此特殊处理（发 "artifact" 事件 + 落指针消息）。
const artifactToolName = "artifact"

// imageStepTitleBasis 从生图工具步里取一段可作会话标题依据的文本(优先结果 prompt，退化调用参数 prompt)。
// 纯生图轮次无 assistant 正文，用它兜底生成标题。返回空串表示没有可用依据。
func imageStepTitleBasis(steps []MessageStep) string {
	for _, s := range steps {
		if s.Type != "tool" || s.Name != "image_generator" {
			continue
		}
		var out struct {
			Prompt string `json:"prompt"`
		}
		if s.Output != "" && json.Unmarshal([]byte(s.Output), &out) == nil && out.Prompt != "" {
			return out.Prompt
		}
		var args struct {
			Prompt string `json:"prompt"`
		}
		if s.Arguments != "" && json.Unmarshal([]byte(s.Arguments), &args) == nil && args.Prompt != "" {
			return args.Prompt
		}
	}
	return ""
}

// artifactToolOutput artifact 工具结果 JSON 的形状（与 service.artifactToolResult 对齐）。
type artifactToolOutput struct {
	OK         bool   `json:"ok"`
	ArtifactID string `json:"artifactId"`
	Version    int    `json:"version"`
	Type       string `json:"type"`
	Title      string `json:"title"`
	Language   string `json:"language"`
	Command    string `json:"command"`
	Content    string `json:"content"`
}

// emitArtifactEvent 处理 artifact 工具结果：
//   - 解析工具结果 JSON（service 已应用 create/update/rewrite 并落库一个新版本）；
//   - 应用失败（ok=false，如 old_str 未命中）则不下发、返回 nil——模型已收到错误说明会自纠；
//   - 成功则发自定义 SSE 事件 "artifact"（payload = 结果 JSON，含完整内容，前端即时渲染面板）并返回解析结果，
//     供调用方把它作为「执行时间线的一步」(artifact step) 内联进当前 assistant 消息的 steps（类 Claude 交错流）。
func emitArtifactEvent(ctx context.Context, sessionID string, srw *SSEResponseWriter, output string) *artifactToolOutput {
	var res artifactToolOutput
	if err := json.Unmarshal([]byte(output), &res); err != nil {
		global.GVA_LOG.Warn("解析 artifact 工具结果失败", zap.Error(err), zap.String("sessionID", sessionID))
		return nil
	}
	if !res.OK || res.ArtifactID == "" {
		return nil
	}
	// 下发最终 "artifact" 事件：payload 直接是工具结果 JSON（前端 JSON.parse 即得 artifact 内容）。
	srw.SendEventHelper(ctx, "", "artifact", output)
	return &res
}

// uiTypeValueRe 从流式累积的 render_ui 参数里提取第一个【完整】的 type 值(带右引号才算写完)。
var uiTypeValueRe = regexp.MustCompile(`"type"\s*:\s*"([a-zA-Z0-9_-]+)"`)

// emitRenderUIStreamDelta 在 render_ui 工具参数流式累积过程中，把组件树 JSON 的累积快照
// 作为 a2ui 造物增量下发("artifact_stream" 事件)，前端容错解析半截 JSON 渐进渲染卡片——
// 让 UI 卡片像 HTML artifact 一样边生成边出现，而不是全部输出完才展示。
// question 组件走提问面板【绝不能发流】(发了面板会挂"生成中"空占位无收尾)：
// 必须等根 type 的值完整写出后才决定——question 永久禁发(lastLen=-1)，其余才开始发。
// 不能只看 `"type"` 字样：它比值先出现，抢跑一帧就会误开面板。
func emitRenderUIStreamDelta(ctx context.Context, srw *SSEResponseWriter, args string, lastLen *int) {
	if *lastLen < 0 {
		return
	}
	m := uiTypeValueRe.FindStringSubmatch(args)
	if m == nil {
		return // type 值尚未完整，形态未知，先不发
	}
	if m[1] == "question" {
		*lastLen = -1
		return
	}
	if len(args) <= *lastLen {
		return
	}
	*lastLen = len(args)
	title, _ := partialJSONString(args, "title")
	payload := map[string]string{"content": args, "title": title, "type": "application/vnd.a2ui"}
	if b, err := json.Marshal(payload); err == nil {
		srw.SendEventHelper(ctx, "", "artifact_stream", string(b))
	}
}

// emitArtifactStreamDelta 在 artifact 工具参数流式累积过程中，把 content 字段的增量下发为
// "artifact_stream" 事件，让右侧面板边生成边渲染（仅 create/rewrite 有完整 content；update 无）。
// lastLen 记录已发长度，避免重复发同样前缀。
func emitArtifactStreamDelta(ctx context.Context, srw *SSEResponseWriter, args string, lastLen *int) {
	content, _ := partialJSONString(args, "content")
	if content == "" || len(content) <= *lastLen {
		return
	}
	*lastLen = len(content)
	title, _ := partialJSONString(args, "title")
	typ, _ := partialJSONString(args, "type")
	payload := map[string]string{"content": content, "title": title, "type": typ}
	if b, err := json.Marshal(payload); err == nil {
		srw.SendEventHelper(ctx, "", "artifact_stream", string(b))
	}
}

// partialJSONString 从（可能未闭合的）JSON 文本里抽取某个字符串字段的值，支持流式半截内容。
// 返回 (值, 是否已闭合)。用于在 artifact 工具参数还没完整时就拿到 content 做流式渲染。
// 容忍模型生成的各种空白（如 "content" : "..."）。
func partialJSONString(jsonText, key string) (string, bool) {
	keyMarker := `"` + key + `"`
	ki := strings.Index(jsonText, keyMarker)
	if ki < 0 {
		return "", false
	}
	p := ki + len(keyMarker)
	isWS := func(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }
	for p < len(jsonText) && isWS(jsonText[p]) {
		p++
	}
	if p >= len(jsonText) || jsonText[p] != ':' {
		return "", false
	}
	p++
	for p < len(jsonText) && isWS(jsonText[p]) {
		p++
	}
	if p >= len(jsonText) || jsonText[p] != '"' {
		return "", false // 值还没开始（或非字符串）
	}
	rest := jsonText[p+1:]
	var b strings.Builder
	for j := 0; j < len(rest); j++ {
		c := rest[j]
		if c == '\\' {
			if j+1 >= len(rest) {
				break // 转义不完整，先停
			}
			n := rest[j+1]
			switch n {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			case '/':
				b.WriteByte('/')
			case 'u':
				if j+5 < len(rest) {
					if code, err := strconv.ParseInt(rest[j+2:j+6], 16, 32); err == nil {
						b.WriteRune(rune(code))
					}
					j += 4
				}
			default:
				b.WriteByte(n)
			}
			j++ // 跳过被转义的字符
		} else if c == '"' {
			return b.String(), true // 已闭合（完整）
		} else {
			b.WriteByte(c)
		}
	}
	return b.String(), false // 未闭合（半截）
}

// emitToolStart 发 tool_start 事件（字段对齐 LoggerCallback.OnStart）。
func emitToolStart(ctx context.Context, srw *SSEResponseWriter, call ToolCall) {
	callInfo := map[string]interface{}{
		"id":        call.ID,
		"type":      "function",
		"name":      call.Name,
		"arguments": call.Arguments,
		"status":    "start",
	}
	if b, err := json.Marshal(callInfo); err == nil {
		srw.SendEventHelper(ctx, "", "tool_start", string(b))
	} else {
		global.GVA_LOG.Error("序列化工具调用信息失败", zap.Error(err))
	}
}

// emitAgentActive 发 "agent_active" 事件，payload {"agent": <当前发言 agent 名>}。
// 多 agent 新增事件；前端旧逻辑不处理也不报错。
func emitAgentActive(ctx context.Context, srw *SSEResponseWriter, agentName string) {
	info := map[string]interface{}{"agent": agentName}
	if b, err := json.Marshal(info); err == nil {
		srw.SendEventHelper(ctx, "", "agent_active", string(b))
	} else {
		global.GVA_LOG.Error("序列化 agent_active 失败", zap.Error(err))
	}
}

// emitAgentTransfer 发 "agent_transfer" 事件，payload {"from": <交接发起方>, "to": <目标专家>}。
// 多 agent 新增事件；前端旧逻辑不处理也不报错。
func emitAgentTransfer(ctx context.Context, srw *SSEResponseWriter, from, to string) {
	info := map[string]interface{}{"from": from, "to": to}
	if b, err := json.Marshal(info); err == nil {
		srw.SendEventHelper(ctx, "", "agent_transfer", string(b))
	} else {
		global.GVA_LOG.Error("序列化 agent_transfer 失败", zap.Error(err))
	}
	global.GVA_LOG.Info("Agent 交接", zap.String("from", from), zap.String("to", to))
}

// emitToolEnd 发 tool_end 事件（字段对齐 LoggerCallback.OnEnd）。
func emitToolEnd(ctx context.Context, srw *SSEResponseWriter, callID, name, output string) {
	callInfo := map[string]interface{}{
		"id":     callID,
		"name":   name,
		"output": output,
		"status": "complete",
	}
	if b, err := json.Marshal(callInfo); err == nil {
		srw.SendEventHelper(ctx, "", "tool_end", string(b))
	} else {
		global.GVA_LOG.Error("序列化工具调用完成信息失败", zap.Error(err))
	}
}

// updateADKSessionTitle 仅当会话无标题时用 summary 生成标题（逐字对齐 ProcessMessageStream）。
func updateADKSessionTitle(ctx context.Context, sessionID, content string,
	summaryFunc func(context.Context, string) string,
	updateSessionFunc func(context.Context, interface{}) error) {

	var currentTitle string
	sessionUUID, parseErr := agentuuid.Parse(sessionID, "sessionID")
	if parseErr != nil {
		global.GVA_LOG.Error("解析会话ID失败", zap.Error(parseErr), zap.String("sessionID", sessionID))
		return
	}
	if err := global.GVA_DB.Raw(
		"SELECT COALESCE(title, '') FROM agent_sessions WHERE session_id = ?",
		sessionUUID,
	).Scan(&currentTitle).Error; err != nil {
		global.GVA_LOG.Error("查询会话标题失败", zap.Error(err), zap.String("sessionID", sessionID))
		return
	}
	if currentTitle != "" {
		global.GVA_LOG.Debug("会话已有标题，跳过标题更新", zap.String("sessionID", sessionID), zap.String("currentTitle", currentTitle))
		return
	}

	global.GVA_LOG.Info("会话无标题，开始生成标题", zap.String("sessionID", sessionID))
	summary := summaryFunc(ctx, content)
	if summary == "" {
		// 快速模型缺失/失败时的兜底：标题永远为空会让会话从侧栏"消失"
		// (2026-07-30 起生产 fast 默认项损坏，6 天内所有新会话隐身)。
		// 退化用首条用户消息截断，保证发过消息的会话必有标题。
		summary = fallbackTitleFromFirstUserMessage(sessionUUID)
		if summary == "" {
			return
		}
		global.GVA_LOG.Warn("标题生成失败，使用首条用户消息兜底",
			zap.String("sessionID", sessionID), zap.String("title", summary))
	}
	sid, title := sessionID, summary
	updateReq := map[string]*string{
		"SessionID": &sid,
		"Title":     &title,
	}
	if err := updateSessionFunc(ctx, updateReq); err != nil {
		global.GVA_LOG.Error("更新会话标题失败", zap.Error(err), zap.String("sessionID", sessionID))
	} else {
		global.GVA_LOG.Info("会话标题更新成功", zap.String("sessionID", sessionID), zap.String("title", summary))
	}
}

// fallbackTitleFromFirstUserMessage 取首条用户消息的第一个 text 分片(压空白、截 20 字)作兜底标题。
// 无消息/无文本分片返回空串(会话保持无标题，前端显示「未命名会话」)。
func fallbackTitleFromFirstUserMessage(sessionUUID uuid.UUID) string {
	var txt string
	if err := global.GVA_DB.Raw(
		`SELECT COALESCE((
			SELECT p->>'text' FROM jsonb_array_elements(content) p
			WHERE p->>'type' = 'text' AND COALESCE(p->>'text', '') <> '' LIMIT 1
		), '')
		FROM agent_message WHERE session_id = ? AND role = 'user'
		ORDER BY created_at LIMIT 1`,
		sessionUUID,
	).Scan(&txt).Error; err != nil {
		global.GVA_LOG.Warn("查询首条用户消息失败，无法兜底标题", zap.Error(err), zap.String("sessionID", sessionUUID.String()))
		return ""
	}
	txt = strings.TrimSpace(strings.Join(strings.Fields(txt), " "))
	if r := []rune(txt); len(r) > 20 {
		return string(r[:20])
	}
	return txt
}

// filterToolCalls 跳过 name == "Tools" 的聚合调用（对齐 LoggerCallback.GetToolCalls）。
func filterToolCalls(in []ToolCall) []ToolCall {
	out := make([]ToolCall, 0, len(in))
	for _, call := range in {
		if call.Name != "Tools" {
			out = append(out, call)
		}
	}
	return out
}

// segmentNameForSave 把段所属 agent 名转换为落库时 schema.Message.Name 携带的值。
//   - 段名为空、或段名等于主持人(主管/主 agent)名 → 沿用历史哨兵 "assistant"，
//     SaveAgentMessage 据此把 agent_name 置 NULL。这保证单 agent（ADK 仍会把每个事件标成
//     主 agent 名）落库行为与改动前逐字一致，多 agent 时主管自己的段也不带名标签。
//   - 段名是被交接到的专家(子 agent，名字 ≠ 主持人) → 携带真实 agent 名落库到 agent_name。
func segmentNameForSave(segmentAgent, hostAgentName string) string {
	if segmentAgent == "" || segmentAgent == hostAgentName {
		return "assistant"
	}
	return segmentAgent
}

func defaultToolType(t string) string {
	if t == "" {
		return "function"
	}
	return t
}
