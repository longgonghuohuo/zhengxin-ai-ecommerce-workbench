package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// Member maps one organization-owned analysis role to a native agent.
type Member struct {
	global.GVA_MODEL
	ProjectID *uint  `json:"projectID" gorm:"uniqueIndex:idx_operations_member_project_key;comment:所属原生项目"`
	OrgID     *uint  `json:"orgID" gorm:"not null;uniqueIndex:idx_operations_member_project_key;comment:所属组织"`
	MemberKey string `json:"memberKey" gorm:"size:32;not null;uniqueIndex:idx_operations_member_project_key;comment:固定分析角色"`
	AgentID   *uint  `json:"agentID" gorm:"not null;uniqueIndex;comment:关联原生智能体ID"`
}

func (Member) TableName() string { return "operations_analysis_members" }
