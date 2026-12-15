package request

import common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateTaskRequest struct {
	ProductAssetIDs    []uint `json:"productAssetIds" form:"productAssetIds" binding:"required,min=1,max=5,dive,gt=0"`
	Scene              string `json:"scene" form:"scene" binding:"required,oneof=home_lifestyle commute unboxing handheld_detail outdoor_lifestyle"`
	ProductDescription string `json:"productDescription" form:"productDescription" binding:"max=2000"`
	StyleInstruction   string `json:"styleInstruction" form:"styleInstruction" binding:"max=1000"`
}

type TaskIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type TaskSearch struct {
	common.PageInfo
	Status string `json:"status" form:"status" binding:"omitempty,oneof=queued generating partial_succeeded succeeded failed"`
}
