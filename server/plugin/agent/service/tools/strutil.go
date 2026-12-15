package tools

import "strings"

// truncateRunes 按 rune 截断(标题兜底用)。
// 原先住在 digital_human_generator.go 里，纯净版删掉该工具后把它移到这里——browser.go 还在用。
func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n])
}
