package request

// WorkspaceRoleTaskSearch 按角色列模板（管理员用）。
type WorkspaceRoleTaskSearch struct {
	AuthorityID uint `json:"authorityId" form:"authorityId"` // 0 = 全部角色
}

// WorkspaceRoleTaskInput 新建 / 更新共用的字段。
type WorkspaceRoleTaskInput struct {
	AuthorityID    uint   `json:"authorityId" binding:"required"`
	Title          string `json:"title" binding:"required,max=120"`
	Description    string `json:"description" binding:"max=500"`
	CapabilityType string `json:"capabilityType" binding:"required,oneof=agent skill tool scheduled"`
	AgentUUID      string `json:"agentUUID"`
	SkillID        *uint  `json:"skillID"`
	MenuName       string `json:"menuName" binding:"max=100"`
	TaskKeyword    string `json:"taskKeyword" binding:"max=100"`
	SortOrder      int    `json:"sortOrder"`
	Enabled        *bool  `json:"enabled"`
}

// CreateWorkspaceRoleTaskRequest 新建模板。
type CreateWorkspaceRoleTaskRequest struct {
	WorkspaceRoleTaskInput
}

// UpdateWorkspaceRoleTaskRequest 更新模板。
type UpdateWorkspaceRoleTaskRequest struct {
	ID uint `json:"ID" binding:"required"`
	WorkspaceRoleTaskInput
}

// DeleteWorkspaceRoleTaskRequest 删除模板（query）。
type DeleteWorkspaceRoleTaskRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
