package agent_builder

import (
	"encoding/json"
	"strings"
)

// RepairPartialJSON 修复尾部截断/未闭合的 JSON（与前端 repairPartialJson 同款策略）：
// 原样合法直接返回；否则状态机补未闭合引号、去悬空逗号、冒号后补 null、按栈补闭合括号；
// 仍失败则回退到最近几个「安全分界」(非字符串状态的逗号/开括号)截尾重试。
// 用途：模型输出超长工具参数时常把 JSON 写断，修复后还能救回大部分内容而不是整轮报废。
func RepairPartialJSON(s string) (string, bool) {
	raw := strings.TrimSpace(s)
	if raw == "" {
		return "", false
	}
	if json.Valid([]byte(raw)) {
		return raw, true
	}
	if fixed, ok := tryFixJSONTail(raw); ok {
		return fixed, true
	}
	// 回退安全分界截尾重试（最多 8 个点）
	inStr, esc := false, false
	points := make([]int, 0, 32)
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if esc {
			esc = false
			continue
		}
		if inStr {
			if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case ',', '{', '[':
			points = append(points, i)
		}
	}
	for k := len(points) - 1; k >= 0 && k >= len(points)-8; k-- {
		cut := points[k]
		if raw[cut] != ',' {
			cut++
		}
		if fixed, ok := tryFixJSONTail(raw[:cut]); ok {
			return fixed, true
		}
	}
	return "", false
}

// tryFixJSONTail 对前缀做一次状态机修复。
func tryFixJSONTail(sub string) (string, bool) {
	inStr, esc := false, false
	stack := make([]byte, 0, 16)
	for i := 0; i < len(sub); i++ {
		c := sub[i]
		if esc {
			esc = false
			continue
		}
		if inStr {
			if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			stack = append(stack, '}')
		case '[':
			stack = append(stack, ']')
		case '}', ']':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	fixed := sub
	if inStr {
		fixed += `"`
	}
	t := strings.TrimRight(fixed, " \t\r\n")
	if strings.HasSuffix(t, ":") {
		fixed = t + "null"
	} else if strings.HasSuffix(t, ",") {
		fixed = t[:len(t)-1]
	}
	for i := len(stack) - 1; i >= 0; i-- {
		fixed += string(stack[i])
	}
	if json.Valid([]byte(fixed)) {
		return fixed, true
	}
	return "", false
}
