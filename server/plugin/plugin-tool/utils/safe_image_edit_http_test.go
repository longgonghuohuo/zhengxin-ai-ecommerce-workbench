package utils

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 图生图出口必须关掉 HTTP/2。
//
// 回归背景：本客户端此前走 ForceAttemptHTTP2: true，并发出图被复用到同一条 h2 连接上
// 多路复用，OpenAI 兼容网关在大体积 multipart 上传时直接 RST_STREAM，整批任务同时失败：
//
//	stream error: stream ID 35; INTERNAL_ERROR; received from peer
func TestNewSafePublicImageEditClientForcesHTTP1(t *testing.T) {
	client := NewSafePublicImageEditClient(9 * time.Minute)

	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("图生图出口必须自带 *http.Transport: %T", client.Transport)
	}
	if transport.ForceAttemptHTTP2 {
		t.Fatal("图生图出口不得启用 HTTP/2")
	}
	if transport.TLSNextProto == nil {
		t.Fatal("TLSNextProto 为 nil 时 net/http 仍会自动协商 HTTP/2，必须显式置为空 map")
	}
	if len(transport.TLSNextProto) != 0 {
		t.Fatalf("TLSNextProto 必须为空，否则仍会升级到 HTTP/2: %#v", transport.TLSNextProto)
	}
	if client.Timeout != 9*time.Minute {
		t.Fatalf("整体超时应为调用方传入的 9m，实际 %v", client.Timeout)
	}
}

// 同步图生图在图片出完之前不发响应头，所以响应头预算必须是整体超时。
// 基础版把它钉在 min(timeout, 15s)，会切断任何慢于 15 秒的正常出图。
func TestNewSafePublicImageEditClientGivesHeadersTheWholeTimeout(t *testing.T) {
	transport := NewSafePublicImageEditClient(9 * time.Minute).Transport.(*http.Transport)
	if transport.ResponseHeaderTimeout != 9*time.Minute {
		t.Fatalf("响应头预算应为整体超时 9m，实际 %v；15 秒会切断正常出图", transport.ResponseHeaderTimeout)
	}
}

// 变体只改协议与响应头预算，SSRF 防护必须原样继承：解析到受限地址的连接要被 dial 守卫拒绝。
func TestNewSafePublicImageEditClientKeepsRestrictedAddressGuard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// httptest 监听在 127.0.0.1，正是守卫该拦的地址段。
	_, err := NewSafePublicImageEditClient(30 * time.Second).Get(server.URL)
	if err == nil {
		t.Fatal("图生图客户端必须拒绝连接受限地址")
	}
	if !strings.Contains(err.Error(), "不允许访问受限地址") {
		t.Fatalf("错误里应指明受限地址被拒，实际: %v", err)
	}
}

// 重定向复验同样必须继承：跳向私网的重定向要被拒绝。
func TestNewSafePublicImageEditClientRejectsPrivateRedirects(t *testing.T) {
	client := NewSafePublicImageEditClient(30 * time.Second)
	request, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	err = client.CheckRedirect(mustRequest(t, "http://127.0.0.1:8080/"), []*http.Request{request})
	if err == nil {
		t.Fatal("跳向私网的重定向必须被拒绝")
	}
	if !strings.Contains(err.Error(), "拒绝不安全的远程请求重定向") {
		t.Fatalf("错误文案应保持与基础版一致，实际: %v", err)
	}
}

// 配置断言之外再做一次真实协商：对一台确实支持 h2 的服务器，本配置必须谈成 HTTP/1.1。
func TestSafePublicImageEditClientNegotiatesHTTP11AgainstHTTP2Server(t *testing.T) {
	var gotProto string
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotProto = r.Proto
		w.WriteHeader(http.StatusOK)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	client := NewSafePublicImageEditClient(30 * time.Second)
	transport := client.Transport.(*http.Transport)
	// 仅测试用：放行 loopback 并信任自签证书。ForceAttemptHTTP2 与 TLSNextProto
	// 这两项正是被测配置，不动。生产路径仍带着受限地址守卫（见上一条用例）。
	transport.DialContext = (&net.Dialer{}).DialContext
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	defer transport.CloseIdleConnections()

	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("请求测试服务器失败: %v", err)
	}
	_ = response.Body.Close()
	if gotProto != "HTTP/1.1" {
		t.Fatalf("图生图出口协商成了 %s，必须是 HTTP/1.1", gotProto)
	}

	// 反证：同一台服务器对启用 h2 的客户端确实会谈成 HTTP/2。
	// 少了这一步，服务器万一根本没开 h2，上面的断言会假绿。
	h2Response, err := server.Client().Get(server.URL)
	if err != nil {
		t.Fatalf("以默认客户端请求测试服务器失败: %v", err)
	}
	_ = h2Response.Body.Close()
	if gotProto != "HTTP/2.0" {
		t.Fatalf("测试服务器没有真正提供 HTTP/2（协商结果 %s），本用例无法证明任何事", gotProto)
	}
}

// 基础版服务着 MCP、embedding、供应商连通性测试等 5 条非图生图链路，
// 本次收口不得波及它们：h2 仍开，响应头预算仍是 15 秒。
func TestNewSafePublicHTTPClientKeepsHTTP2AndShortHeaderBudget(t *testing.T) {
	transport := NewSafePublicHTTPClient(9 * time.Minute).Transport.(*http.Transport)
	if !transport.ForceAttemptHTTP2 {
		t.Fatal("基础版必须保持启用 HTTP/2：MCP 等长连接小请求链路依赖多路复用")
	}
	if transport.TLSNextProto != nil {
		t.Fatalf("基础版不该关闭 h2 协商: %#v", transport.TLSNextProto)
	}
	if transport.ResponseHeaderTimeout != 15*time.Second {
		t.Fatalf("基础版响应头预算应保持 min(timeout, 15s)，实际 %v", transport.ResponseHeaderTimeout)
	}
}

// 两个构造器都必须每次返回全新的 Transport：调用方（如 main_image_fission 的测试）
// 会改写返回的 Transport 字段，共享实例会让这种改写变成全局副作用。
func TestSafePublicClientsReturnFreshTransports(t *testing.T) {
	for name, build := range map[string]func(time.Duration) *http.Client{
		"NewSafePublicHTTPClient":      NewSafePublicHTTPClient,
		"NewSafePublicImageEditClient": NewSafePublicImageEditClient,
	} {
		first := build(time.Minute).Transport.(*http.Transport)
		second := build(time.Minute).Transport.(*http.Transport)
		if first == second {
			t.Fatalf("%s 返回了共享 Transport：调用方对它的字段改写会波及所有其它调用方", name)
		}
	}
}
