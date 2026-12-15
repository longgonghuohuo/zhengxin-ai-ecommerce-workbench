package request

import commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateTaskRequest struct {
	AssetIDs        []uint `json:"assetIds" binding:"required,min=1,max=10,dive,gt=0"`
	ProductID       *uint  `json:"productId" binding:"omitempty,gt=0"`
	AssetVersionIDs []uint `json:"assetVersionIds" binding:"omitempty,max=10,dive,gt=0"`
	ProductName     string `json:"productName" binding:"required,max=255"`
	ProductCategory string `json:"productCategory" binding:"required,max=128"`
	Platform        string `json:"platform" binding:"required,oneof=淘宝 天猫 拼多多 抖音 小红书 京东"`
	ProductPrice    string `json:"productPrice" binding:"max=64"`
	TargetAudience  string `json:"targetAudience" binding:"max=1000"`
	SellingPoints   string `json:"sellingPoints" binding:"required,max=2000"`
	UsageScene      string `json:"usageScene" binding:"max=1000"`
	Placement       string `json:"placement" binding:"required,oneof=搜索 推荐 直通车 活动页 信息流"`
	Goal            string `json:"goal" binding:"omitempty,oneof=click_through_rate"`
}

type TaskListSearch struct {
	commonRequest.PageInfo
	Status    string `json:"status" form:"status" binding:"omitempty,oneof=queued processing succeeded failed billing_failed"`
	ProductID *uint  `json:"productId" form:"productId" binding:"omitempty,gt=0"`
}

type TaskIDRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
}

type CreateGenerationRequest struct {
	TaskImageID uint   `json:"taskImageId" binding:"required,gt=0"`
	Prompt      string `json:"prompt" binding:"required,max=6000"`
}

type GenerationIDRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
}
