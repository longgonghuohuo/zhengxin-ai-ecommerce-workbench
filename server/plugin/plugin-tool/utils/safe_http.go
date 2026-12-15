package utils

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const maxPublicHTTPRedirects = 5

var restrictedPublicNetworks = mustParsePublicNetworks(
	"100.64.0.0/10",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"240.0.0.0/4",
	"2001:db8::/32",
)

func mustParsePublicNetworks(cidrs ...string) []*net.IPNet {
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

// ParsePublicHTTPURL rejects URLs that can address local, private, link-local,
// documentation, benchmark, multicast, or otherwise non-public networks.
// Hostnames are checked again after DNS resolution by NewSafePublicHTTPClient.
func ParsePublicHTTPURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("解析远程 URL 失败: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("远程 URL 仅支持 http/https")
	}
	if parsed.Hostname() == "" {
		return nil, errors.New("远程 URL 缺少主机名")
	}
	if parsed.User != nil {
		return nil, errors.New("远程 URL 不允许包含用户凭证")
	}

	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return nil, errors.New("远程 URL 不允许访问本机")
	}
	if ip := net.ParseIP(host); ip != nil {
		if err := validatePublicIP(ip); err != nil {
			return nil, err
		}
	}
	return parsed, nil
}

func validatePublicIP(ip net.IP) error {
	if ip == nil {
		return errors.New("远程 URL 主机不是有效 IP")
	}
	if ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() ||
		ip.IsMulticast() ||
		!ip.IsGlobalUnicast() {
		return fmt.Errorf("远程 URL 不允许访问受限地址 %s", ip.String())
	}
	for _, network := range restrictedPublicNetworks {
		if network.Contains(ip) {
			return fmt.Errorf("远程 URL 不允许访问受限地址 %s", ip.String())
		}
	}
	return nil
}

func validatePublicDialAddress(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	host = strings.Trim(host, "[]")
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("解析后的远程服务地址不是有效 IP: %s", address)
	}
	return validatePublicIP(ip)
}

// safePublicClientOptions carries the few knobs that differ between the base
// safe client and its image-edit variant. Everything else -- the restricted-address
// dial guard, the redirect revalidation, the disabled environment proxy -- is
// shared, so the SSRF rules exist in exactly one place.
type safePublicClientOptions struct {
	// forceHTTP1 disables HTTP/2 negotiation for this client.
	forceHTTP1 bool
	// fullTimeoutResponseHeaders drops the default 15-second header budget and
	// lets the caller's whole timeout cover the wait for response headers.
	fullTimeoutResponseHeaders bool
}

// NewSafePublicHTTPClient returns an HTTP client that disables environment
// proxies and revalidates DNS results and every redirect before credentials or
// custom headers can leave the process.
//
// Every call returns a freshly built *http.Transport. Callers rely on that:
// they tune a single field on the returned transport without disturbing anyone
// else. Do not turn this into a shared package-level transport.
func NewSafePublicHTTPClient(timeout time.Duration) *http.Client {
	return newSafePublicHTTPClient(timeout, safePublicClientOptions{})
}

func newSafePublicHTTPClient(timeout time.Duration, options safePublicClientOptions) *http.Client {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	responseHeaderTimeout := min(timeout, 15*time.Second)
	if options.fullTimeoutResponseHeaders {
		responseHeaderTimeout = timeout
	}
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_ string, address string, _ syscall.RawConn) error {
			return validatePublicDialAddress(address)
		},
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     !options.forceHTTP1,
		MaxIdleConns:          20,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: responseHeaderTimeout,
		ExpectContinueTimeout: time.Second,
	}
	if options.forceHTTP1 {
		// ForceAttemptHTTP2: false alone is not enough -- net/http still negotiates
		// h2 while TLSNextProto is nil. An empty non-nil map is the documented way
		// to keep the connection on HTTP/1.1.
		transport.TLSNextProto = make(map[string]func(string, *tls.Conn) http.RoundTripper)
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= maxPublicHTTPRedirects {
				return fmt.Errorf("远程请求重定向超过 %d 次", maxPublicHTTPRedirects)
			}
			if _, err := ParsePublicHTTPURL(request.URL.String()); err != nil {
				return fmt.Errorf("拒绝不安全的远程请求重定向: %w", err)
			}
			return nil
		},
	}
}
