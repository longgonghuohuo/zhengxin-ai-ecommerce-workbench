package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

// OptimizePromptResponse 优化/迭代结果（共用）
type OptimizePromptResponse struct {
	OptimizedPrompt string `json:"optimizedPrompt"` // 优化后的提示词
}

// CompareTestResponse 对比测试结果
type CompareTestResponse struct {
	OriginalOutput  string `json:"originalOutput"`  // 原始提示词的模型输出
	OptimizedOutput string `json:"optimizedOutput"` // 优化提示词的模型输出
}

// OptimizeTemplateListResponse 优化模板列表
type OptimizeTemplateListResponse struct {
	List  []model.PromptOptimizeTemplate `json:"list"`
	Total int64                          `json:"total"`
}

// OptimizeFavoriteListResponse 收藏列表
type OptimizeFavoriteListResponse struct {
	List  []model.PromptOptimizeFavorite `json:"list"`
	Total int64                          `json:"total"`
}
