package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentOrgGrant 助理组织分配：把某个助理定向分配给某组织节点（级联：该节点整棵子树可见）。
// 分配只授予「可见可用」，不授予编辑权（编辑仍走 CanManageOwnedResource）。
// 与 visibility_scope 正交：private/organization 助理可另行 grant 给其它组织；platform 助理无需 grant。
type AgentOrgGrant struct {
	global.GVA_MODEL
	AgentUUID uuid.UUID `json:"agentUuid" gorm:"column:agent_uuid;type:uuid;uniqueIndex:idx_agent_org_grant;not null;comment:被分配的助理UUID;"`
	OrgID     uint      `json:"orgID" gorm:"column:org_id;uniqueIndex:idx_agent_org_grant;index;not null;comment:获配组织节点ID(级联子树可见);"`
	CreatedBy uint      `json:"createdBy" gorm:"column:created_by;comment:分配人;"`
}

// TableName 助理组织分配表 agent_org_grant
func (AgentOrgGrant) TableName() string {
	return "agent_org_grant"
}
