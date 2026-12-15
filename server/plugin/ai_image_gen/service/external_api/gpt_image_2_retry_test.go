package external_api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	neturl "net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

func TestGptImageCircuitUsesProviderAutobanResetTime(t *testing.T) {
	resetAt := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	generator := NewGptImage2Generator(config.Config{}, zap.NewNop())
	body := []byte(fmt.Sprintf(
		`{"error":{"message":"no available Codex auth candidates; earliest autoban reset at %s"}}`,
		resetAt.Format(time.RFC3339),
	))

	generator.openCircuit(http.StatusServiceUnavailable, body, errors.New("认证池不可用"))
	if !generator.circuitOpenUntil.Equal(resetAt) {
		t.Fatalf("熔断恢复时间 = %s，期望使用 Provider reset 时间 %s", generator.circuitOpenUntil, resetAt)
	}
}

func TestGptImageProviderErrorDoesNotExposeUnknownRawResponse(t *testing.T) {
	err := gptImageProviderError(http.StatusTeapot, []byte(`{"error":{"message":"internal-secret-detail"}}`))
	if strings.Contains(err.Error(), "internal-secret-detail") {
		t.Fatalf("未知 Provider 响应不应暴露给用户: %v", err)
	}
}

func TestGptImageInvalidRequestDoesNotOpenCircuit(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		if _, err := io.WriteString(w, `{"error":{"message":"invalid prompt"}}`); err != nil {
			t.Errorf("写入参数错误响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	for i := 0; i < 2; i++ {
		if _, err := generator.Generate(&ImageGenerateRequest{Prompt: "bad", AspectRatio: "1:1"}); err == nil {
			t.Fatalf("第 %d 次无效请求应失败", i+1)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("一个用户的 400 不应熔断其他请求，Provider 调用次数 = %d，期望 2", calls.Load())
	}
}

func TestGptImageCircuitAllowsOnlyOneHalfOpenProbe(t *testing.T) {
	generator := NewGptImage2Generator(config.Config{}, zap.NewNop())
	generator.circuitOpenUntil = time.Now().Add(-time.Second)
	generator.circuitMessage = "Provider 暂不可用"

	if _, err := generator.beginCircuitRequest(); err != nil {
		t.Fatalf("熔断到期后的首个探测请求应放行: %v", err)
	}
	if _, err := generator.beginCircuitRequest(); err == nil {
		t.Fatal("首个探测完成前，其余并发请求应快速失败")
	}
}

func TestIsSafeGptImageNetworkRetry(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "连接建立前拨号失败可安全重试",
			err: &neturl.Error{Op: "Post", URL: "https://provider.example/images", Err: &net.OpError{
				Op: "dial", Net: "tcp", Err: errors.New("connection refused"),
			}},
			want: true,
		},
		{
			name: "请求超时可能已被上游接收不可重试",
			err:  &neturl.Error{Op: "Post", URL: "https://provider.example/images", Err: context.DeadlineExceeded},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSafeGptImageNetworkRetry(tt.err); got != tt.want {
				t.Fatalf("isSafeGptImageNetworkRetry() = %v，期望 %v", got, tt.want)
			}
		})
	}
}

func TestGptImagePostNeverRetries503AfterReceivingHTTPResponse(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := io.WriteString(w, `{"error":{"message":"temporary upstream overload"}}`); err != nil {
			t.Errorf("写入临时错误响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	response, err := generator.postWithFallback(provider.URL, "application/json", []byte(`{"prompt":"test"}`), nil)
	if err != nil {
		t.Fatalf("瞬时 503 重试后应成功，实际错误: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("最终状态码 = %d，期望 503", response.StatusCode)
	}
	if calls.Load() != 1 {
		t.Fatalf("503 后不得自动重放付费 POST，Provider 调用次数 = %d，期望 1", calls.Load())
	}
}

func TestPrivateGptImagePostDoesNotRetryTransient503(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := io.WriteString(w, `{"error":{"message":"temporary upstream overload"}}`); err != nil {
			t.Errorf("写入临时错误响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	response, err := generator.postWithFallback(provider.URL, "application/json", []byte(`{"prompt":"private"}`), nil, true)
	if err != nil {
		t.Fatalf("明确的 HTTP 响应应交给上层分类，实际错误: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("最终状态码 = %d，期望 503", response.StatusCode)
	}
	if calls.Load() != 1 {
		t.Fatalf("私密付费 POST 不得自动重放，Provider 调用次数 = %d，期望 1", calls.Load())
	}
}

func TestGptImagePostDoesNotRetryAmbiguousGatewayTimeout(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusGatewayTimeout)
		if _, err := io.WriteString(w, `{"error":{"message":"upstream response timeout"}}`); err != nil {
			t.Errorf("写入网关超时响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	response, err := generator.postWithFallback(provider.URL, "application/json", []byte(`{"prompt":"test"}`), nil)
	if err != nil {
		t.Fatalf("明确的 HTTP 响应应交给上层分类，实际错误: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusGatewayTimeout {
		t.Fatalf("最终状态码 = %d，期望 504", response.StatusCode)
	}
	if calls.Load() != 1 {
		t.Fatalf("504 可能发生在请求已被上游受理后，Provider 调用次数 = %d，期望 1", calls.Load())
	}
}

func TestGptImageAuthPoolExhaustionFailsFastWithActionableError(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := io.WriteString(w, `{"error":{"message":"no available Codex auth candidates: all candidates are auto-banned by 429/401/402/403; earliest autoban reset at 2026-08-20T11:35:43+08:00"}}`); err != nil {
			t.Errorf("写入认证池错误响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	_, err := generator.Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
	if err == nil {
		t.Fatal("认证池耗尽时应返回错误，实际 err = nil")
	}
	if !strings.Contains(err.Error(), "无可用认证通道") {
		t.Fatalf("错误缺少管理员可操作提示: %v", err)
	}
	if strings.Contains(err.Error(), "autoban reset") || strings.Contains(err.Error(), "2026-08-20") {
		t.Fatalf("错误不应向用户暴露内部封禁细节: %v", err)
	}
	_, secondErr := generator.Generate(&ImageGenerateRequest{Prompt: "test again", AspectRatio: "1:1"})
	if secondErr == nil || !strings.Contains(secondErr.Error(), "无可用认证通道") {
		t.Fatalf("熔断期间应快速返回同类可操作错误，实际: %v", secondErr)
	}
	if calls.Load() != 1 {
		t.Fatalf("认证池耗尽后应熔断，连续两次生成的 Provider 调用次数 = %d，期望 1", calls.Load())
	}
}
