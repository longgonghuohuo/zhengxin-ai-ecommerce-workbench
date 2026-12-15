package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateAgentTag 创建标签请求
type CreateAgentTag struct {
	Name        string `json:"name" form:"name" binding:"required"`
	Description string `json:"description" form:"description"`
}

// UpdateAgentTag 更新标签请求
type UpdateAgentTag struct {
	ID          uint   `json:"id" form:"id" binding:"required"`
	Name        string `json:"name" form:"name" binding:"required"`
	Description string `json:"description" form:"description"`
}

// AgentTagSearch 标签搜索请求
type AgentTagSearch struct {
	Name string `json:"name" form:"name"`
	request.PageInfo
}

// DeleteAgentTag 删除标签请求
type DeleteAgentTag struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// AgentTagIDs 标签ID列表（用于批量操作）
type AgentTagIDs struct {
	IDs []uint `json:"ids" form:"ids" binding:"required"`
}
