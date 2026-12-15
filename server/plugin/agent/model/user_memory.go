package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// UserMemory 用户全局记忆 结构体（类 Claude Memory）：每位用户一篇跨会话的私有记忆文档，
// 与 ProjectMemory（项目内共享上下文）互补——本表不区分项目，注入到该用户的所有对话。
type UserMemory struct {
	global.GVA_MODEL
	TenantID uint   `json:"-" form:"tenantID" gorm:"column:tenant_id;index;comment:企业租户ID;"`
	UserID   uint   `json:"-" form:"userID" gorm:"column:user_id;index;comment:用户ID;"`
	OrgID    uint   `json:"-" form:"orgID" gorm:"column:org_id;index;comment:最近使用的组织节点ID;"`
	Content  string `json:"content" form:"content" gorm:"column:content;comment:记忆内容;type:text;"`
	Source   string `json:"source" form:"source" gorm:"column:source;type:varchar(32);default:'manual';comment:来源(manual/auto);"`
	// Enabled 记忆开关：关闭后既不注入对话，也不再自动沉淀（对齐 Claude 的记忆开关）。
	Enabled *bool `json:"enabled" form:"enabled" gorm:"column:enabled;default:true;comment:是否启用记忆;"`
	// StaleAt 待全量重建标记：owner 删除会话后盖上（仅 source=auto 打标），后台规整器优先
	// 抛弃现有文档、用现存会话从零重建（删除传播），完成后清空。manual 手写记忆不打标。
	StaleAt *time.Time `json:"-" gorm:"column:stale_at;index;comment:记忆待全量重建标记时间;"`
	// UpdatedBySessionID 最近一次增量蒸馏的来源会话（全量重建写入时置空），便于排查某条记忆内容来源。
	UpdatedBySessionID *uuid.UUID `json:"-" gorm:"column:updated_by_session_id;type:uuid;comment:最近增量蒸馏来源会话;"`
	// Rebuilt 最近一次自动写入是否来自全量重建（增量蒸馏写入时翻回 false）。
	Rebuilt bool `json:"-" gorm:"column:rebuilt;default:false;comment:最近写入是否为全量重建;"`
}

// TableName 用户全局记忆 UserMemory自定义表名 agent_user_memory
func (UserMemory) TableName() string {
	return "agent_user_memory"
}
