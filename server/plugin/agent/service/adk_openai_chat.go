package service

import (
	"context"
	"errors"
	"io"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"go.uber.org/zap"
)

// runADKForOpenAI 用 ADK runner 执行一次 agent，把事件流里的 assistant 纯文本增量
// 投递给 emit 回调；返回最终累计的完整文本与 token 用量。
//
// 说明：OpenAI 兼容链路有独立 wire 协议（OpenAIStreamChunk / chat.completion），
// 与后台 SSEMessage 协议不兼容，故不复用 HandleADKAgentStream，而是在 ADK 的
// agent 执行层接入（同样复用 BuildADKAgent），只把“纯文本增量”转译为 OpenAI 输出。
// 工具调用过程对 OpenAI 协议透明（与原 react 路径的 OpenAI 输出行为一致——只发文本）。
func runADKForOpenAI(
	ctx context.Context,
	llmModel model.ToolCallingChatModel,
	toolsList []tool.BaseTool,
	systemPrompt string,
	history []*schema.Message,
	userMsg *schema.Message,
	emit func(delta string),
) (fullContent string, usage *schema.TokenUsage) {
	adkAgent, err := agent_builder.BuildADKAgent(ctx, agent_builder.ADKAgentParams{
		Name:           "nuwa-agent",
		Model:          llmModel,
		Tools:          toolsList,
		ReturnDirectly: map[string]bool{"image_generator": true},
		SystemPrompt:   systemPrompt,
		History:        history,
	})
	if err != nil {
		global.GVA_LOG.Error("创建ADK代理失败(OpenAI链路)", zap.Error(err))
		return "", nil
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: adkAgent, EnableStreaming: true})
	iter := runner.Run(ctx, []adk.Message{userMsg})
	return consumeADKForText(ctx, iter, emit)
}

// consumeADKForText 消费 ADK 事件流，仅抽取 assistant 纯文本增量（非工具发起轮）
// 调用 emit，并累计完整文本 + token 用量（取最后一帧带 TotalTokens>0 的 Usage，含 prompt/completion/total）。
func consumeADKForText(
	ctx context.Context,
	iter *adk.AsyncIterator[*adk.AgentEvent],
	emit func(delta string),
) (fullContent string, usage *schema.TokenUsage) {
	if iter == nil {
		return "", nil
	}
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event == nil {
			continue
		}
		if event.Err != nil {
			if event.Err.Error() != "context canceled" {
				global.GVA_LOG.Error("ADK事件流出错(OpenAI链路)", zap.Error(event.Err))
			}
			break
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}
		mv := event.Output.MessageOutput
		if mv.Role != schema.Assistant {
			continue
		}

		collect := func(msg *schema.Message) {
			if msg == nil {
				return
			}
			text := msg.Content
			if text == "" && len(msg.MultiContent) > 0 {
				for _, part := range msg.MultiContent {
					if part.Type == "text" && part.Text != "" {
						text += part.Text
					}
				}
			}
			// 仅当本帧非工具发起（有文本且无 ToolCalls）时才作为回答文本投递
			if text != "" && len(msg.ToolCalls) == 0 {
				if emit != nil {
					emit(text)
				}
				fullContent += text
			}
			if msg.ResponseMeta != nil && msg.ResponseMeta.Usage != nil && msg.ResponseMeta.Usage.TotalTokens > 0 {
				usage = msg.ResponseMeta.Usage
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
						global.GVA_LOG.Error("ADK assistant 流接收错误(OpenAI链路)", zap.Error(err))
					}
					break
				}
				collect(frame)
			}
		} else {
			collect(mv.Message)
		}
	}
	return fullContent, usage
}
