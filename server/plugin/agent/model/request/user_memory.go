package request

// SaveUserMemory 保存用户全局记忆（整篇覆盖式编辑，支持复制粘贴调整）
type SaveUserMemory struct {
	// Content 为 nil 表示不改内容（如只切换开关）；为空字符串表示清空内容
	Content *string `json:"content" form:"content"`
	// Enabled 为 nil 表示不改开关
	Enabled *bool `json:"enabled" form:"enabled"`
}
