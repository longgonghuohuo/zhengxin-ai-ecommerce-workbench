package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"

// PromptDictWordListResponse 词典词条列表响应
type PromptDictWordListResponse struct {
	List  []model.PromptDictWord `json:"list"`
	Total int64                  `json:"total"`
}

// PromptDictTreeNode 词典分类树节点
type PromptDictTreeNode struct {
	Name     string                 `json:"name"`     // 当前层级名称
	FullPath string                 `json:"fullPath"` // 完整路径，如 容貌/眼睛
	Children []*PromptDictTreeNode  `json:"children"` // 子分类
	Words    []model.PromptDictWord `json:"words"`    // 本层级直接挂载的词条
}

// BatchImportPromptDictResponse 批量导入结果
type BatchImportPromptDictResponse struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

// TranslatePromptResponse 翻译结果
type TranslatePromptResponse struct {
	Source string `json:"source"`
	Result string `json:"result"`
	Lang   string `json:"lang"` // 结果语言 zh / en
}
