package channel

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ValidateOutboundURL 对 webhook 目标做 SSRF 防护：拒绝内网段 / 回环 / .local。
//
// 抄自 shop_cs 的出站校验模式：webhook 由用户配置，可能被填入内网地址打穿内部服务，
// 因此发送前解析 host 并拒绝私有/回环/链路本地地址。
func ValidateOutboundURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("非法 webhook 地址: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("webhook 必须为 http(s): %s", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("webhook 缺少 host")
	}

	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return fmt.Errorf("拒绝内网/本地 webhook 地址: %s", host)
	}

	// 解析所有 IP（含 DNS rebinding 兜底），任一命中私有/回环则拒绝。
	ips, err := net.LookupIP(host)
	if err != nil {
		// 解析不到也按字面量再判一次
		if ip := net.ParseIP(host); ip != nil {
			ips = []net.IP{ip}
		} else {
			return fmt.Errorf("无法解析 webhook host: %s", host)
		}
	}
	for _, ip := range ips {
		if isBlockedIP(ip) {
			return fmt.Errorf("拒绝指向内网/回环地址的 webhook: %s -> %s", host, ip.String())
		}
	}
	return nil
}

// isBlockedIP 判断 IP 是否属于回环 / 私有 / 链路本地 / 未指定等需拒绝的范围。
func isBlockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	if ip.IsPrivate() {
		return true
	}
	return false
}
