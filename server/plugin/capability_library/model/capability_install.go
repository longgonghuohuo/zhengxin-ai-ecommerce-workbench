package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// CapabilityInstall 记录「能力资产 → 组织」的一次安装（自助拉取实例化的溯源）。
// agent 型产物记 agent_uuid，skill 型记 skill_id；同一资产同组织仅允许一条有效安装，
// 产物被删除后允许清掉旧记录重装（见 service 的存活校验）。
type CapabilityInstall struct {
	global.GVA_MODEL
	AssetID   *uint      `json:"assetID" gorm:"column:asset_id;index;comment:能力资产ID"`
	AssetUUID uuid.UUID  `json:"assetUUID" gorm:"column:asset_uuid;type:uuid;not null;uniqueIndex:idx_capability_install_org_asset;comment:能力资产UUID"`
	AssetType string     `json:"assetType" gorm:"column:asset_type;size:16;not null;comment:能力类型 agent/skill"`
	OrgID     *uint      `json:"orgID" gorm:"column:org_id;not null;uniqueIndex:idx_capability_install_org_asset;comment:安装目标组织ID"`
	AgentUUID *uuid.UUID `json:"agentUUID" gorm:"column:agent_uuid;type:uuid;index;comment:安装产物Agent UUID(agent型)"`
	SkillID   *uint      `json:"skillID" gorm:"column:skill_id;index;comment:安装产物技能ID(skill型)"`
	CreatedBy uint       `json:"createdBy" gorm:"column:created_by;comment:安装者"`
}

// TableName capability_library_installs
func (CapabilityInstall) TableName() string {
	return "capability_library_installs"
}
