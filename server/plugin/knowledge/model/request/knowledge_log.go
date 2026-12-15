package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type KnowledgeActivitySummaryRequest struct {
	KnowledgeBaseID uint   `form:"knowledgeBaseID" json:"knowledgeBaseID"`
	StartDate       string `form:"startDate" json:"startDate"`
	EndDate         string `form:"endDate" json:"endDate"`
}

type KnowledgeActivityLogSearch struct {
	request.PageInfo
	KnowledgeBaseID uint   `form:"knowledgeBaseID" json:"knowledgeBaseID"`
	Action          string `form:"action" json:"action"`
	ResourceType    string `form:"resourceType" json:"resourceType"`
	Source          string `form:"source" json:"source"`
	StartDate       string `form:"startDate" json:"startDate"`
	EndDate         string `form:"endDate" json:"endDate"`
}
