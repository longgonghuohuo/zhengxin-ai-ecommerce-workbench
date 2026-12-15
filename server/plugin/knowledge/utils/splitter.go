package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown"
	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/recursive"
	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/semantic"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model/request"

	"github.com/cloudwego/eino/schema"
)

// DocumentSplitter 文档切割器接口
type DocumentSplitter interface {
	Split(ctx context.Context, documents []*schema.Document, config request.SplitterConfig) ([]*schema.Document, error)
	GetType() string
	ValidateConfig(config request.SplitterConfig) error
}

// SplitterFactory 切割器工厂
type SplitterFactory struct{}

func recursiveSeparators(custom []string) []string {
	separators := append([]string(nil), custom...)
	if len(separators) == 0 {
		separators = []string{"\n\n", "\n", "。", "！", "？", "，", " "}
	}
	for _, separator := range separators {
		if separator == "" {
			return separators
		}
	}
	return append(separators, "")
}

func (f *SplitterFactory) CreateSplitter(splitterType string) (DocumentSplitter, error) {
	switch splitterType {
	case model.SplitterTypeRecursive:
		return &RecursiveDocumentSplitter{}, nil
	case model.SplitterTypeMarkdown:
		return &MarkdownDocumentSplitter{}, nil
	case model.SplitterTypeSemantic:
		return &SemanticDocumentSplitter{}, nil
	default:
		return nil, fmt.Errorf("不支持的切割器类型: %s", splitterType)
	}
}

func SemanticSplitter(ctx context.Context, documents []*schema.Document) ([]*schema.Document, error) {
	// Client是Embedder类型的变量，不是函数
	embedder, err := GetEmbedder(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取embedder失败: embedder为空")
	}

	splitter, err := semantic.NewSplitter(ctx, &semantic.Config{
		Embedding: embedder,
		// 增大缓冲区大小，可包含更多上下文
		BufferSize: 10,
		// 自定义分隔符优先级
		Separators: []string{"\n\n", "\n", "。", "！", "？", "，"},
	})
	if err != nil {
		return nil, fmt.Errorf("创建语义分割器失败: %v", err)
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("语义分割文档失败: %v", err)
	}
	return result, nil
}

func SplitMarkdown(ctx context.Context, documents []*schema.Document) ([]*schema.Document, error) {
	splitter, err := markdown.NewHeaderSplitter(ctx, &markdown.HeaderConfig{
		Headers: map[string]string{
			"#":   "h1",
			"##":  "h2",
			"###": "h3",
		},
		TrimHeaders: true,
	})
	if err != nil {
		return nil, err
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func RecursiveSplitter(ctx context.Context, documents []*schema.Document) ([]*schema.Document, error) {

	// 初始化分割器，使用业界标准的1000字符chunk大小
	// 1000字符 ≈ 500-750 tokens，远小于8192限制，确保稳定处理
	splitter, err := recursive.NewSplitter(ctx, &recursive.Config{
		ChunkSize:   1000, // 业界最佳实践：平衡上下文和检索精度
		OverlapSize: 200,  // 20%重叠，保持语义连贯性
		Separators:  recursiveSeparators(nil),
		LenFunc:     utf8.RuneCountInString,
		KeepType:    recursive.KeepTypeEnd,
	})
	if err != nil {
		return nil, fmt.Errorf("创建递归分割器失败: %v", err)
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("递归分割文档失败: %v", err)
	}

	return result, nil
}

// RecursiveDocumentSplitter 递归文档切割器
type RecursiveDocumentSplitter struct{}

func (r *RecursiveDocumentSplitter) GetType() string {
	return model.SplitterTypeRecursive
}

func (r *RecursiveDocumentSplitter) ValidateConfig(config request.SplitterConfig) error {
	if config.ChunkSize <= 0 {
		return fmt.Errorf("块大小必须大于0")
	}
	if config.OverlapSize < 0 {
		return fmt.Errorf("重叠大小不能小于0")
	}
	if config.OverlapSize >= config.ChunkSize {
		return fmt.Errorf("重叠大小不能大于等于块大小")
	}
	return nil
}

func (r *RecursiveDocumentSplitter) Split(ctx context.Context, documents []*schema.Document, config request.SplitterConfig) ([]*schema.Document, error) {
	splitter, err := recursive.NewSplitter(ctx, &recursive.Config{
		ChunkSize:   config.ChunkSize,
		OverlapSize: config.OverlapSize,
		Separators:  recursiveSeparators(config.CustomSeparators),
		LenFunc:     utf8.RuneCountInString,
		KeepType:    recursive.KeepTypeEnd,
	})
	if err != nil {
		return nil, fmt.Errorf("创建递归分割器失败: %v", err)
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("递归分割文档失败: %v", err)
	}

	return result, nil
}

// MarkdownDocumentSplitter Markdown文档切割器
type MarkdownDocumentSplitter struct{}

func (m *MarkdownDocumentSplitter) GetType() string {
	return model.SplitterTypeMarkdown
}

func (m *MarkdownDocumentSplitter) ValidateConfig(config request.SplitterConfig) error {
	return (&RecursiveDocumentSplitter{}).ValidateConfig(config)
}

func (m *MarkdownDocumentSplitter) Split(ctx context.Context, documents []*schema.Document, config request.SplitterConfig) ([]*schema.Document, error) {
	splitter, err := markdown.NewHeaderSplitter(ctx, &markdown.HeaderConfig{
		Headers: map[string]string{
			"#":   "h1",
			"##":  "h2",
			"###": "h3",
		},
		TrimHeaders: true,
	})
	if err != nil {
		return nil, fmt.Errorf("创建Markdown分割器失败: %v", err)
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("Markdown分割文档失败: %v", err)
	}

	// Header splitting preserves structure but does not enforce a size limit.
	// Recursively split every section so chunk_size also applies to Markdown.
	result, err = (&RecursiveDocumentSplitter{}).Split(ctx, result, config)
	if err != nil {
		return nil, fmt.Errorf("Markdown段落二次分割失败: %v", err)
	}
	return result, nil
}

// SemanticDocumentSplitter 语义文档切割器
type SemanticDocumentSplitter struct{}

func (s *SemanticDocumentSplitter) GetType() string {
	return model.SplitterTypeSemantic
}

func (s *SemanticDocumentSplitter) ValidateConfig(config request.SplitterConfig) error {
	// 语义切割器需要embedder，在Split方法中检查
	return nil
}

func (s *SemanticDocumentSplitter) Split(ctx context.Context, documents []*schema.Document, config request.SplitterConfig) ([]*schema.Document, error) {
	embedder, err := GetEmbedder(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取embedder失败: %v", err)
	}

	// 设置默认分隔符
	separators := config.CustomSeparators
	if len(separators) == 0 {
		separators = []string{"\n\n", "\n", "。", "！", "？", "，"}
	}

	splitter, err := semantic.NewSplitter(ctx, &semantic.Config{
		Embedding:  embedder,
		BufferSize: 10,
		Separators: separators,
	})
	if err != nil {
		return nil, fmt.Errorf("创建语义分割器失败: %v", err)
	}

	result, err := splitter.Transform(ctx, documents)
	if err != nil {
		return nil, fmt.Errorf("语义分割文档失败: %v", err)
	}

	return result, nil
}

// SerializeSeparators 序列化分隔符数组为JSON字符串
func SerializeSeparators(separators []string) string {
	if len(separators) == 0 {
		return ""
	}
	data, _ := json.Marshal(separators)
	return string(data)
}

// DeserializeSeparators 反序列化JSON字符串为分隔符数组
func DeserializeSeparators(data string) []string {
	if data == "" {
		return []string{}
	}
	var separators []string
	json.Unmarshal([]byte(data), &separators)
	return separators
}

// GetDefaultSplitterConfig 获取默认切割器配置
func GetDefaultSplitterConfig() request.SplitterConfig {
	return request.SplitterConfig{
		Type:             model.SplitterTypeRecursive,
		ChunkSize:        1000,
		OverlapSize:      200,
		CustomSeparators: []string{"\n\n", "\n", "。", "！", "？", "，", " "},
	}
}
