package agent_builder

import (
	"context"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// 模型限流退避重试参数。DeepSeek 等服务商在瞬时突发时返回 429
// ("System protection triggered by request burst ... increase requests gradually before retrying")，
// 这类错误是瞬时、可重试的；退避后重发通常即成功，避免把错误直接抛给(尤其是对外匿名的)用户。
const (
	maxModelRetries  = 3
	baseRetryBackoff = 800 * time.Millisecond // 0.8s, 1.6s, 3.2s
)

// retryingChatModel 包装底层 ChatModel，对 429/限流/过载等瞬时错误做指数退避自动重试。
// 注意：eino-ext 的 openai/deepseek 适配器在 HTTP 非 2xx(含 429) 时是从 Generate()/Stream()
// 同步返回 error 的(流尚未建立)，因此在此层拦截重试是安全的，不会重复消费已产出的流。
type retryingChatModel struct {
	inner model.ToolCallingChatModel
}

// WrapRetry 给模型套上限流退避重试。inner 为 nil 时原样返回。
func WrapRetry(inner model.ToolCallingChatModel) model.ToolCallingChatModel {
	if inner == nil {
		return nil
	}
	return &retryingChatModel{inner: inner}
}

// isRetriableLLMError 判定是否为可重试的瞬时错误(限流/过载/暂时不可用)。
func isRetriableLLMError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, kw := range []string{
		"429", "too many requests", "request burst",
		"rate limit", "rate_limit", "ratelimit",
		"overloaded", "503", "service unavailable", "please try again",
	} {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

// waitBackoff 退避等待；ctx 取消(如用户停止生成)时立即返回 false，不再重试。
func waitBackoff(ctx context.Context, attempt int) bool {
	d := baseRetryBackoff << attempt
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (m *retryingChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var lastErr error
	for attempt := 0; attempt <= maxModelRetries; attempt++ {
		out, err := m.inner.Generate(ctx, input, opts...)
		if err == nil || !isRetriableLLMError(err) {
			return out, err
		}
		lastErr = err
		global.GVA_LOG.Warn("LLM瞬时限流，退避重试(Generate)",
			zap.Int("attempt", attempt+1), zap.Int("maxRetries", maxModelRetries), zap.Error(err))
		if attempt == maxModelRetries || !waitBackoff(ctx, attempt) {
			break
		}
	}
	return nil, lastErr
}

func (m *retryingChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	var lastErr error
	for attempt := 0; attempt <= maxModelRetries; attempt++ {
		out, err := m.inner.Stream(ctx, input, opts...)
		if err == nil || !isRetriableLLMError(err) {
			return out, err
		}
		lastErr = err
		global.GVA_LOG.Warn("LLM瞬时限流，退避重试(Stream)",
			zap.Int("attempt", attempt+1), zap.Int("maxRetries", maxModelRetries), zap.Error(err))
		if attempt == maxModelRetries || !waitBackoff(ctx, attempt) {
			break
		}
	}
	return nil, lastErr
}

func (m *retryingChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	inner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &retryingChatModel{inner: inner}, nil
}
