package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	PromptVersionStatusDraft   = "draft"
	PromptVersionStatusGray    = "gray"
	PromptVersionStatusStable  = "stable"
	PromptVersionStatusRetired = "retired"
)

// PromptVersion stores one immutable-after-gray system prompt revision.
type PromptVersion struct {
	global.GVA_MODEL
	TenantID        uint       `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID       uint       `json:"profileID" gorm:"column:profile_id;uniqueIndex:idx_annotation_prompt_version_no;index;not null;comment:批注式智能体配置ID"`
	VersionNo       int        `json:"versionNo" gorm:"column:version_no;uniqueIndex:idx_annotation_prompt_version_no;not null;comment:提示词版本号"`
	ParentVersionID *uint      `json:"parentVersionID" gorm:"column:parent_version_id;index;comment:来源提示词版本ID"`
	PromptContent   string     `json:"promptContent" gorm:"column:prompt_content;type:text;not null;comment:真实系统提示词正文"`
	Status          string     `json:"status" gorm:"column:status;type:varchar(24);index;not null;comment:draft/gray/stable/retired"`
	ChangeReason    string     `json:"changeReason" gorm:"column:change_reason;type:text;comment:人工修改原因"`
	CreatedBy       uint       `json:"createdBy" gorm:"column:created_by;index;not null;comment:创建人"`
	UpdatedBy       uint       `json:"updatedBy" gorm:"column:updated_by;comment:最后更新人"`
	FrozenAt        *time.Time `json:"frozenAt" gorm:"column:frozen_at;comment:开始冻结时间"`
	PublishedAt     *time.Time `json:"publishedAt" gorm:"column:published_at;comment:正式发布时间"`
	RetiredAt       *time.Time `json:"retiredAt" gorm:"column:retired_at;comment:停用时间"`
}

func (PromptVersion) TableName() string { return "annotation_agent_prompt_versions" }

// GrayAssignment assigns one explicitly authorized employee to the current gray version.
type GrayAssignment struct {
	global.GVA_MODEL
	TenantID  uint `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID uint `json:"profileID" gorm:"column:profile_id;uniqueIndex:idx_annotation_gray_profile_user;index;not null;comment:批注式智能体配置ID"`
	VersionID uint `json:"versionID" gorm:"column:version_id;index;not null;comment:灰度提示词版本ID"`
	OrgNodeID uint `json:"orgNodeID" gorm:"column:org_node_id;index;not null;comment:员工所属组织节点"`
	UserID    uint `json:"userID" gorm:"column:user_id;uniqueIndex:idx_annotation_gray_profile_user;index;not null;comment:灰度员工ID"`
	CreatedBy uint `json:"createdBy" gorm:"column:created_by;not null;comment:设置人"`
}

func (GrayAssignment) TableName() string { return "annotation_agent_gray_assignments" }

// VersionEvent is an append-only audit record for prompt version state changes.
type VersionEvent struct {
	global.GVA_MODEL
	TenantID      uint           `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID     uint           `json:"profileID" gorm:"column:profile_id;index;not null;comment:批注式智能体配置ID"`
	VersionID     uint           `json:"versionID" gorm:"column:version_id;index;not null;comment:发生变化的提示词版本ID"`
	Action        string         `json:"action" gorm:"column:action;type:varchar(32);index;not null;comment:版本动作"`
	Reason        string         `json:"reason" gorm:"column:reason;type:text;comment:操作原因"`
	OperatorID    uint           `json:"operatorID" gorm:"column:operator_id;index;not null;comment:操作人"`
	FromVersionID *uint          `json:"fromVersionID" gorm:"column:from_version_id;comment:原版本ID"`
	ToVersionID   *uint          `json:"toVersionID" gorm:"column:to_version_id;comment:目标版本ID"`
	ScopeSnapshot datatypes.JSON `json:"scopeSnapshot" gorm:"column:scope_snapshot;type:jsonb;comment:非敏感作用范围快照" swaggertype:"object"`
}

func (VersionEvent) TableName() string { return "annotation_agent_version_events" }

const (
	PromptVersionActionCreate      = "create"
	PromptVersionActionUpdateDraft = "update_draft"
	PromptVersionActionStartGray   = "start_gray"
	PromptVersionActionPublish     = "publish"
	PromptVersionActionRetire      = "retire"
	PromptVersionActionStopGray    = "stop_gray"
	PromptVersionActionRollback    = "rollback"
)
