package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const (
	DeletionRequestStatusPending   = "pending"
	DeletionRequestStatusApproved  = "approved"
	DeletionRequestStatusRejected  = "rejected"
	DeletionRequestStatusCancelled = "cancelled"
)

// DeletionRequest records one reviewed request to disable a managed annotation agent.
type DeletionRequest struct {
	global.GVA_MODEL
	TenantID    uint       `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID   uint       `json:"profileID" gorm:"column:profile_id;index;not null;comment:批注式智能体配置ID"`
	Status      string     `json:"status" gorm:"column:status;type:varchar(24);index;not null;comment:pending/approved/rejected/cancelled"`
	Reason      string     `json:"reason" gorm:"column:reason;type:text;not null;comment:申请删除原因"`
	RequestedBy uint       `json:"requestedBy" gorm:"column:requested_by;index;not null;comment:申请人"`
	ReviewedBy  *uint      `json:"reviewedBy" gorm:"column:reviewed_by;index;comment:审核人"`
	ReviewNote  string     `json:"reviewNote" gorm:"column:review_note;type:text;comment:审核说明"`
	ReviewedAt  *time.Time `json:"reviewedAt" gorm:"column:reviewed_at;comment:审核时间"`
}

func (DeletionRequest) TableName() string { return "annotation_agent_deletion_requests" }
