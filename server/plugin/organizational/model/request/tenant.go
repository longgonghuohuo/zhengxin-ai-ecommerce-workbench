package request

import commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateTenantRequest struct {
	Code              string `json:"code" binding:"required"`
	Name              string `json:"name" binding:"required"`
	OwnerUserID       *uint  `json:"ownerUserId"`
	OwnerUsername     string `json:"ownerUsername"`
	OwnerNickname     string `json:"ownerNickname"`
	OwnerPassword     string `json:"ownerPassword"`
	PlanCode          string `json:"planCode"`
	MemberLimit       int    `json:"memberLimit"`
	StorageLimitBytes int64  `json:"storageLimitBytes"`
	MonthlyPointLimit int    `json:"monthlyPointLimit"`
}

type TenantSearch struct {
	commonRequest.PageInfo
	Status string `json:"status" form:"status"`
}

type UpdateTenantStatusRequest struct {
	TenantID uint   `json:"tenantId" binding:"required"`
	Status   string `json:"status" binding:"required"`
	Reason   string `json:"reason"`
}

type TenantMemberSearch struct {
	commonRequest.PageInfo
	TenantID uint   `json:"tenantId" form:"tenantId"`
	Status   string `json:"status" form:"status"`
	Role     string `json:"role" form:"role"`
}

type UpdateTenantMemberRequest struct {
	TenantID         uint   `json:"tenantId" binding:"required"`
	UserID           uint   `json:"userId" binding:"required"`
	PrimaryOrgNodeID uint   `json:"primaryOrgNodeId" binding:"required"`
	Role             string `json:"role" binding:"required"`
	Status           string `json:"status" binding:"required"`
}
