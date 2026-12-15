package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateSchemePlanRequest 发起一次策划
type CreateSchemePlanRequest struct {
	Scene       string            `json:"scene" binding:"required,max=64"` // main_image/detail/sku/buyer_show/storyboard
	Title       string            `json:"title" binding:"max=200"`
	ProductInfo string            `json:"productInfo" binding:"max=20000"`
	Demand      string            `json:"demand" binding:"max=20000"`
	Materials   []MaterialSlot    `json:"materials" binding:"max=10"`
	Vars        map[string]string `json:"vars"`
	TemplateID  uint              `json:"templateId"`              // 生图阶段套用的提示词模板
	ModelID     uint              `json:"modelId"`                 // model_manager 图片模型ID
	Model       string            `json:"model" binding:"max=128"` // 生图模型
	AspectRatio string            `json:"aspectRatio" binding:"max=32"`
	Count       int               `json:"count" binding:"omitempty,min=1,max=12"` // 方案条数
}

// SchemePlanSearchRequest 策划批次列表查询
type SchemePlanSearchRequest struct {
	request.PageInfo
	Scene  string `json:"scene" form:"scene"`
	Status string `json:"status" form:"status"`
}

// GetSchemePlanRequest 读取单个批次
type GetSchemePlanRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// DeleteSchemePlanRequest 删除批次
type DeleteSchemePlanRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// UpdateSchemeRequest 生图前手改方案
type UpdateSchemeRequest struct {
	ID      uint   `json:"id" binding:"required"`
	Title   string `json:"title" binding:"max=200"`
	Intent  string `json:"intent" binding:"max=10000"`
	Content string `json:"content" binding:"required,max=20000"`
	Copy    string `json:"copy" binding:"max=10000"`
}

// GenerateSchemesRequest 勾选方案批量生图。SchemeIDs 为空表示全选。
type GenerateSchemesRequest struct {
	PlanID      uint   `json:"planId" binding:"required"`
	SchemeIDs   []uint `json:"schemeIds" binding:"max=12"`
	ModelID     uint   `json:"modelId"`
	Model       string `json:"model" binding:"max=128"`
	AspectRatio string `json:"aspectRatio" binding:"max=32"`
}
