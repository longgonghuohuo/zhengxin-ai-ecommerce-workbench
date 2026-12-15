package aimedia

import (
	"strings"
	"testing"
)

func TestWithoutVisibleAIMark(t *testing.T) {
	original := "放大商品主体"
	got := WithoutVisibleAIMark(original)

	for _, want := range []string{original, "不得新增", "AI生成", "保留输入素材", "商品品牌 Logo"} {
		if !strings.Contains(got, want) {
			t.Fatalf("WithoutVisibleAIMark() = %q, want it to contain %q", got, want)
		}
	}
	if twice := WithoutVisibleAIMark(got); twice != got {
		t.Fatalf("WithoutVisibleAIMark() is not idempotent: first=%q second=%q", got, twice)
	}
}
