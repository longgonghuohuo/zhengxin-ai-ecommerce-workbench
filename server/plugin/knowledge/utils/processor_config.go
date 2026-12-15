package utils

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ProcessorConfig 处理器配置
type ProcessorConfig struct {
	// 是否启用原生处理
	EnableNativeProcessing bool

	// 是否启用智能降级
	EnableAutoFallback bool

	// OCR阈值设置
	OCRThresholds OCRThresholds

	// 支持的文件类型
	SupportedTypes map[string]string
}

// OCRThresholds OCR阈值配置
type OCRThresholds struct {
	// PDF文本提取最小字符数，少于此数量将使用OCR
	PDFMinTextLength int

	// 文档处理超时时间（秒）
	ProcessTimeout int

	// 最大文件大小（MB）
	MaxFileSizeMB int
}

// GetDefaultProcessorConfig 获取默认配置
func GetDefaultProcessorConfig() *ProcessorConfig {
	return &ProcessorConfig{
		EnableNativeProcessing: true,
		EnableAutoFallback:     true,
		OCRThresholds: OCRThresholds{
			PDFMinTextLength: 100,
			ProcessTimeout:   300, // 5分钟
			MaxFileSizeMB:    50,  // 50MB
		},
		SupportedTypes: map[string]string{
			".txt":      "plaintext",
			".md":       "plaintext",
			".markdown": "plaintext",
			".html":     "plaintext",
			".htm":      "plaintext",
			".csv":      "plaintext",
			".docx":     "document", // 暂时OCR
			".doc":      "document", // 暂时OCR
			".xlsx":     "document", // 暂时OCR
			".xls":      "document", // 暂时OCR
			".pptx":     "document", // 暂时OCR
			".ppt":      "document", // 暂时OCR
			".pdf":      "document", // 暂时OCR
			".jpg":      "image",
			".jpeg":     "image",
			".png":      "image",
			".gif":      "image",
			".bmp":      "image",
		},
	}
}

var (
	processorConfig     *ProcessorConfig
	processorConfigOnce sync.Once
)

// ProcessorConfigInstance 全局处理器配置（单例）
func ProcessorConfigInstance() *ProcessorConfig {
	processorConfigOnce.Do(func() {
		processorConfig = GetDefaultProcessorConfig()
	})
	return processorConfig
}

// MaxFileSizeBytes 最大文件字节数
func (c *ProcessorConfig) MaxFileSizeBytes() int64 {
	return int64(c.OCRThresholds.MaxFileSizeMB) * 1024 * 1024
}

// ValidateFileType 校验扩展名白名单。
// 白名单之外的文件（.zip/.exe 等）直接拒绝，避免盲发给 OCR 服务白白计费。
func (c *ProcessorConfig) ValidateFileType(fileExt string) error {
	if _, ok := c.SupportedTypes[strings.ToLower(fileExt)]; !ok {
		return fmt.Errorf("不支持的文件类型: %s（支持: %s）", fileExt, c.SupportedTypesHint())
	}
	return nil
}

// SupportedTypesHint 返回支持的扩展名提示，用于错误信息
func (c *ProcessorConfig) SupportedTypesHint() string {
	exts := make([]string, 0, len(c.SupportedTypes))
	for ext := range c.SupportedTypes {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return strings.Join(exts, " ")
}

// ValidateFile 验证文件是否支持处理
func (c *ProcessorConfig) ValidateFile(fileURL string, fileSize int64) error {
	// 检查扩展名
	if err := c.ValidateFileType(filepath.Ext(fileURL)); err != nil {
		return err
	}

	// 检查文件大小
	if maxSize := c.MaxFileSizeBytes(); fileSize > maxSize {
		return fmt.Errorf("文件大小 %.1f MB 超过限制 %d MB",
			float64(fileSize)/(1024*1024), c.OCRThresholds.MaxFileSizeMB)
	}

	return nil
}

// GetProcessingStrategy 获取文件处理策略
func (c *ProcessorConfig) GetProcessingStrategy(fileType string) string {
	if strategy, exists := c.SupportedTypes[fileType]; exists {
		return strategy
	}
	return "ocr" // 默认使用OCR
}
