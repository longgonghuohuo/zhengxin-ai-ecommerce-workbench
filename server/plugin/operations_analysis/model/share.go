package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	ShareScopeProject      = "project"
	ShareScopeConversation = "conversation"
)

// Share stores an immutable, credential-free snapshot behind a random token.
type Share struct {
	global.GVA_MODEL
	Token           string         `json:"token" gorm:"column:token;type:varchar(64);uniqueIndex;not null;comment:分享令牌"`
	Scope           string         `json:"scope" gorm:"column:scope;type:varchar(16);index;not null;comment:分享范围"`
	SourceProjectID *uint          `json:"sourceProjectID" gorm:"column:source_project_id;index;comment:源项目"`
	SourceSessionID *uuid.UUID     `json:"sourceSessionID" gorm:"column:source_session_id;type:uuid;index;comment:源会话"`
	SourceOrgID     *uint          `json:"sourceOrgID" gorm:"column:source_org_id;index;not null;comment:源组织"`
	SourceTenantID  *uint          `json:"sourceTenantID" gorm:"column:source_tenant_id;index;not null;comment:源租户"`
	CreatedBy       uint           `json:"createdBy" gorm:"column:created_by;index;not null;comment:分享者"`
	Snapshot        datatypes.JSON `json:"-" gorm:"column:snapshot;type:jsonb;not null;comment:不可变分享快照"`
	ExpiresAt       *time.Time     `json:"expiresAt" gorm:"column:expires_at;index;comment:过期时间"`
	RevokedAt       *time.Time     `json:"revokedAt" gorm:"column:revoked_at;index;comment:撤销时间"`
	LastViewedAt    *time.Time     `json:"lastViewedAt" gorm:"column:last_viewed_at;comment:最后预览时间"`
	ViewCount       int64          `json:"viewCount" gorm:"column:view_count;default:0;comment:预览次数"`
}

func (Share) TableName() string { return "operations_analysis_shares" }

// ShareImport makes repeated imports by the same user and organization idempotent.
type ShareImport struct {
	global.GVA_MODEL
	ShareID         *uint `json:"shareID" gorm:"column:share_id;not null;uniqueIndex:idx_operations_share_import_target;comment:分享ID"`
	TargetTenantID  *uint `json:"targetTenantID" gorm:"column:target_tenant_id;not null;index;comment:目标租户"`
	TargetOrgID     *uint `json:"targetOrgID" gorm:"column:target_org_id;not null;uniqueIndex:idx_operations_share_import_target;comment:目标组织"`
	TargetUserID    uint  `json:"targetUserID" gorm:"column:target_user_id;not null;uniqueIndex:idx_operations_share_import_target;comment:目标用户"`
	TargetProjectID *uint `json:"targetProjectID" gorm:"column:target_project_id;not null;index;comment:导入后项目"`
}

func (ShareImport) TableName() string { return "operations_analysis_share_imports" }

type ShareSnapshot struct {
	IncludeConversations *bool                       `json:"includeConversations,omitempty"`
	Version              int                         `json:"version"`
	Scope                string                      `json:"scope"`
	Project              ShareSnapshotProject        `json:"project"`
	Members              []ShareSnapshotMember       `json:"members"`
	Conversations        []ShareSnapshotConversation `json:"conversations"`
}

type ShareSnapshotProject struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ShareSnapshotMember struct {
	MemberKey      string `json:"memberKey"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	SystemPrompt   string `json:"systemPrompt"`
	ModelID        *uint  `json:"modelID"`
	RequiresVision bool   `json:"requiresVision"`
}

type ShareSnapshotConversation struct {
	MemberKey string                 `json:"memberKey"`
	Title     string                 `json:"title"`
	CreatedAt time.Time              `json:"createdAt"`
	Messages  []ShareSnapshotMessage `json:"messages"`
}

type ShareSnapshotMessage struct {
	Role      string          `json:"role"`
	AgentName string          `json:"agentName,omitempty"`
	Content   json.RawMessage `json:"content"`
	CreatedAt time.Time       `json:"createdAt"`
}
