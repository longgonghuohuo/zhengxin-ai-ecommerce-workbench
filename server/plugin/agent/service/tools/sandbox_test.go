package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	"go.uber.org/zap"
)

func init() {
	// formatJupyter 处理 image 输出失败时会打日志，测试环境给个 nop logger 防 nil panic
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
}

func TestFormatJupyter_StreamText(t *testing.T) {
	res := &sandbox.JupyterResult{}
	res.Data.Outputs = []sandbox.JupyterOutput{
		{OutputType: "stream", Name: "stdout", Text: "hello\n"},
		{OutputType: "stream", Name: "stdout", Text: "world\n"},
	}
	got := formatJupyter(context.Background(), res)
	if got != "hello\nworld" {
		t.Fatalf("期望拼接 stdout，实际: %q", got)
	}
}

func TestFormatJupyter_Error(t *testing.T) {
	res := &sandbox.JupyterResult{}
	res.Data.Outputs = []sandbox.JupyterOutput{
		{OutputType: "error", Ename: "ZeroDivisionError", Evalue: "division by zero",
			Traceback: []string{"\x1b[0;31mTraceback\x1b[0m", "line 1"}},
	}
	got := formatJupyter(context.Background(), res)
	if !strings.Contains(got, "[错误] ZeroDivisionError: division by zero") {
		t.Fatalf("缺错误摘要: %q", got)
	}
	if strings.Contains(got, "\x1b[") {
		t.Fatalf("ANSI 颜色码未剥离: %q", got)
	}
	if !strings.Contains(got, "Traceback") {
		t.Fatalf("缺 traceback 正文: %q", got)
	}
}

func TestFormatJupyter_Empty(t *testing.T) {
	res := &sandbox.JupyterResult{}
	if got := formatJupyter(context.Background(), res); got != "(执行完成，无文本输出)" {
		t.Fatalf("空输出兜底不对: %q", got)
	}
}

func TestFormatJupyter_Truncate(t *testing.T) {
	res := &sandbox.JupyterResult{}
	res.Data.Outputs = []sandbox.JupyterOutput{{OutputType: "stream", Text: strings.Repeat("x", 9000)}}
	got := formatJupyter(context.Background(), res)
	if !strings.HasSuffix(got, "(输出过长已截断)") {
		t.Fatalf("超长未截断: len=%d tail=%q", len([]rune(got)), got[len(got)-30:])
	}
}

// 图表输出但七牛未配置：uploadChart 优雅降级返回空串，不 panic、图列表为空、文本仍在。
func TestFormatJupyter_ImageGracefulDegrade(t *testing.T) {
	res := &sandbox.JupyterResult{}
	res.Data.Outputs = []sandbox.JupyterOutput{
		{OutputType: "stream", Text: "before\n"},
		{OutputType: "display_data", Data: map[string]any{"image/png": "bm90LWEtcmVhbC1wbmc="}},
	}
	got := formatJupyter(context.Background(), res)
	if !strings.Contains(got, "before") {
		t.Fatalf("文本丢了: %q", got)
	}
	if strings.Contains(got, "![chart]") {
		t.Fatalf("七牛未配置降级时不应有图片 markdown: %q", got)
	}
}

func TestCodeInterpreter_BadParams(t *testing.T) {
	tl := &codeInterpreterTool{}
	out, err := tl.InvokableRun(context.Background(), `{"code":""}`)
	if err != nil {
		t.Fatalf("不应返回 error(应以文本自纠): %v", err)
	}
	if !strings.Contains(out, "调用失败") {
		t.Fatalf("空 code 应提示调用失败: %q", out)
	}
	out2, _ := tl.InvokableRun(context.Background(), `not-json`)
	if !strings.Contains(out2, "调用失败") {
		t.Fatalf("非法 JSON 应提示调用失败: %q", out2)
	}
}

func TestShellTool_BadParams(t *testing.T) {
	tl := &shellTool{}
	out, err := tl.InvokableRun(context.Background(), `{"command":""}`)
	if err != nil || !strings.Contains(out, "调用失败") {
		t.Fatalf("空 command 应提示调用失败: out=%q err=%v", out, err)
	}
}

func TestFileTools_BadParams(t *testing.T) {
	if out, _ := (&fileWriteTool{}).InvokableRun(context.Background(), `{"path":""}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("file_write 空 path 应失败: %q", out)
	}
	if out, _ := (&fileReadTool{}).InvokableRun(context.Background(), `{}`); !strings.Contains(out, "调用失败") {
		t.Fatalf("file_read 空 path 应失败: %q", out)
	}
}

// 未配置沙箱时 CreateSandboxTools 返回 nil(调用方据此不挂载)。
func TestCreateSandboxTools_NilWhenUnconfigured(t *testing.T) {
	if got := CreateSandboxTools("sess-x"); got != nil {
		t.Fatalf("未配置沙箱应返回 nil，实际 %d 个工具", len(got))
	}
}

// 工具的 Info() schema 正确(名称/必填参数)。
func TestSandboxToolInfos(t *testing.T) {
	ci, _ := (&codeInterpreterTool{}).Info(context.Background())
	if ci.Name != CodeInterpreterToolName {
		t.Fatalf("code_interpreter 名称不对: %s", ci.Name)
	}
	sh, _ := (&shellTool{}).Info(context.Background())
	if sh.Name != ShellToolName {
		t.Fatalf("shell 名称不对: %s", sh.Name)
	}
	rd, _ := (&readDocumentTool{}).Info(context.Background())
	if rd.Name != ReadDocumentToolName {
		t.Fatalf("read_document 名称不对: %s", rd.Name)
	}
	sd, _ := (&saveForDownloadTool{}).Info(context.Background())
	if sd.Name != SaveForDownloadToolName {
		t.Fatalf("save_file_for_download 名称不对: %s", sd.Name)
	}
}

func TestReadDocument_BadParams(t *testing.T) {
	out, err := (&readDocumentTool{}).InvokableRun(context.Background(), `{"url":""}`)
	if err != nil || !strings.Contains(out, "调用失败") {
		t.Fatalf("空 url 应提示调用失败: out=%q err=%v", out, err)
	}
}

func TestSaveForDownload_BadParams(t *testing.T) {
	out, err := (&saveForDownloadTool{}).InvokableRun(context.Background(), `{"path":""}`)
	if err != nil || !strings.Contains(out, "调用失败") {
		t.Fatalf("空 path 应提示调用失败: out=%q err=%v", out, err)
	}
}
