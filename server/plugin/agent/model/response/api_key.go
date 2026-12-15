package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

// CreateApiKeyResponse 创建API密钥响应
type CreateApiKeyResponse struct {
	ID            uint      `json:"id"`
	Name          string    `json:"name"`
	Key           string    `json:"key"` // 只在创建时返回完整密钥
	Description   string    `json:"description"`
	AllowedAgents []string  `json:"allowedAgents"`
	IsActive      bool      `json:"isActive"`
	CreatedAt     time.Time `json:"createdAt"`
}

// ApiKeyResponse API密钥响应（不包含完整密钥）
type ApiKeyResponse struct {
	ID            uint       `json:"id"`
	Name          string     `json:"name"`
	KeyPreview    string     `json:"keyPreview"` // 只显示前缀，如 "nuwa-****...****1234"
	Description   string     `json:"description"`
	AllowedAgents []string   `json:"allowedAgents"`
	IsActive      bool       `json:"isActive"`
	LastUsedAt    *time.Time `json:"lastUsedAt"`
	UsageCount    int64      `json:"usageCount"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// GetApiKeysResponse 获取API密钥列表响应
type GetApiKeysResponse struct {
	List     []ApiKeyResponse `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// ToApiKeyResponse 转换为API密钥响应
func ToApiKeyResponse(apiKey model.AgentApiKey) ApiKeyResponse {
	keyPreview := ""
	if len(apiKey.Key) > 10 {
		keyPreview = apiKey.Key[:9] + "****...****" + apiKey.Key[len(apiKey.Key)-4:]
	} else {
		keyPreview = "nuwa-****"
	}

	// 解析允许的Agent列表
	allowedAgents, _ := apiKey.GetAllowedAgentUUIDs()
	allowedAgentStrs := make([]string, len(allowedAgents))
	for i, uuid := range allowedAgents {
		allowedAgentStrs[i] = uuid.String()
	}

	return ApiKeyResponse{
		ID:            apiKey.ID,
		Name:          apiKey.Name,
		KeyPreview:    keyPreview,
		Description:   apiKey.Description,
		AllowedAgents: allowedAgentStrs,
		IsActive:      apiKey.IsActive,
		LastUsedAt:    apiKey.LastUsedAt,
		UsageCount:    apiKey.UsageCount,
		CreatedAt:     apiKey.CreatedAt,
		UpdatedAt:     apiKey.UpdatedAt,
	}
}

// ToCreateApiKeyResponse 转换为创建API密钥响应
func ToCreateApiKeyResponse(apiKey model.AgentApiKey) CreateApiKeyResponse {
	// 解析允许的Agent列表
	allowedAgents, _ := apiKey.GetAllowedAgentUUIDs()
	allowedAgentStrs := make([]string, len(allowedAgents))
	for i, uuid := range allowedAgents {
		allowedAgentStrs[i] = uuid.String()
	}

	return CreateApiKeyResponse{
		ID:            apiKey.ID,
		Name:          apiKey.Name,
		Key:           apiKey.Key, // 创建时返回完整密钥
		Description:   apiKey.Description,
		AllowedAgents: allowedAgentStrs,
		IsActive:      apiKey.IsActive,
		CreatedAt:     apiKey.CreatedAt,
	}
}
