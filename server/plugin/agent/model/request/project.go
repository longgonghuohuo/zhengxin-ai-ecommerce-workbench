package request

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// CreateProject 创建项目请求
type CreateProject struct {
	Name            string  `json:"name" form:"name"`
	Description     *string `json:"description" form:"description"`
	Icon            *string `json:"icon" form:"icon"`
	Instructions    *string `json:"instructions" form:"instructions"`
	VisibilityScope string  `json:"visibilityScope" form:"visibilityScope"` // private | organization
	KbIDs           []uint  `json:"kbIDs" form:"kbIDs"`
	// MemberAgentUUIDs 团队专家 agent UUID 列表，可为空
	MemberAgentUUIDs []string `json:"memberAgentUUIDs" form:"memberAgentUUIDs"`
	// LeaderSystemPrompt 项目组长提示词，可空
	LeaderSystemPrompt *string `json:"leaderSystemPrompt" form:"leaderSystemPrompt"`
	// LeaderLLMID 项目组长 LLM，可空
	LeaderLLMID *uint `json:"leaderLLMID" form:"leaderLLMID"`
}

// UpdateProject 更新项目请求
type UpdateProject struct {
	UUID            string  `json:"uuid" form:"uuid"`
	Name            *string `json:"name" form:"name"`
	Description     *string `json:"description" form:"description"`
	Icon            *string `json:"icon" form:"icon"`
	Instructions    *string `json:"instructions" form:"instructions"`
	VisibilityScope *string `json:"visibilityScope" form:"visibilityScope"`
	Status          *int    `json:"status" form:"status"`
	IsPinned        *bool   `json:"isPinned" form:"isPinned"` // nil 表示不更新置顶
	KbIDs           *[]uint `json:"kbIDs" form:"kbIDs"`        // nil 表示不更新关联
	// MemberAgentUUIDs 团队专家 agent UUID 列表；nil 表示不更新，空数组表示清空
	MemberAgentUUIDs *[]string `json:"memberAgentUUIDs" form:"memberAgentUUIDs"`
	// LeaderSystemPrompt 项目组长提示词；nil 表示不更新
	LeaderSystemPrompt *string `json:"leaderSystemPrompt" form:"leaderSystemPrompt"`
	// LeaderLLMID 项目组长 LLM；nil 表示不更新
	LeaderLLMID *uint `json:"leaderLLMID" form:"leaderLLMID"`
}

// ProjectSearch 项目分页查询请求
type ProjectSearch struct {
	Name string `json:"name" form:"name"`
	// Status nil=默认(只看正常,排除归档)；传 2 看归档
	Status *int `json:"status" form:"status"`
	request.PageInfo
}

// CreateProjectMemory 创建项目记忆请求
type CreateProjectMemory struct {
	ProjectID uint    `json:"projectID" form:"projectID"`
	Title     *string `json:"title" form:"title"`
	Content   string  `json:"content" form:"content"`
}

// UpdateProjectMemory 更新项目记忆请求
type UpdateProjectMemory struct {
	ID      uint    `json:"ID" form:"ID"`
	Title   *string `json:"title" form:"title"`
	Content *string `json:"content" form:"content"`
}

// ProjectMemorySearch 项目记忆分页查询请求
type ProjectMemorySearch struct {
	ProjectID uint `json:"projectID" form:"projectID"`
	request.PageInfo
}

// RewriteProjectMemory 用快速模型按自然语言指令改写/补充项目记忆（对齐 Claude）
type RewriteProjectMemory struct {
	ProjectID   uint   `json:"projectID" form:"projectID" binding:"required"`
	Instruction string `json:"instruction" form:"instruction" binding:"required"`
}

// ProjectSessionSearch 项目会话分页查询请求
type ProjectSessionSearch struct {
	ProjectID uint `json:"projectID" form:"projectID"`
	request.PageInfo
}

// ProjectMemoryDelete 删除项目记忆请求
type ProjectMemoryDelete struct {
	ID uint `json:"ID" form:"ID"`
}
