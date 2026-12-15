package external_api

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	MaxRemoteImageBytes     int64 = 30 << 20
	MaxRemoteGeneratedBytes int64 = 128 << 20
	MaxProviderJSONBytes    int64 = 128 << 20
)

var generatedAssetTransfer = make(chan struct{}, 1)

var providerSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)("(?:api[_-]?key|token|authorization)"\s*:\s*")[^"]+(")`),
	regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]+`),
}

// 为了排查容器/shell 环境代理差异，这里提供两条路径的 Transport：
//   - directTransport：强制 Proxy:nil，不读任何 *_PROXY 环境变量
//   - proxiedTransport：读 HTTPS_PROXY/HTTP_PROXY/ALL_PROXY（http.ProxyFromEnvironment）
// 两者都强制 HTTP/1.1、拉长 TLS/连接超时。

func baseTransport() *http.Transport {
	return &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   60 * time.Second,
		ResponseHeaderTimeout: 180 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     false,
		TLSNextProto:          make(map[string]func(string, *tls.Conn) http.RoundTripper),
	}
}

var directTransport = func() *http.Transport {
	t := baseTransport()
	t.Proxy = nil
	return t
}()

var proxiedTransport = func() *http.Transport {
	t := baseTransport()
	t.Proxy = http.ProxyFromEnvironment
	return t
}()

var cgnatNetwork = func() *net.IPNet {
	_, network, _ := net.ParseCIDR("100.64.0.0/10")
	return network
}()

func isUnsafeRemoteIP(ip net.IP) bool {
	return ip == nil ||
		ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast() ||
		cgnatNetwork.Contains(ip)
}

func resolveSafeRemoteIPs(ctx context.Context, host string) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		if isUnsafeRemoteIP(ip) {
			return nil, fmt.Errorf("禁止访问内网地址")
		}
		return []net.IP{ip}, nil
	}

	resolveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	addresses, err := net.DefaultResolver.LookupIPAddr(resolveCtx, host)
	if err != nil || len(addresses) == 0 {
		return nil, fmt.Errorf("无法解析主机")
	}

	ips := make([]net.IP, 0, len(addresses))
	for _, address := range addresses {
		if isUnsafeRemoteIP(address.IP) {
			return nil, fmt.Errorf("禁止访问内网地址")
		}
		ips = append(ips, address.IP)
	}
	return ips, nil
}

// ValidateRemoteAssetURL 校验服务端将主动抓取的远程资源地址。
func ValidateRemoteAssetURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL 解析失败")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("仅支持 http/https")
	}
	if parsed.User != nil {
		return fmt.Errorf("URL 不允许携带用户凭证")
	}
	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("缺少主机名")
	}
	_, err = resolveSafeRemoteIPs(context.Background(), host)
	return err
}

func safeRemoteDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("解析远程地址失败: %w", err)
	}

	ips, err := resolveSafeRemoteIPs(ctx, host)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: 60 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, ip := range ips {
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	return nil, fmt.Errorf("连接远程主机失败: %w", lastErr)
}

// NewSafeRemoteHTTPClient 创建不读取代理环境、逐次校验实际连接 IP，并复验重定向目标的客户端。
func NewSafeRemoteHTTPClient(timeout time.Duration) *http.Client {
	transport := baseTransport()
	transport.Proxy = nil
	transport.DialContext = safeRemoteDialContext

	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, _ []*http.Request) error {
			return ValidateRemoteAssetURL(req.URL.String())
		},
	}
}

// ReadAllLimited 读取至多 maxBytes；超限时返回错误而不是返回被截断的数据。
func ReadAllLimited(reader io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("读取大小限制必须大于 0")
	}
	data, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("远程资源超过大小限制(%d bytes)", maxBytes)
	}
	return data, nil
}

// DecodeBase64Limited 在分配解码缓冲区前先检查编码长度，避免超大 base64 导致内存峰值。
func DecodeBase64Limited(value string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("解码大小限制必须大于 0")
	}
	maxEncoded := base64.StdEncoding.EncodedLen(int(maxBytes))
	if len(value) > maxEncoded {
		return nil, fmt.Errorf("base64 内容超过大小限制(%d bytes)", maxBytes)
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	if int64(len(decoded)) > maxBytes {
		return nil, fmt.Errorf("base64 内容超过大小限制(%d bytes)", maxBytes)
	}
	return decoded, nil
}

// ProviderResponseSnippet 返回适合日志和用户错误消息的短响应，并遮蔽常见凭证字段。
func ProviderResponseSnippet(data []byte) string {
	const maxSnippetBytes = 2048
	snippet := strings.TrimSpace(string(data))
	if len(snippet) > maxSnippetBytes {
		snippet = snippet[:maxSnippetBytes] + "..."
	}
	for _, pattern := range providerSecretPatterns {
		snippet = pattern.ReplaceAllString(snippet, "${1}[REDACTED]${2}")
	}
	return snippet
}

// OpenAICompatV1Base 归一 OpenAI 兼容网关的 base 地址：去掉尾部 "/" 与 "/v1" 后统一补回 "/v1"。
// 管理后台里 base_url 常被配成裸域名(如 https://cn.apiforyou.com)，new-api 系网关此时会把
// /images/generations 之类的请求落到前端页面兜底路由，返回 200 + HTML；统一补 /v1 兼容两种配法。
// 空地址原样返回空串，由调用方给出配置错误提示。
func OpenAICompatV1Base(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return ""
	}
	return strings.TrimSuffix(base, "/v1") + "/v1"
}

// LooksLikeHTMLResponse 粗判响应体是否为 HTML 页面(网关路径不对时 SPA 兜底的典型返回，状态码还是 200)。
func LooksLikeHTMLResponse(body []byte) bool {
	head := body
	if len(head) > 512 {
		head = head[:512]
	}
	trimmed := strings.ToLower(strings.TrimSpace(string(head)))
	return strings.HasPrefix(trimmed, "<!doctype") || strings.HasPrefix(trimmed, "<html")
}

func stopProviderRedirect(*http.Request, []*http.Request) error {
	// 307/308 preserve the method and body. Following them would replay a paid
	// POST, while cross-host redirects can also move credentials outside the
	// configured provider boundary. Return the original response to the driver.
	return http.ErrUseLastResponse
}

// newDirectHTTPClient 直连（忽略环境代理）。它也用于只读轮询与经过
// SSRF 校验的资源下载，因此保留标准重定向行为。
func newDirectHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: directTransport, Timeout: timeout}
}

// newProxiedHTTPClient 允许环境代理（HTTPS_PROXY/HTTP_PROXY/ALL_PROXY）。
func newProxiedHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: proxiedTransport, Timeout: timeout}
}

func newDirectPaidProviderHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: directTransport, Timeout: timeout, CheckRedirect: stopProviderRedirect}
}

func newProxiedPaidProviderHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: proxiedTransport, Timeout: timeout, CheckRedirect: stopProviderRedirect}
}

// HasProxyEnv 当前进程是否可见代理环境变量
func HasProxyEnv() (proxyURL string, present bool) {
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if v := os.Getenv(k); v != "" {
			return v, true
		}
	}
	return "", false
}
