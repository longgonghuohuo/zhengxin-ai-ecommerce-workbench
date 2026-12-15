package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentMemberGrant 助理成员白名单（组织内二次收窄）：
// 某助理在某组织节点存在任何白名单记录时，该节点内该助理仅对白名单成员可见；
// 无记录 = 默认节点全员可见。自建者恒可见、非 SELF 层级管理者不受收窄。
// 由该节点管理员(is_admin)或超管设置（CanManageMemberPoints 同款闸门）。
type AgentMemberGrant struct {
	global.GVA_MODEL
	OrgNodeID uint      `json:"orgNodeID" gorm:"column:org_node_id;uniqueIndex:idx_agent_member_grant;index;not null;comment:组织节点ID(收窄按登录节点判断,不级联);"`
	UserID    uint      `json:"userID" gorm:"column:user_id;uniqueIndex:idx_agent_member_grant;not null;comment:白名单成员用户ID;"`
	AgentUUID uuid.UUID `json:"agentUuid" gorm:"column:agent_uuid;type:uuid;uniqueIndex:idx_agent_member_grant;not null;comment:被收窄的助理UUID;"`
	CreatedBy uint      `json:"createdBy" gorm:"column:created_by;comment:设置人;"`
}

// TableName 助理成员白名单表 agent_member_grant
func (AgentMemberGrant) TableName() string {
	return "agent_member_grant"
}
