package sandbox

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// —— 单元：SSE / JSON 响应体解析 ——

func TestExtractJSONRPC(t *testing.T) {
	// 纯 JSON
	plain := []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)
	if string(extractJSONRPC(plain)) != string(plain) {
		t.Fatal("纯 JSON 应原样返回")
	}
	// SSE：取 data: 行
	sse := []byte("event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"content\":[]}}\n\n")
	got := strings.TrimSpace(string(extractJSONRPC(sse)))
	if !strings.HasPrefix(got, "{") || !strings.Contains(got, "\"result\"") {
		t.Fatalf("SSE 未正确提取 data 行: %q", got)
	}
}

// —— 整合：真实沙箱浏览器 navigate / view / screenshot ——

func browserClient(t *testing.T) *Client {
	t.Helper()
	url := os.Getenv("SANDBOX_TEST_URL")
	keyFile := os.Getenv("SANDBOX_TEST_KEY")
	if url == "" || keyFile == "" {
		t.Skip("需 SANDBOX_TEST_URL + SANDBOX_TEST_KEY")
	}
	pem, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		t.Fatal(err)
	}
	return &Client{baseURL: strings.TrimRight(url, "/"), priv: priv, http: &http.Client{Timeout: 60 * time.Second}}
}

func TestIntegrationBrowserNavigateViewScreenshot(t *testing.T) {
	c := browserClient(t)
	ctx := context.Background()

	nav, err := c.CallMCPTool(ctx, "browser_navigate", map[string]any{"url": "https://example.com"})
	if err != nil {
		t.Fatalf("navigate 失败: %v", err)
	}
	if nav.IsError {
		t.Fatalf("navigate 返回错误: %s", nav.Text)
	}

	md, err := c.CallMCPTool(ctx, "browser_get_markdown", nil)
	if err != nil {
		t.Fatalf("get_markdown 失败: %v", err)
	}
	if !strings.Contains(strings.ToLower(md.Text), "example") {
		t.Fatalf("markdown 未含 example: %q", truncate(md.Text, 200))
	}

	shot, err := c.CallMCPTool(ctx, "browser_screenshot", map[string]any{"name": "t"})
	if err != nil {
		t.Fatalf("screenshot 失败: %v", err)
	}
	if len(shot.ImagesB64) == 0 || len(shot.ImagesB64[0]) < 1000 {
		t.Fatalf("screenshot 未返回图片(images=%d)", len(shot.ImagesB64))
	}
}

func TestIntegrationBrowserInfoVNC(t *testing.T) {
	c := browserClient(t)
	info, err := c.GetBrowserInfo(context.Background())
	if err != nil {
		t.Fatalf("browser info 失败: %v", err)
	}
	if !strings.Contains(info.VNCURL, "vnc") {
		t.Fatalf("VNC url 不对: %q", info.VNCURL)
	}
}

// MintVNCURL 现签票据拼出的直播 URL 应能 200 加载(iframe 可用)。
func TestIntegrationMintVNCURL(t *testing.T) {
	c := browserClient(t)
	url, err := c.MintVNCURL(context.Background())
	if err != nil {
		t.Fatalf("mint vnc url 失败: %v", err)
	}
	if !strings.Contains(url, "ticket=") || !strings.Contains(url, "vnc/index.html") {
		t.Fatalf("vnc url 形态不对: %q", url)
	}
	resp, err := c.http.Get(url) // 带 ticket 的 URL 应放行
	if err != nil {
		t.Fatalf("加载 vnc url 失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("vnc url 加载状态 %d(应 200，票据未放行?)", resp.StatusCode)
	}
}
