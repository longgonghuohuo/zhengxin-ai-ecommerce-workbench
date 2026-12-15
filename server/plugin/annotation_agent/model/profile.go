package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// Profile identifies one annotation agent managed inside a tenant.
type Profile struct {
	global.GVA_MODEL
	TenantID         uint       `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	OrgID            uint       `json:"orgID" gorm:"column:org_id;index;not null;comment:托管智能体所属组织节点"`
	ManagedAgentUUID uuid.UUID  `json:"managedAgentUUID" gorm:"column:managed_agent_uuid;type:uuid;uniqueIndex;not null;comment:插件创建的专属智能体UUID"`
	SourceAgentUUID  uuid.UUID  `json:"sourceAgentUUID" gorm:"column:source_agent_uuid;type:uuid;index;not null;comment:创建时的配置来源智能体UUID"`
	StableVersionID  *uint      `json:"stableVersionID" gorm:"column:stable_version_id;index;comment:当前正式提示词版本ID"`
	GrayVersionID    *uint      `json:"grayVersionID" gorm:"column:gray_version_id;index;comment:当前灰度提示词版本ID"`
	CreatedBy        uint       `json:"createdBy" gorm:"column:created_by;index;not null;comment:创建人"`
	UpdatedBy        uint       `json:"updatedBy" gorm:"column:updated_by;comment:最后更新人"`
	ActivatedAt      time.Time  `json:"activatedAt" gorm:"column:activated_at;not null;comment:启用时间"`
	DisabledAt       *time.Time `json:"disabledAt" gorm:"column:disabled_at;comment:停用时间"`
}

func (Profile) TableName() string { return "annotation_agent_profiles" }

// Maintainer grants explicit prompt-version administration rights.
type Maintainer struct {
	global.GVA_MODEL
	TenantID  uint `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID uint `json:"profileID" gorm:"column:profile_id;uniqueIndex:idx_annotation_maintainer_profile_user;index;not null;comment:批注式智能体配置ID"`
	UserID    uint `json:"userID" gorm:"column:user_id;uniqueIndex:idx_annotation_maintainer_profile_user;index;not null;comment:提示词版本维护者ID"`
	CreatedBy uint `json:"createdBy" gorm:"column:created_by;not null;comment:指定人"`
}

func (Maintainer) TableName() string { return "annotation_agent_maintainers" }
