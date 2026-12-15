package mcpTool

import (
	"regexp"
	"strings"
)

// sanitizeToolName 清理工具名称，确保符合OpenAI API要求 (^[a-zA-Z0-9_-]+$)
func sanitizeToolName(name string) string {
	// 1. 替换空格为下划线
	name = strings.ReplaceAll(name, " ", "_")

	// 2. 移除所有不符合要求的字符，只保留字母、数字、下划线和连字符
	reg := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	name = reg.ReplaceAllString(name, "")

	// 3. 确保名称不为空，如果为空则使用默认值
	if name == "" {
		name = "tool"
	}

	// 4. 确保长度不超过64个字符
	if len(name) > 60 { // 留4个字符给后缀
		name = name[:60]
	}

	return name
}
