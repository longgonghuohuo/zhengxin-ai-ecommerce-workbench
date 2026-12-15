package service

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

// dnsResolveTimeout 校验源文件地址时的 DNS 解析超时。
const dnsResolveTimeout = 5 * time.Second

// validateSourceFileURL SSRF 防护：sourceFileUrl 会被后端 File2Markdown / 火山 ASR 主动拉取，
// 必须在创建时收口——仅放行 http/https，拒绝 IP 直写，拒绝解析到 loopback（127.0.0.0/8、::1）、
// 私网（10/8、172.16/12、192.168/16、fc00::/7）、链路本地（169.254/16、fe80::/10）的 host。
func validateSourceFileURL(ctx context.Context, rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("源文件地址不是合法 URL: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("源文件地址仅支持 http/https 链接")
	}
	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("源文件地址缺少主机名")
	}
	if ip := net.ParseIP(host); ip != nil {
		return fmt.Errorf("源文件地址不允许使用 IP 直连，请使用域名")
	}

	resolveCtx, cancel := context.WithTimeout(ctx, dnsResolveTimeout)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(resolveCtx, host)
	if err != nil {
		return fmt.Errorf("源文件地址域名解析失败: %w", err)
	}
	if len(addrs) == 0 {
		return fmt.Errorf("源文件地址域名未解析到任何地址")
	}
	for _, addr := range addrs {
		if isForbiddenIP(addr.IP) {
			return fmt.Errorf("源文件地址解析到内网/本机地址(%s)，已拒绝", addr.IP.String())
		}
	}
	return nil
}

// isForbiddenIP 拦截 loopback、私网、链路本地与未指定地址（含 IPv4 与 IPv6 对应网段）。
func isForbiddenIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}
