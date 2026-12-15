package request

import common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateApparelTaskRequest 创建服饰原子操作任务。
// Assets 按角色分组；具体哪些角色必填、各几张，由 service/rules.go 的操作契约决定，
// 这里只做通用的形状校验，避免把契约拆散到两个地方。
type CreateApparelTaskRequest struct {
	Operation string             `json:"operation" form:"operation" binding:"required,oneof=garment_extract garment_swap pose_change"`
	Assets    []AssetRoleBinding `json:"assets" form:"assets" binding:"required,min=1,max=8,dive"`
	// OutputCount 为 0 或缺省时沿用该操作的默认张数；上限由操作契约决定。
	OutputCount     int    `json:"outputCount" form:"outputCount" binding:"omitempty,min=1,max=8"`
	UserInstruction string `json:"userInstruction" form:"userInstruction" binding:"max=500"`
}

// AssetRoleBinding 是「某个角色用哪几张素材」的绑定，顺序即提示词里的图序。
type AssetRoleBinding struct {
	Role     string `json:"role" form:"role" binding:"required,oneof=source model garment reference"`
	AssetIDs []uint `json:"assetIds" form:"assetIds" binding:"required,min=1,max=8,dive,gt=0"`
}

// ApparelTaskIDRequest 按任务 ID 操作（详情 / 取消）。
type ApparelTaskIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

// RetryApparelResultRequest 单槽重试。
type RetryApparelResultRequest struct {
	ResultID uint `json:"resultId" form:"resultId" binding:"required,gt=0"`
}

// ApparelTaskSearch 任务列表查询条件。
type ApparelTaskSearch struct {
	common.PageInfo
	Operation string `json:"operation" form:"operation" binding:"omitempty,oneof=garment_extract garment_swap pose_change"`
	Status    string `json:"status" form:"status" binding:"omitempty,oneof=queued generating partial_succeeded succeeded failed canceled"`
}
