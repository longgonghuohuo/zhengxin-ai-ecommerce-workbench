package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreatePromptDictWordRequest 创建词典词条请求
type CreatePromptDictWordRequest struct {
	Text    string `json:"text" binding:"required,max=500"`
	LangZh  string `json:"langZh" binding:"max=500"`
	SubType string `json:"subType" binding:"max=64"`
	Dir     string `json:"dir" binding:"max=64"`
	Alias   string `json:"alias" binding:"max=500"`
	Desc    string `json:"desc" binding:"max=2000"`
	Sort    int    `json:"sort"`
	Enabled *bool  `json:"enabled"`
}

// UpdatePromptDictWordRequest 更新词典词条请求
type UpdatePromptDictWordRequest struct {
	ID      uint   `json:"id" binding:"required"`
	Text    string `json:"text" binding:"required,max=500"`
	LangZh  string `json:"langZh" binding:"max=500"`
	SubType string `json:"subType" binding:"max=64"`
	Dir     string `json:"dir" binding:"max=64"`
	Alias   string `json:"alias" binding:"max=500"`
	Desc    string `json:"desc" binding:"max=2000"`
	Sort    int    `json:"sort"`
	Enabled *bool  `json:"enabled"`
}

// PromptDictWordSearch 词典词条搜索
type PromptDictWordSearch struct {
	request.PageInfo
	Keyword string `json:"keyword" form:"keyword"`
	SubType string `json:"subType" form:"subType"`
	Dir     string `json:"dir" form:"dir"`
}

// BatchImportPromptDictItem 批量导入的单个词条
type BatchImportPromptDictItem struct {
	Text    string `json:"text" binding:"required,max=500"`
	LangZh  string `json:"langZh" binding:"max=500"`
	SubType string `json:"subType" binding:"max=64"`
	Dir     string `json:"dir" binding:"max=64"`
	Alias   string `json:"alias" binding:"max=500"`
	Desc    string `json:"desc" binding:"max=2000"`
}

// BatchImportPromptDictRequest 批量导入词典请求
type BatchImportPromptDictRequest struct {
	Items     []BatchImportPromptDictItem `json:"items" binding:"required,min=1,max=500,dive"`
	Overwrite bool                        `json:"overwrite"` // 同名(text)是否覆盖
}

// TranslatePromptRequest 翻译请求（最佳努力，用于词典外的词）
type TranslatePromptRequest struct {
	Text   string `json:"text" binding:"required,max=20000"`
	Target string `json:"target" binding:"omitempty,oneof=zh en"` // zh / en，默认按内容自动判断
}
