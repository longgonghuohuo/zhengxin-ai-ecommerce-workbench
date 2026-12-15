package service

import (
	"strings"
	"testing"
)

func TestTruncateAtParagraph(t *testing.T) {
	// 不超限：原样返回
	if got := truncateAtParagraph("短文档", 100); got != "短文档" {
		t.Fatalf("不超限应原样返回, got %q", got)
	}
	// 超限：在上限内最后一个空行处截断，不拦腰截半句
	doc := strings.Repeat("甲", 50) + "\n\n" + strings.Repeat("乙", 50) + "\n\n" + strings.Repeat("丙", 50)
	got := truncateAtParagraph(doc, 120)
	if strings.Contains(got, "丙") {
		t.Fatalf("超限部分应被截掉, got %q", got)
	}
	if !strings.HasSuffix(got, strings.Repeat("乙", 50)) {
		t.Fatalf("应在段落边界截断保留完整段落, got %q", got)
	}
	// 单段超长找不到段落边界：退回硬截，长度不超过上限
	long := strings.Repeat("丁", 200)
	if got := truncateAtParagraph(long, 80); len([]rune(got)) > 80 {
		t.Fatalf("硬截兜底后长度应 ≤ 上限, got %d", len([]rune(got)))
	}
}

func TestStripMemoryPreamble(t *testing.T) {
	doc := "更新后的记忆如下：\n**工作背景**\n后端工程师"
	if got := stripMemoryPreamble(doc); got != "**工作背景**\n后端工程师" {
		t.Fatalf("应剥离引导语前缀, got %q", got)
	}
	clean := "**工作背景**\n后端工程师"
	if got := stripMemoryPreamble(clean); got != clean {
		t.Fatalf("无引导语应原样返回, got %q", got)
	}
}
