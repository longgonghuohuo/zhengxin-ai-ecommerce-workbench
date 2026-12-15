package request

import (
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
)

type CreateTaskRequest struct {
	model.Input
	RequestKey string `json:"requestKey" binding:"required,min=8,max=80"`
}
type IDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
type AssetRequest struct {
	ID       uint `form:"id" binding:"required"`
	Download bool `form:"download"`
}
type TaskSearch struct{ common.PageInfo }
type PublishShowcaseRequest struct {
	ID    uint   `json:"id" binding:"required"`
	Title string `json:"title" binding:"max=120"`
}
