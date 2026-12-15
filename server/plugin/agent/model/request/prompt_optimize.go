package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// OptimizePromptRequest 优化提示词请求
type OptimizePromptRequest struct {
	OriginalPrompt string `json:"originalPrompt" binding:"required"` // 待优化的原始提示词
	Mode           string `json:"mode"`                              // system / user，默认 system
	TemplateID     *uint  `json:"templateId"`                        // 优化模板ID（为空则用该模式默认内置模板）
	Requirements   string `json:"requirements"`                      // 额外优化要求（可选）
	ModelID        uint   `json:"modelId" binding:"required"`        // 使用的LLM模型ID
}

// IteratePromptRequest 迭代优化请求
type IteratePromptRequest struct {
	LastPrompt     string `json:"lastPrompt" binding:"required"`  // 上一轮优化结果
	OriginalPrompt string `json:"originalPrompt"`                 // 原始提示词（可选，供模型参考）
	Instruction    string `json:"instruction" binding:"required"` // 迭代指令
	Mode           string `json:"mode"`                           // system / user
	TemplateID     *uint  `json:"templateId"`                     // 迭代模板ID（为空用默认 iterate 模板）
	ModelID        uint   `json:"modelId" binding:"required"`
}

// TestMessage 多轮测试的单条消息
type TestMessage struct {
	Role    string `json:"role"`    // user / assistant
	Content string `json:"content"` // 内容（支持 {{变量}}）
}

// CompareTestRequest 对比测试请求
type CompareTestRequest struct {
	OriginalPrompt  string            `json:"originalPrompt" binding:"required"`  // 原始提示词
	OptimizedPrompt string            `json:"optimizedPrompt" binding:"required"` // 优化后提示词
	TestInput       string            `json:"testInput"`                          // 单轮测试输入（system模式作为用户消息）
	Messages        []TestMessage     `json:"messages"`                           // 多轮测试消息（优先于 testInput）
	Variables       map[string]string `json:"variables"`                          // 变量表，替换 {{key}}
	Mode            string            `json:"mode"`                               // system / user
	ModelID         uint              `json:"modelId" binding:"required"`         // 优化使用的模型
	TestModelID     uint              `json:"testModelId"`                        // 测试使用的模型（为空回退 ModelID）
}

// CreateOptimizeFavoriteRequest 收藏优化结果
type CreateOptimizeFavoriteRequest struct {
	Title           string `json:"title" binding:"required"`
	Mode            string `json:"mode"`
	OriginalPrompt  string `json:"originalPrompt"`
	OptimizedPrompt string `json:"optimizedPrompt" binding:"required"`
	ModelName       string `json:"modelName"`
}

// CreateOptimizeTemplateRequest 创建优化模板
type CreateOptimizeTemplateRequest struct {
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type" binding:"required"` // system / user / iterate
	Content     string `json:"content" binding:"required"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Enabled     *bool  `json:"enabled"`
}

// UpdateOptimizeTemplateRequest 更新优化模板
type UpdateOptimizeTemplateRequest struct {
	ID          uint   `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Content     string `json:"content" binding:"required"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Enabled     *bool  `json:"enabled"`
}

// OptimizeTemplateSearch 优化模板搜索
type OptimizeTemplateSearch struct {
	request.PageInfo
	Type    string `json:"type" form:"type"`
	Keyword string `json:"keyword" form:"keyword"`
}
