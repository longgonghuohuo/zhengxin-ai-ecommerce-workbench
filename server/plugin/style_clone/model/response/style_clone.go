package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"

// AnalyzeReferenceResponse 看图拆解结果
type AnalyzeReferenceResponse struct {
	// Fields 是整组参考图跨图求同后的 60 维联合拆解结果。
	Fields          map[string]string              `json:"fields"`
	PerImage        []model.ReferenceImageAnalysis `json:"perImage"`
	ConsensusGenes  []model.ConsensusGene          `json:"consensusGenes"`
	StyleSummary    string                         `json:"styleSummary"`
	RegenPrompt     string                         `json:"regenPrompt"`
	AnalysisVersion string                         `json:"analysisVersion"`
	// AnalysisProof 将逐图证据、跨图共识与当前用户/组织绑定，保存正式风格母体时必须回传。
	AnalysisProof string `json:"analysisProof"`
	// StylePrompt 服务端从 B 类维度提炼的视觉基因，前端可直接用于出图
	StylePrompt string `json:"stylePrompt"`
}

// AnalyzeProductResponse 产品语义识别结果及与账号、产品图绑定的短期凭证。
type AnalyzeProductResponse struct {
	Analysis      model.ProductSemanticAnalysis `json:"analysis"`
	AnalysisProof string                        `json:"analysisProof"`
}

// BatchGenerateItem 一版出图任务
type BatchGenerateItem struct {
	TaskID uint   `json:"taskId"`
	Prompt string `json:"prompt"`
}

// BatchGenerateResponse 批量出图下发结果
type BatchGenerateResponse struct {
	Items []BatchGenerateItem `json:"items"`
}

// TaskStatusItem 单个出图任务的进度。
type TaskStatusItem struct {
	ID           uint     `json:"id"`
	Status       string   `json:"status"` // pending/processing/completed/failed
	ImageUrls    []string `json:"imageUrls"`
	ErrorMessage string   `json:"errorMessage"`
}

// TaskStatusResponse 批量任务进度。
type TaskStatusResponse struct {
	Items []TaskStatusItem `json:"items"`
}
