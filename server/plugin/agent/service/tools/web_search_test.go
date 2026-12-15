package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// 直连真实 API 的联通性测试（消耗一次配额）：默认跳过，手动验证时
// RUN_WEB_SEARCH_IT=1 go test ./plugin/agent/service/tools/ -run TestWebSearchLive -v
func TestWebSearchLive(t *testing.T) {
	if testing.Short() || os.Getenv("RUN_WEB_SEARCH_IT") == "" {
		t.Skip("联网测试，设置 RUN_WEB_SEARCH_IT=1 后手动运行")
	}
	tool := &WebSearchTool{}
	out, err := tool.InvokableRun(context.Background(), `{"query":"双肩背包 面料 趋势","count":3}`)
	if err != nil {
		t.Fatalf("调用出错: %v", err)
	}
	var parsed struct {
		Query   string `json:"query"`
		Results []struct {
			Title string `json:"title"`
			Url   string `json:"url"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("输出不是预期JSON形状: %v\n%s", err, out)
	}
	if len(parsed.Results) == 0 {
		t.Fatalf("没有结果: %s", out)
	}
	if parsed.Results[0].Title == "" || parsed.Results[0].Url == "" {
		t.Fatalf("结果缺 title/url(前端渲染依赖): %s", out)
	}
	t.Logf("OK: %d 条结果，首条: %s", len(parsed.Results), parsed.Results[0].Title)
}

// TestBraveSearchParse 用本地假服务验证 Brave 响应的字段映射（离线，不耗配额）。
func TestBraveSearchParse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/res/v1/web/search" {
			t.Errorf("路径不对: %s", r.URL.Path)
		}
		if r.Header.Get("X-Subscription-Token") != "test-key" {
			t.Errorf("鉴权头不对: %q", r.Header.Get("X-Subscription-Token"))
		}
		if got := r.URL.Query().Get("q"); got != "golang" {
			t.Errorf("query 不对: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"web":{"results":[
			{"title":"Go 语言","url":"https://go.dev","description":"The <strong>Go</strong> programming language","page_age":"2026-07-18T08:00:00","profile":{"name":"Go"},"meta_url":{"hostname":"go.dev"}},
			{"title":"无作者站点","url":"https://example.com","description":"desc","meta_url":{"hostname":"example.com"}}
		]}}`))
	}))
	defer srv.Close()

	hits, errText := braveSearch(context.Background(), searchEngine{Type: "brave", APIKey: "test-key", BaseURL: srv.URL}, "golang", 5)
	if errText != "" {
		t.Fatalf("不应报错: %s", errText)
	}
	if len(hits) != 2 {
		t.Fatalf("应有 2 条命中, got %d", len(hits))
	}
	if hits[0].Snippet != "The Go programming language" {
		t.Errorf("应剥离 <strong> 标记, got %q", hits[0].Snippet)
	}
	if hits[0].EditTime != "2026-07-18" {
		t.Errorf("page_age 应截取日期段, got %q", hits[0].EditTime)
	}
	if hits[0].Author != "Go" {
		t.Errorf("author 应取 profile.name, got %q", hits[0].Author)
	}
	if hits[1].Author != "example.com" {
		t.Errorf("无 profile 时 author 应回退 hostname, got %q", hits[1].Author)
	}
}

// TestBraveSearchHTTPError 非 200 时应返回带状态与响应片段的描述性错误文本。
func TestBraveSearchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid token"}`))
	}))
	defer srv.Close()

	hits, errText := braveSearch(context.Background(), searchEngine{Type: "brave", APIKey: "bad", BaseURL: srv.URL}, "x", 5)
	if hits != nil || errText == "" {
		t.Fatalf("应返回错误文本, hits=%v errText=%q", hits, errText)
	}
	if !strings.Contains(errText, "401") {
		t.Errorf("错误文本应含状态码, got %q", errText)
	}
}

// TestTavilySearchParse 用本地假服务验证 Tavily 响应的字段映射（离线，不耗配额）。
func TestTavilySearchParse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("路径不对: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer tvly-test" {
			t.Errorf("鉴权头不对: %q", got)
		}
		var body struct {
			Query      string `json:"query"`
			MaxResults int    `json:"max_results"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Query != "golang" || body.MaxResults != 5 {
			t.Errorf("请求体不对: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[
			{"title":"Go 语言","url":"https://go.dev/doc","content":"The Go programming language","score":0.98}
		]}`))
	}))
	defer srv.Close()

	hits, errText := tavilySearch(context.Background(), searchEngine{Type: "tavily", APIKey: "tvly-test", BaseURL: srv.URL}, "golang", 5)
	if errText != "" {
		t.Fatalf("不应报错: %s", errText)
	}
	if len(hits) != 1 || hits[0].Title != "Go 语言" || hits[0].Url != "https://go.dev/doc" {
		t.Fatalf("命中映射不对: %+v", hits)
	}
	if hits[0].Author != "go.dev" {
		t.Errorf("author 应取 URL 域名, got %q", hits[0].Author)
	}
}
