package tools

import (
	"context"
	"strings"
	"testing"
)

func TestBrowserToggleCtx(t *testing.T) {
	ctx := context.Background()
	if BrowserEnabledFromCtx(ctx) {
		t.Fatal("默认应为 false")
	}
	if !BrowserEnabledFromCtx(WithBrowser(ctx, true)) {
		t.Fatal("WithBrowser(true) 应为 true")
	}
}

func TestCreateBrowserTools_NilWhenUnconfigured(t *testing.T) {
	if got := CreateBrowserTools("test-sess"); got != nil {
		t.Fatalf("未配置沙箱应返回 nil，实际 %d", len(got))
	}
}

func TestBrowserToolsBadParams(t *testing.T) {
	if out, _ := (&browserNavigateTool{}).InvokableRun(context.Background(), `{"url":""}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("navigate 空 url 应失败: %q", out)
	}
	if out, _ := (&browserClickTool{}).InvokableRun(context.Background(), `{}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("click 缺 index 应失败: %q", out)
	}
	if out, _ := (&browserTypeTool{}).InvokableRun(context.Background(), `{"text":"x"}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("type 缺 index 应失败: %q", out)
	}
	if out, _ := (&browserScrollTool{}).InvokableRun(context.Background(), `{}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("scroll 缺 amount 应失败: %q", out)
	}
}

func TestBrowserToolInfos(t *testing.T) {
	nav, _ := (&browserNavigateTool{}).Info(context.Background())
	if nav.Name != BrowserNavigateToolName {
		t.Fatalf("navigate 名称: %s", nav.Name)
	}
	view, _ := (&browserViewTool{}).Info(context.Background())
	if view.Name != BrowserViewToolName {
		t.Fatalf("view 名称: %s", view.Name)
	}
}
