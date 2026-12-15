package utils

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"
)

func TestMarkdownDocumentSplitterRecursivelySplitsOversizedSections(t *testing.T) {
	splitter := &MarkdownDocumentSplitter{}
	config := request.SplitterConfig{
		ChunkSize:   120,
		OverlapSize: 20,
	}
	documents := []*schema.Document{{
		ID:       "course-1",
		Content:  "# 第一章\n" + strings.Repeat("超长正文", 100),
		MetaData: map[string]any{"source": "upload.md"},
	}}

	chunks, err := splitter.Split(context.Background(), documents, config)
	if err != nil {
		t.Fatalf("split markdown: %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("chunks = %d, want multiple chunks", len(chunks))
	}
	for i, chunk := range chunks {
		if size := utf8.RuneCountInString(chunk.Content); size > config.ChunkSize {
			t.Fatalf("chunk %d has %d runes, want <= %d", i, size, config.ChunkSize)
		}
		if chunk.MetaData["source"] != "upload.md" {
			t.Fatalf("chunk %d lost source metadata: %#v", i, chunk.MetaData)
		}
		if chunk.MetaData["h1"] != "第一章" {
			t.Fatalf("chunk %d lost markdown header metadata: %#v", i, chunk.MetaData)
		}
	}
}

func TestMarkdownDocumentSplitterKeepsShortHeaderSections(t *testing.T) {
	splitter := &MarkdownDocumentSplitter{}
	config := request.SplitterConfig{ChunkSize: 120, OverlapSize: 20}
	documents := []*schema.Document{{
		Content: "# 第一章\n短内容\n## 方法\n另一个短内容",
	}}

	chunks, err := splitter.Split(context.Background(), documents, config)
	if err != nil {
		t.Fatalf("split markdown: %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("chunks = %d, want 2 header sections", len(chunks))
	}
	if chunks[0].MetaData["h1"] != "第一章" {
		t.Fatalf("first section metadata = %#v", chunks[0].MetaData)
	}
	if chunks[1].MetaData["h1"] != "第一章" || chunks[1].MetaData["h2"] != "方法" {
		t.Fatalf("second section metadata = %#v", chunks[1].MetaData)
	}
}
