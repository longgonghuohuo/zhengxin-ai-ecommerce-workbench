package utils

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const maxRemoteFileRedirects = 5

var restrictedRemoteNetworks = mustParseRestrictedNetworks(
	"100.64.0.0/10",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"240.0.0.0/4",
	"2001:db8::/32",
)

func mustParseRestrictedNetworks(cidrs ...string) []*net.IPNet {
	networks := make([]*net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(fmt.Sprintf("invalid restricted network %q: %v", cidr, err))
		}
		networks = append(networks, network)
	}
	return networks
}

// ParseRemoteFileURL validates the URL syntax and rejects direct references to
// local or private infrastructure. Resolved addresses are checked again at dial time.
func ParseRemoteFileURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("解析文件 URL 失败: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("文件 URL 仅支持 http/https")
	}
	if parsed.Hostname() == "" {
		return nil, errors.New("文件 URL 缺少主机名")
	}
	if parsed.User != nil {
		return nil, errors.New("文件 URL 不允许包含用户凭证")
	}

	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return nil, errors.New("文件 URL 不允许访问本机")
	}
	if ip := net.ParseIP(host); ip != nil {
		if err := validateRemoteIP(ip); err != nil {
			return nil, err
		}
	}
	return parsed, nil
}

// RemoteFileExtension reads only the URL path, so signed query parameters do
// not change the detected file type.
func RemoteFileExtension(rawURL string) (string, error) {
	parsed, err := ParseRemoteFileURL(rawURL)
	if err != nil {
		return "", err
	}
	return strings.ToLower(filepath.Ext(parsed.Path)), nil
}

func validateRemoteIP(ip net.IP) error {
	if ip == nil {
		return errors.New("文件 URL 主机不是有效 IP")
	}
	if ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast() ||
		!ip.IsGlobalUnicast() {
		return fmt.Errorf("文件 URL 不允许访问受限地址 %s", ip.String())
	}
	for _, network := range restrictedRemoteNetworks {
		if network.Contains(ip) {
			return fmt.Errorf("文件 URL 不允许访问受限地址 %s", ip.String())
		}
	}
	return nil
}

func validateDialAddress(_ string, address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("解析后的文件服务地址不是有效 IP: %s", address)
	}
	return validateRemoteIP(ip)
}

func checkSafeRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRemoteFileRedirects {
		return fmt.Errorf("文件下载重定向超过 %d 次", maxRemoteFileRedirects)
	}
	if _, err := ParseRemoteFileURL(req.URL.String()); err != nil {
		return fmt.Errorf("拒绝不安全的文件下载重定向: %w", err)
	}
	return nil
}

func newSafeRemoteFileClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			return validateDialAddress(network, address)
		},
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          20,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       30 * time.Second,
		CheckRedirect: checkSafeRedirect,
	}
}

// OpenRemoteFile performs a context-aware request with SSRF and timeout guards.
// The caller owns the response body and is responsible for status/size checks.
func OpenRemoteFile(ctx context.Context, rawURL string) (*http.Response, error) {
	parsed, err := ParseRemoteFileURL(rawURL)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建文件下载请求失败: %w", err)
	}
	request.Header.Set("User-Agent", "Nuwa-Knowledge/1.0")

	response, err := newSafeRemoteFileClient().Do(request)
	if err != nil {
		return nil, fmt.Errorf("下载文件失败: %w", err)
	}
	return response, nil
}
