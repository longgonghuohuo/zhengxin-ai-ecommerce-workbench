package agent_builder

import (
	"encoding/json"
	"strings"
	"testing"
)

// 模型输出超长 render_ui 参数被截断的各种姿势：修复后必须是合法 JSON 且保留大部分内容。
func TestRepairPartialJSON(t *testing.T) {
	full := `{"ui":{"type":"card","title":"方案","children":[{"type":"text","text":"一、属性"},{"type":"table","columns":["a","b"],"rows":[["1","2"],["3","4"]]}]}}`

	// 各截断点都应能修出合法 JSON（或至少大部分能）
	okCount, total := 0, 0
	for n := 20; n < len(full); n += 5 {
		total++
		if fixed, ok := RepairPartialJSON(full[:n]); ok {
			if !json.Valid([]byte(fixed)) {
				t.Fatalf("修复产物不是合法JSON @%d: %s", n, fixed)
			}
			okCount++
		}
	}
	if okCount < total*8/10 {
		t.Fatalf("修复率过低: %d/%d", okCount, total)
	}

	// 完整 JSON 原样通过
	if fixed, ok := RepairPartialJSON(full); !ok || fixed != full {
		t.Fatal("完整 JSON 应原样通过")
	}
	// 字符串截半
	if fixed, ok := RepairPartialJSON(`{"ui":{"type":"card","title":"方`); !ok || !strings.Contains(fixed, "card") {
		t.Fatalf("字符串截半应可修复: %v", fixed)
	}
	// 纯垃圾不可修
	if _, ok := RepairPartialJSON("这不是json"); ok {
		t.Fatal("非 JSON 不应误判可修复")
	}
}
