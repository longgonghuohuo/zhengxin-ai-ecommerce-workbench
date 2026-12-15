package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 岗位工作模板条目的载体类型。
const (
	CapabilityTypeAgent     = "agent"     // 绑定智能体：今日有会话即完成
	CapabilityTypeSkill     = "skill"     // 绑定 Skill：无法自动判断完成态
	CapabilityTypeTool      = "tool"      // 绑定页面工具（menuName）：无法自动判断完成态
	CapabilityTypeScheduled = "scheduled" // 绑定定时任务（按名称关键词匹配）：今日已运行即完成
)

// WorkspaceRoleTask 岗位工作模板：每个角色预置的日常事项，绑定一个可执行载体。
// 完成态不落库，由 service 按真实数据（会话 / 定时任务）实时推导。
type WorkspaceRoleTask struct {
	global.GVA_MODEL
	AuthorityID    uint       `json:"authorityId" gorm:"column:authority_id;not null;index;comment:角色ID(sys_authorities.authority_id)"`
	Title          string     `json:"title" gorm:"column:title;size:120;not null;comment:事项标题"`
	Description    string     `json:"description" gorm:"column:description;size:500;comment:一句话说明"`
	CapabilityType string     `json:"capabilityType" gorm:"column:capability_type;size:16;not null;index;comment:载体类型 agent/skill/tool/scheduled"`
	AgentUUID      *uuid.UUID `json:"agentUUID" gorm:"column:agent_uuid;type:uuid;comment:绑定智能体 UUID"`
	SkillID        *uint      `json:"skillID" gorm:"column:skill_id;comment:绑定 Skill ID(agent_skills.ID)"`
	MenuName       string     `json:"menuName" gorm:"column:menu_name;size:100;comment:绑定页面工具菜单名"`
	TaskKeyword    string     `json:"taskKeyword" gorm:"column:task_keyword;size:100;comment:定时任务名称关键词"`
	SortOrder      int        `json:"sortOrder" gorm:"column:sort_order;default:0;comment:排序"`
	Enabled        bool       `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用"`
	CreatedBy      uint       `json:"createdBy" gorm:"column:created_by;comment:创建人"`
	UpdatedBy      uint       `json:"updatedBy" gorm:"column:updated_by;comment:更新人"`
}

func (WorkspaceRoleTask) TableName() string {
	return "enterprise_workspace_role_tasks"
}
