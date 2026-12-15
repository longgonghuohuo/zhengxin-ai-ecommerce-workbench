package agent_builder

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func init() {
	global.GVA_LOG = zap.NewNop()
}

// 断言消息里不再有 file_url 分片，且没有空 text 分片(Anthropic 拒绝空 text block)
func assertNoFileURL(t *testing.T, parts []schema.ChatMessagePart, label string) {
	t.Helper()
	for i, p := range parts {
		if p.Type == schema.ChatMessagePartTypeFileURL || p.FileURL != nil {
			t.Errorf("%s: part[%d] 仍是 file_url (Type=%s, FileURL=%v)", label, i, p.Type, p.FileURL)
		}
		if p.Type == schema.ChatMessagePartTypeText && p.Text == "" {
			t.Errorf("%s: part[%d] 是空 text 分片", label, i)
		}
	}
}

// 文件转换失败(URL 不可达)时，file_url 分片必须降级为非空 text 分片
func TestConvertFileUrlToText_UnreachableFile(t *testing.T) {
	parts := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "请分析这份文档"},
		{Type: schema.ChatMessagePartTypeFileURL, FileURL: &schema.ChatMessageFileURL{URL: "http://127.0.0.1:9/nope.docx"}},
	}
	out := ConvertFileUrlToText(context.Background(), parts, "test-session", nil)
	assertNoFileURL(t, out, "ConvertFileUrlToText")
	if out[0].Text != "请分析这份文档" {
		t.Errorf("text 分片被改动: %q", out[0].Text)
	}
	// 原始输入不能被修改(originalMessage 保存用)
	if parts[1].Type != schema.ChatMessagePartTypeFileURL || parts[1].FileURL == nil {
		t.Errorf("原始输入被修改了: %+v", parts[1])
	}
}

// ProcessUserContent 产出的 processedMessage 里不能有 file_url
func TestProcessUserContent_NoFileURLInProcessed(t *testing.T) {
	content := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeText, Text: "分析这些文案"},
		{Type: schema.ChatMessagePartTypeFileURL, FileURL: &schema.ChatMessageFileURL{URL: "http://127.0.0.1:9/nope.docx"}},
	}
	original, processed := ProcessUserContent(context.Background(), content, "test-session", nil)
	assertNoFileURL(t, processed.MultiContent, "processedMessage")
	// 原始消息要保留 file_url 供前端展示
	found := false
	for _, p := range original.MultiContent {
		if p.Type == schema.ChatMessagePartTypeFileURL {
			found = true
		}
	}
	if !found {
		t.Error("originalMessage 应保留 file_url 分片供展示")
	}
}

// 单个 file_url 分片(无文字)：降级后应折叠成纯文本 Content 或非空 MultiContent
func TestProcessUserContent_FileOnly(t *testing.T) {
	content := []schema.ChatMessagePart{
		{Type: schema.ChatMessagePartTypeFileURL, FileURL: &schema.ChatMessageFileURL{URL: "http://127.0.0.1:9/nope.docx"}},
	}
	_, processed := ProcessUserContent(context.Background(), content, "test-session", nil)
	assertNoFileURL(t, processed.MultiContent, "processedMessage(file-only)")
	if processed.Content == "" && len(processed.MultiContent) == 0 {
		t.Error("降级后消息为空")
	}
}

// 历史消息(含 file_url)经 ProcessHistoryMessages 后不能再有 file_url
func TestProcessHistoryMessages_NoFileURL(t *testing.T) {
	msgs := []*schema.Message{
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "这是文档"},
			{Type: schema.ChatMessagePartTypeFileURL, FileURL: &schema.ChatMessageFileURL{URL: "http://127.0.0.1:9/nope.docx"}},
		}},
		{Role: schema.Assistant, Content: "好的"},
	}
	ProcessHistoryMessages(context.Background(), msgs)
	assertNoFileURL(t, msgs[0].MultiContent, "history")
}
