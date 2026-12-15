package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	SessionVisibilityPrivate      = "private"
	SessionVisibilityAgentMembers = "agent_members"
)

// SessionBinding locks one conversation to one prompt version forever.
type SessionBinding struct {
	SessionID           uuid.UUID  `json:"sessionID" gorm:"column:session_id;type:uuid;primaryKey;comment:会话ID,唯一且不可变"`
	TenantID            uint       `json:"tenantID" gorm:"column:tenant_id;index;not null;comment:企业租户ID"`
	ProfileID           uint       `json:"profileID" gorm:"column:profile_id;index;not null;comment:批注式智能体配置ID"`
	VersionID           uint       `json:"versionID" gorm:"column:version_id;index;not null;comment:锁定的提示词版本ID"`
	UserID              uint       `json:"userID" gorm:"column:user_id;index;not null;comment:会话创建人"`
	AgentUUID           uuid.UUID  `json:"agentUUID" gorm:"column:agent_uuid;type:uuid;index;not null;comment:托管智能体UUID"`
	BoundAt             time.Time  `json:"boundAt" gorm:"column:bound_at;not null;comment:版本绑定时间"`
	VisibilityScope     string     `json:"visibilityScope" gorm:"column:visibility_scope;type:varchar(24);not null;default:'private';comment:private/agent_members"`
	VisibilityUpdatedAt *time.Time `json:"visibilityUpdatedAt" gorm:"column:visibility_updated_at;comment:会话可见性最后更新时间"`
	VisibilityUpdatedBy uint       `json:"visibilityUpdatedBy" gorm:"column:visibility_updated_by;comment:会话可见性最后更新人"`
}

func (SessionBinding) TableName() string { return "annotation_agent_session_bindings" }
