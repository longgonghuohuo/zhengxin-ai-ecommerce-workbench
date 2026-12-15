package service

import (
	"context"
	"errors"
	"strings"

	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// buildFastChatModel 用默认快速模型构造「协议感知」的 ChatModel。
// 必须走 agent_builder.BuildChatModel 按 provider.type 分流(anthropic/gemini/openai 兼容)：
// 直接 openai.NewChatModel 硬编码在默认快速模型为 Anthropic 原生协议时必然失败——
// 两种协议对 base_url 的语义不同(anthropic 由 SDK 自拼 /v1/messages，openai 兼容需 base 自带 /v1)。
func buildFastChatModel(ctx context.Context) (einoModel.ToolCallingChatModel, error) {
	llm, err := mmService.Service.DefaultService.GetDefaultFast(ctx)
	if err != nil {
		return nil, errors.New("未配置快速模型，请在「模型管理」设置默认快速模型")
	}
	if strings.TrimSpace(llm.Provider.ApiKey) == "" {
		return nil, errors.New("默认快速模型未配置 ApiKey")
	}
	cm, err := agent_builder.BuildChatModel(ctx, llm, agentModel.AgentModelConfig{}, "")
	if err != nil {
		return nil, err
	}
	// 与主聊天路径同款 429 退避重试：批量补全/标题/记忆蒸馏这类突发连续请求恰是限流高发面
	return agent_builder.WrapRetry(cm), nil
}

// isTruncatedOutput 判断模型输出是否因 token 上限被拦腰截断
// (openai 系 finish_reason=length，anthropic 系 stop_reason=max_tokens)。
// 「删旧写新」类整体替换必须先过这道检查——截断文档覆盖完整文档是不可逆的静默丢失。
func isTruncatedOutput(m *schema.Message) bool {
	if m == nil || m.ResponseMeta == nil {
		return false
	}
	switch m.ResponseMeta.FinishReason {
	case "length", "max_tokens":
		return true
	}
	return false
}
