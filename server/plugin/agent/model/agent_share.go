package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 访问类型
const (
	ShareAccessPublic   = "public"   // 任何拿到链接的人都能用
	ShareAccessPassword = "password" // 需要口令
)

// AgentShare 智能体对外发布凭证。
// 与 AgentSessionShare（分享某条已结束的会话记录）不同：本表是「把整个智能体对外发布，
// 让免登录外部用户直接对话」的访问凭证，承载独立 token + 访问控制（公开/口令/有效期/调用次数上限）。
type AgentShare struct {
	global.GVA_MODEL
	AgentUUID  uuid.UUID  `json:"agentUUID" form:"agentUUID" gorm:"column:agent_uuid;type:uuid;index;comment:目标AgentUUID;"`
	Token      string     `json:"token" form:"token" gorm:"column:token;type:varchar(64);uniqueIndex;comment:分享令牌(对外URL用);"`
	Name       string     `json:"name" form:"name" gorm:"column:name;type:varchar(191);comment:分享名称/备注;"`
	AccessType string     `json:"accessType" form:"accessType" gorm:"column:access_type;type:varchar(16);default:'public';comment:访问类型 public/password;"`
	Password   string     `json:"-" gorm:"column:password;type:varchar(255);comment:访问口令(bcrypt哈希，不下发前端);"`
	ExpiresAt  *time.Time `json:"expiresAt" form:"expiresAt" gorm:"column:expires_at;comment:有效期(空=永久);"`
	CallLimit  *int       `json:"callLimit" form:"callLimit" gorm:"column:call_limit;comment:调用次数上限(空=不限);"`
	UsageCount int        `json:"usageCount" form:"usageCount" gorm:"column:usage_count;default:0;comment:已调用次数;"`
	Enabled    bool       `json:"enabled" form:"enabled" gorm:"column:enabled;default:true;comment:是否启用;"`
	RevokedAt  *time.Time `json:"revokedAt" form:"revokedAt" gorm:"column:revoked_at;comment:撤销时间;"`
	CreatedBy  uint       `json:"createdBy" form:"createdBy" gorm:"column:created_by;comment:创建者;"`
	OrgID      *uint      `json:"orgID" form:"orgID" gorm:"column:org_id;comment:组织ID;"`

	// 非持久化：是否设置了口令（供前端展示，避免泄露哈希）
	HasPassword bool `json:"hasPassword" gorm:"-"`
}

// TableName 对外发布凭证 AgentShare 自定义表名 agent_share
func (AgentShare) TableName() string {
	return "agent_share"
}

// RequirePassword 是否需要口令
func (s *AgentShare) RequirePassword() bool {
	return s.AccessType == ShareAccessPassword && s.Password != ""
}

// IsRevoked 是否已撤销/停用
func (s *AgentShare) IsRevoked() bool {
	return !s.Enabled || s.RevokedAt != nil
}

// IsExpired 是否已过期
func (s *AgentShare) IsExpired() bool {
	return s.ExpiresAt != nil && s.ExpiresAt.Before(time.Now())
}

// ReachedLimit 是否已达到调用次数上限
func (s *AgentShare) ReachedLimit() bool {
	return s.CallLimit != nil && *s.CallLimit > 0 && s.UsageCount >= *s.CallLimit
}
