package agent_builder

import "testing"

// TestSplitTextRichMarker 视觉转述桥的 OCR 门禁：解析并剥离首行 TEXT_RICH 标记。
// 这个标记决定「要不要再跑一次 OCR 逐字转写」——判错成 yes 会让 OCR 在无字图上编造内容，
// 所以格式不符时必须回落到 false（宁可少跑，不可乱注入）。
func TestSplitTextRichMarker(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		wantDesc string
		wantRich bool
	}{
		// 真实样本：gemini-3.5-flash 对出库单图的实际输出格式
		{"yes 标准格式", "TEXT_RICH: yes\n\n这是一张出库单。", "这是一张出库单。", true},
		// 真实样本：同模型对纯图形图的实际输出（标记后只有一个换行）
		{"no 标准格式", "TEXT_RICH: no\n这张图片展示了三个几何图形。", "这张图片展示了三个几何图形。", false},
		{"大小写混写", "text_rich: YES\n有文字。", "有文字。", true},
		{"中文冒号", "TEXT_RICH：yes\n有文字。", "有文字。", true},
		{"被加粗包裹", "**TEXT_RICH: yes**\n有文字。", "有文字。", true},
		{"反引号包裹", "`TEXT_RICH: no`\n没文字。", "没文字。", false},
		// 模型没按格式输出：描述原样保留，门禁保守取 false
		{"缺标记回落 false", "这是一张出库单，含大量文字。", "这是一张出库单，含大量文字。", false},
		// 标记出现在正文中间不算门禁（只认首行），避免图片内容里的字面量误触发
		{"非首行不认", "描述开头\nTEXT_RICH: yes\n后续", "描述开头\nTEXT_RICH: yes\n后续", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			desc, rich := splitTextRichMarker(c.in)
			if desc != c.wantDesc {
				t.Errorf("描述 = %q, want %q", desc, c.wantDesc)
			}
			if rich != c.wantRich {
				t.Errorf("textRich = %v, want %v", rich, c.wantRich)
			}
		})
	}
}
