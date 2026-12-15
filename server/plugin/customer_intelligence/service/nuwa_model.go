package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
	agentmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	mmservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

const maxCustomerAIContextRunes = 80000

type NuwaDefaultModel struct{}

func NewNuwaDefaultModel() *NuwaDefaultModel { return &NuwaDefaultModel{} }

func (*NuwaDefaultModel) Generate(ctx context.Context, customerContext CustomerAIContext, prompt string) (model.AIAnswer, error) {
	llm, err := mmservice.Service.DefaultService.GetDefaultLLM(ctx)
	if err != nil {
		return model.AIAnswer{}, &ContractError{Kind: ErrorServiceUnavailable, Message: "女娲尚未配置可用的默认 AI 模型", Cause: err}
	}
	chatModel, err := agent_builder.BuildChatModel(ctx, llm, agentmodel.AgentModelConfig{}, "off")
	if err != nil {
		return model.AIAnswer{}, &ContractError{Kind: ErrorServiceUnavailable, Message: "默认 AI 模型初始化失败", Cause: err, Retryable: true}
	}
	encoded, err := json.Marshal(customerContext)
	if err != nil {
		return model.AIAnswer{}, &ContractError{Kind: ErrorInvalidResponse, Message: "客户上下文编码失败", Cause: err}
	}
	runes := []rune(string(encoded))
	truncated := 0
	if len(runes) > maxCustomerAIContextRunes {
		truncated = len(runes) - maxCustomerAIContextRunes
		runes = runes[:maxCustomerAIContextRunes]
	}
	system := "你是客户交付分析助手。只能依据给出的客户或会议资料回答。清楚区分已知事实、合理推断和建议；没有证据就明确说不知道。不要泄露其他客户，不要编造 customer_uid、客户经理或会议结论。回答使用中文，引用证据时写出 evidence_id。"
	user := fmt.Sprintf("资料上下文(JSON)：\n%s\n\n用户问题：%s", string(runes), strings.TrimSpace(prompt))
	response, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(system),
		schema.UserMessage(user),
	})
	if err != nil {
		return model.AIAnswer{}, &ContractError{Kind: ErrorServiceUnavailable, Message: "AI 回答失败，请稍后重试", Cause: err, Retryable: true}
	}
	if response == nil || strings.TrimSpace(response.Content) == "" {
		return model.AIAnswer{}, &ContractError{Kind: ErrorInvalidResponse, Message: "AI 返回了空回答"}
	}
	notice := "已调用女娲默认模型；上下文由服务端绑定当前客户并基于已确认飞书资料生成。"
	if truncated > 0 {
		notice = fmt.Sprintf("已调用女娲默认模型；由于上下文容量限制，尾部截断了 %d 个字符。", truncated)
	}
	return model.AIAnswer{
		CustomerUID:   customerContext.Detail.Customer.CustomerUID,
		Facts:         strings.TrimSpace(response.Content),
		Inferences:    "推断与建议已包含在上方模型回答中，并应以证据引用为准。",
		Suggestions:   "如需核验，请打开下方证据原文。",
		Citations:     citationsFromEvidence(customerContext.Evidence),
		DataAsOf:      customerContext.Detail.Customer.DataAsOf,
		ModelMode:     "nuwa_default",
		ModelCalled:   true,
		ContextNotice: notice,
	}, nil
}
