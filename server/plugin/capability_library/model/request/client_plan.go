package request

import (
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
)

type ClientPlanItemInput struct {
	AssetID        uint   `json:"assetID" form:"assetID" binding:"required,gt=0"`
	Priority       string `json:"priority" form:"priority" binding:"max=32"`
	Reason         string `json:"reason" form:"reason"`
	AdaptedContent string `json:"adaptedContent" form:"adaptedContent"`
	Note           string `json:"note" form:"note"`
	SortOrder      int    `json:"sortOrder" form:"sortOrder"`
}

type ClientPlanInput struct {
	CustomerName    string                       `json:"customerName" form:"customerName" binding:"required,max=191"`
	CustomerContext string                       `json:"customerContext" form:"customerContext"`
	Diagnosis       string                       `json:"diagnosis" form:"diagnosis"`
	MatchContext    model.ClientPlanMatchContext `json:"matchContext" form:"matchContext"`
	Status          string                       `json:"status" form:"status" binding:"omitempty,oneof=draft ready"`
	Items           []ClientPlanItemInput        `json:"items" binding:"max=200,dive"`
}

type CreateClientPlanRequest struct{ ClientPlanInput }

type UpdateClientPlanRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
	ClientPlanInput
}

type ClientPlanIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type ClientPlanSearch struct {
	commonRequest.PageInfo
	Status string `json:"status" form:"status"`
}
