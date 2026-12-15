package utils

import (
	"regexp"
	"strings"
)

// attachmentTagPatterns 匹配知识块内容中的附件标签：<图片>url</图片>、<视频>url</视频>、<文件>url</文件>。
// Go 的 RE2 不支持反向引用，按标签逐个匹配以保证开闭标签一致，与前端解析器（\1 反向引用）语义对齐。
var attachmentTagPatterns = []struct {
	pattern     *regexp.Regexp
	placeholder string
}{
	{regexp.MustCompile(`<图片>[\s\S]*?</图片>`), "[图片]"},
	{regexp.MustCompile(`<视频>[\s\S]*?</视频>`), "[视频]"},
	{regexp.MustCompile(`<文件>[\s\S]*?</文件>`), "[文件]"},
}

// multiWhitespacePattern 折叠连续空白，避免剥离标签后残留大段空行
var multiWhitespacePattern = regexp.MustCompile(`[ \t]*\n[\s]*\n+`)

// BuildEmbeddingText 生成用于向量化的文本：把附件标签替换为语义占位符（[图片]/[视频]/[文件]），
// 避免七牛 URL 这类随机字符串污染向量，导致语义检索召回质量下降。
// 存库内容仍保留原始标签，仅向量化输入做清洗。
func BuildEmbeddingText(content string) string {
	text := content
	for _, tag := range attachmentTagPatterns {
		text = tag.pattern.ReplaceAllString(text, tag.placeholder)
	}

	text = multiWhitespacePattern.ReplaceAllString(text, "\n\n")
	text = strings.TrimSpace(text)

	// 纯附件知识块剥离后可能只剩占位符，保持非空即可正常向量化
	if text == "" {
		return "[附件]"
	}
	return text
}
