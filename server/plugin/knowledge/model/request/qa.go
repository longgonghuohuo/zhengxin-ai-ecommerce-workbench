package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateQaItemRequest struct {
	KnowledgeBaseID  uint     `json:"knowledgeBaseID" binding:"required"`
	StandardQuestion string   `json:"standardQuestion" binding:"required"`
	SimilarQuestions []string `json:"similarQuestions"`
	Answer           string   `json:"answer" binding:"required"`
}

type UpdateQaItemRequest struct {
	ID               uint     `json:"id" binding:"required"`
	StandardQuestion string   `json:"standardQuestion" binding:"required"`
	SimilarQuestions []string `json:"similarQuestions"`
	Answer           string   `json:"answer" binding:"required"`
}

type GetQaItemListRequest struct {
	request.PageInfo
	KnowledgeBaseID uint   `form:"knowledgeBaseID" binding:"required"`
	Keyword         string `form:"keyword"`
}

type ExportQaCsvRequest struct {
	KnowledgeBaseID uint `form:"knowledgeBaseID" binding:"required"`
}

type DeleteQaItemRequest struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

type QaImportError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type ImportQaCsvResult struct {
	Success int             `json:"success"`
	Failed  int             `json:"failed"`
	Errors  []QaImportError `json:"errors,omitempty"`
}
