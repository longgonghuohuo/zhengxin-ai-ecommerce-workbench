package request

import (
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"gorm.io/datatypes"
)

type CreateTaskRequest struct {
	ProductAssetID               uint   `json:"productAssetId" form:"productAssetId" binding:"required"`
	ReferenceAssetID             uint   `json:"referenceAssetId" form:"referenceAssetId" binding:"required"`
	SpokespersonAssetID          *uint  `json:"spokespersonAssetId" form:"spokespersonAssetId"`
	SpokespersonSignatureAssetID *uint  `json:"spokespersonSignatureAssetId" form:"spokespersonSignatureAssetId"`
	AnalysisModelID              uint   `json:"analysisModelId" form:"analysisModelId"`
	RulePack                     string `json:"rulePack" form:"rulePack" binding:"required"`
}

type CreatePlansRequest struct {
	TaskID      uint           `json:"taskId" form:"taskId" binding:"required"`
	Direction   string         `json:"direction" form:"direction" binding:"required"`
	Count       int            `json:"count" form:"count" binding:"required,oneof=3 4 5"`
	CopyOptions datatypes.JSON `json:"copyOptions" form:"copyOptions"`
}

type PlanTextBlock struct {
	Role    string `json:"role" form:"role" binding:"required"`
	Content string `json:"content" form:"content" binding:"required"`
	Zone    string `json:"zone" form:"zone" binding:"required"`
}

type UpdatePlanBriefRequest struct {
	PlanID      uint            `json:"planId" form:"planId" binding:"required"`
	TextBlocks  []PlanTextBlock `json:"textBlocks" form:"textBlocks" binding:"required,min=1,max=8,dive"`
	SceneDesc   string          `json:"sceneDesc" form:"sceneDesc" binding:"required"`
	SubjectDesc string          `json:"subjectDesc" form:"subjectDesc" binding:"required"`
	Composition string          `json:"composition" form:"composition" binding:"required"`
	Atmosphere  string          `json:"atmosphere" form:"atmosphere" binding:"required"`
}

type IDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type TaskSearch struct {
	common.PageInfo
	Status   string `json:"status" form:"status"`
	RulePack string `json:"rulePack" form:"rulePack"`
}

// Omitted/zero analysisModelId retains the task's explicit model selection.
type RetryTaskRequest struct {
	ID              uint `json:"id" binding:"required"`
	AnalysisModelID uint `json:"analysisModelId"`
}
