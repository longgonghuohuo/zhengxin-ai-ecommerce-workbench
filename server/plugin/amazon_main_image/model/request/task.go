package request

import common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateTaskRequest struct {
	ProductAssetIDs   []uint `json:"productAssetIds" form:"productAssetIds" binding:"required,min=1,max=5,dive,gt=0"`
	ReferenceAssetIDs []uint `json:"referenceAssetIds" form:"referenceAssetIds" binding:"omitempty,max=5,dive,gt=0"`
	ProductName       string `json:"productName" form:"productName" binding:"required,max=200"`
	AmazonCategory    string `json:"amazonCategory" form:"amazonCategory" binding:"required,max=200"`
	ProductFacts      string `json:"productFacts" form:"productFacts" binding:"max=4000"`
	TargetAudience    string `json:"targetAudience" form:"targetAudience" binding:"max=1000"`
	UseScenarios      string `json:"useScenarios" form:"useScenarios" binding:"max=1000"`
	StyleInstruction  string `json:"styleInstruction" form:"styleInstruction" binding:"max=1000"`
}

type TaskIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type ResultIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type TaskSearch struct {
	common.PageInfo
	Status string `json:"status" form:"status" binding:"omitempty,oneof=queued planning generating partial_succeeded succeeded failed"`
}
