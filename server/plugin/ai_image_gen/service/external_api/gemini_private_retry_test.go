package external_api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

func TestPrivateGeminiGenerationDoesNotFallbackToSecondPaidPost(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		if _, err := io.WriteString(w, `{"error":{"message":"temporary upstream overload"}}`); err != nil {
			t.Errorf("写入临时错误响应失败: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewGeminiGenerator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop())
	_, err := generator.Generate(&ImageGenerateRequest{Prompt: "secret prompt", PrivateContent: true})
	if err == nil {
		t.Fatal("503 应返回不确定结果错误")
	}
	if strings.Contains(err.Error(), "temporary upstream overload") || strings.Contains(err.Error(), "secret prompt") {
		t.Fatalf("私密任务错误不应暴露 Provider 正文或提示词: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("私密 Gemini 任务不得从非流式自动重放到流式，Provider 调用次数 = %d，期望 1", calls.Load())
	}
}
