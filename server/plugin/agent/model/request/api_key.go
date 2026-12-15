package request

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// CreateApiKeyRequest 创建API密钥请求
type CreateApiKeyRequest struct {
	Name          string      `json:"name" binding:"required" example:"my-api-key"`
	Description   string      `json:"description" example:"用于测试的API密钥"`
	AllowedAgents []uuid.UUID `json:"allowedAgents" binding:"required" example:"[\"f8b9d3a0-6c7e-4a5b-8d9c-1e2f3a4b5c6d\"]"`
}

// UpdateApiKeyRequest 更新API密钥请求
type UpdateApiKeyRequest struct {
	ID          uint   `json:"id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IsActive    bool   `json:"isActive"`
}

// GetApiKeysRequest 获取API密钥列表请求
type GetApiKeysRequest struct {
	request.PageInfo
	Name                  string      `json:"name" form:"name"`
	IsActive              *bool       `json:"isActive" form:"isActive"`
	VisibleAgentUUIDs     []uuid.UUID `json:"-" form:"-"`
	RestrictVisibleAgents bool        `json:"-" form:"-"`
}

// DeleteApiKeyRequest 删除API密钥请求
type DeleteApiKeyRequest struct {
	ID uint `json:"id" binding:"required"`
}
