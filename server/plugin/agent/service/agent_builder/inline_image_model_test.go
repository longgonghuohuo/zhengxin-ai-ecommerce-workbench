package agent_builder

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func allowLocalInlineImageFetch(t *testing.T) {
	t.Helper()
	previousValidate := validateInlineImageURL
	previousClientFactory := newInlineImageHTTPClient
	validateInlineImageURL = url.Parse
	newInlineImageHTTPClient = func(timeout time.Duration) *http.Client {
		return &http.Client{Timeout: timeout}
	}
	t.Cleanup(func() {
		validateInlineImageURL = previousValidate
		newInlineImageHTTPClient = previousClientFactory
	})
}

func TestBuildChatModelsAlwaysInlineRemoteImages(t *testing.T) {
	tests := []mmModel.Model{
		{
			Name: "gpt-5-test",
			Provider: mmModel.ModelProvider{
				Type:    "openai",
				ApiKey:  "test-key",
				BaseUrl: "https://api.openai.com/v1",
			},
		},
		{
			Name: "claude-opus-test",
			Provider: mmModel.ModelProvider{
				Type:    "anthropic",
				ApiKey:  "test-key",
				BaseUrl: "https://api.anthropic.com",
			},
		},
	}

	for _, llm := range tests {
		t.Run(llm.Provider.Type, func(t *testing.T) {
			chatModel, err := BuildChatModel(context.Background(), llm, agentModel.AgentModelConfig{}, ReasoningModeOff)
			if err != nil {
				t.Fatalf("构造 %s 模型失败: %v", llm.Provider.Type, err)
			}
			if _, ok := chatModel.(*inlineImageChatModel); !ok {
				t.Fatalf("%s 模型应统一启用图片内联，实际类型: %T", llm.Provider.Type, chatModel)
			}
		})
	}
}

func TestBuildAnthropicModelUsesInlineImagesForMuskLoveAI(t *testing.T) {
	chatModel, err := BuildChatModel(context.Background(), mmModel.Model{
		Name: "claude-opus-test",
		Provider: mmModel.ModelProvider{
			Type:    "anthropic",
			ApiKey:  "test-key",
			BaseUrl: "https://api.muskloveai.com/v1",
		},
	}, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if err != nil {
		t.Fatalf("构造 Anthropic 模型失败: %v", err)
	}
	if _, ok := chatModel.(*inlineImageChatModel); !ok {
		t.Fatalf("MuskLove AI Anthropic 模型应启用图片内联，实际类型: %T", chatModel)
	}
}

func TestInlineRemoteImages(t *testing.T) {
	allowLocalInlineImageFetch(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if _, err := w.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}); err != nil {
			t.Errorf("写入测试图片失败: %v", err)
		}
	}))
	defer srv.Close()
	inlineImageCache.Delete(srv.URL + "/a.png")

	orig := []*schema.Message{
		{Role: schema.User, Content: "纯文本不动"},
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "看图"},
			{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: srv.URL + "/a.png"}},
			{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: "data:image/png;base64,AAAA"}},
		}},
	}

	out, err := inlineRemoteImages(context.Background(), orig)
	if err != nil {
		t.Fatalf("图片内联失败: %v", err)
	}

	got := out[1].MultiContent[1].ImageURL.URL
	if !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Fatalf("远程图片没被内联: %q", got)
	}
	if out[1].MultiContent[2].ImageURL.URL != "data:image/png;base64,AAAA" {
		t.Fatalf("已是 data URI 的部分被改动了")
	}
	if out[1].MultiContent[0].Text != "看图" {
		t.Fatalf("文本部分被改动了")
	}
	// 写时复制：原消息(还要落库/给别的模型用)不能被就地改成 data URI
	if orig[1].MultiContent[1].ImageURL.URL != srv.URL+"/a.png" {
		t.Fatalf("原消息被就地污染: %q", orig[1].MultiContent[1].ImageURL.URL)
	}
	if out[0] != orig[0] {
		t.Fatalf("无图消息应原样复用，未复制")
	}
}

func TestInlineRemoteImagesReturnsErrorOnFailure(t *testing.T) {
	allowLocalInlineImageFetch(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	msgs := []*schema.Message{{Role: schema.User, MultiContent: []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: srv.URL + "/missing.png"}},
	}}}
	out, err := inlineRemoteImages(context.Background(), msgs)
	if err == nil {
		t.Fatal("下载失败时应返回错误，实际 err = nil")
	}
	if out != nil {
		t.Fatalf("下载失败时不应返回可继续发送的消息，实际: %+v", out)
	}
}

func TestInlineImageModelStopsBeforeProviderWhenDownloadFails(t *testing.T) {
	allowLocalInlineImageFetch(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	inner := &fakeModel{}
	wrapped := WrapInlineImages(inner)
	_, err := wrapped.Generate(context.Background(), []*schema.Message{{
		Role: schema.User,
		MultiContent: []schema.ChatMessagePart{{
			Type:     schema.ChatMessagePartTypeImageURL,
			ImageURL: &schema.ChatMessageImageURL{URL: srv.URL + "/missing.png"},
		}},
	}})
	if err == nil {
		t.Fatal("图片下载失败时应立即返回错误，实际 err = nil")
	}
	if !strings.Contains(err.Error(), "图片读取失败") {
		t.Fatalf("错误应为用户可理解的图片读取提示，实际: %v", err)
	}
	if inner.calls != 0 {
		t.Fatalf("图片下载失败后不应再请求模型，实际调用 %d 次", inner.calls)
	}
}

func TestFetchImageAsDataURIRejectsPrivateAddress(t *testing.T) {
	_, err := fetchImageAsDataURI(context.Background(), "http://127.0.0.1/internal.png")
	if err == nil {
		t.Fatal("图片内联必须拒绝私网地址")
	}
}

func TestFetchImageAsDataURIRejectsNonImageContent(t *testing.T) {
	allowLocalInlineImageFetch(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write([]byte("<html>not an image</html>")); err != nil {
			t.Errorf("写入测试响应失败: %v", err)
		}
	}))
	defer srv.Close()

	_, err := fetchImageAsDataURI(context.Background(), srv.URL+"/fake.png")
	if err == nil {
		t.Fatal("图片内联必须拒绝伪装成图片 URL 的非图片内容")
	}
}

func TestBoundedInlineImageCacheEvictsOldestEntry(t *testing.T) {
	cache := newBoundedInlineImageCache(2)
	cache.LoadOrStore("first", "data:first")
	cache.LoadOrStore("second", "data:second")
	cache.LoadOrStore("third", "data:third")

	if _, ok := cache.Load("first"); ok {
		t.Fatal("缓存满后应淘汰最早图片")
	}
	if value, ok := cache.Load("third"); !ok || value != "data:third" {
		t.Fatalf("最新图片应保留在缓存中，实际 value=%v ok=%v", value, ok)
	}
}

func TestLoggerCallbackHidesImageDownloadTechnicalError(t *testing.T) {
	recorder := httptest.NewRecorder()
	srw, ok := NewSSEResponseWriter(recorder)
	if !ok {
		t.Fatal("创建测试 SSE writer 失败")
	}
	callback := NewLoggerCallback(srw, "test-session")
	callback.OnError(context.Background(), &callbacks.RunInfo{}, errors.New(
		"NodeRunError: "+imageReadUserMessage+": 下载图片失败: HTTP 404",
	))

	body := recorder.Body.String()
	if !strings.Contains(body, imageReadUserMessage) {
		t.Fatalf("响应缺少用户提示: %q", body)
	}
	if strings.Contains(body, "NodeRunError") || strings.Contains(body, "HTTP 404") {
		t.Fatalf("响应泄露了技术错误: %q", body)
	}
}
