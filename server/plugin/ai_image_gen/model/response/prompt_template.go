package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"

// PromptTemplateResponse 提示词模板响应
type PromptTemplateResponse struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Category    string `json:"category"`
	Sort        int    `json:"sort"`
}

// PromptTemplateListResponse 提示词模板列表响应
type PromptTemplateListResponse struct {
	List  []model.PromptTemplate `json:"list"`
	Total int64                  `json:"total"`
}
