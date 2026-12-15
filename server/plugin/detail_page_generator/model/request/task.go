package request

import common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateTaskRequest carries both generation modes. Mode-dependent required
// fields are validated in the service layer, not by binding tags, so that the
// API layer stays free of business rules and an omitted Mode keeps behaving
// exactly like the original reference-only contract.
type CreateTaskRequest struct {
	Mode              string           `json:"mode" form:"mode" binding:"omitempty,oneof=reference module product_set"`
	ProductAssetIDs   []uint           `json:"productAssetIds" form:"productAssetIds" binding:"required,min=1,max=6"`
	ReferenceAssetIDs []uint           `json:"referenceAssetIds" form:"referenceAssetIds" binding:"omitempty,max=12"`
	Prompt            string           `json:"prompt" form:"prompt" binding:"max=2000"`
	Platform          string           `json:"platform" form:"platform" binding:"max=32"`
	Language          string           `json:"language" form:"language" binding:"max=16"`
	SellingPoints     string           `json:"sellingPoints" form:"sellingPoints" binding:"max=2000"`
	ModuleCodes       []string         `json:"moduleCodes" form:"moduleCodes" binding:"omitempty,max=8,dive,max=64"`
	ProductSetItems   []ProductSetItem `json:"productSetItems" form:"productSetItems" binding:"omitempty,max=4,dive"`
}

// ProductSetItem requests independent output slots for one approved image role.
type ProductSetItem struct {
	Code  string `json:"code" form:"code" binding:"required,max=64"`
	Count int    `json:"count" form:"count" binding:"required,min=1,max=3"`
}

type GenerateSellingPointsRequest struct {
	Mode            string `json:"mode" form:"mode" binding:"omitempty,oneof=module product_set"`
	ProductAssetIDs []uint `json:"productAssetIds" form:"productAssetIds" binding:"required,min=1,max=6"`
	Platform        string `json:"platform" form:"platform" binding:"max=32"`
	Language        string `json:"language" form:"language" binding:"max=16"`
	Hint            string `json:"hint" form:"hint" binding:"max=500"`
}

type ResultIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type TaskIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type TaskSearch struct {
	common.PageInfo
	Status string `json:"status" form:"status"`
	Mode   string `json:"mode" form:"mode" binding:"omitempty,oneof=reference module product_set"`
}
