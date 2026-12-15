package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentApiKey represents an API key for the agent plugin
type AgentApiKey struct {
	global.GVA_MODEL
	Name          string     `json:"name" gorm:"column:name;comment:密钥名称"`
	Key           string     `json:"key" gorm:"column:key;type:varchar(255);uniqueIndex;comment:API密钥"`
	Description   string     `json:"description" gorm:"column:description;comment:密钥描述"`
	TenantID      uint       `json:"tenantID" gorm:"column:tenant_id;not null;index;comment:企业租户ID"`
	OrgID         uint       `json:"orgID" gorm:"column:org_id;not null;index;comment:创建时组织节点ID"`
	CreatedBy     uint       `json:"createdBy" gorm:"column:created_by;not null;index;comment:创建者ID"`
	AllowedAgents string     `json:"allowedAgents" gorm:"column:allowed_agents;type:text;comment:允许访问的Agent UUID列表,逗号分隔"`
	IsActive      bool       `json:"isActive" gorm:"column:is_active;default:true;comment:是否启用"`
	LastUsedAt    *time.Time `json:"lastUsedAt" gorm:"column:last_used_at;comment:最后使用时间"`
	UsageCount    int64      `json:"usageCount" gorm:"column:usage_count;default:0;comment:使用次数"`
}

func (AgentApiKey) TableName() string {
	return "agent_api_keys"
}

// GetAllowedAgentUUIDs 获取允许访问的Agent UUID列表
func (a *AgentApiKey) GetAllowedAgentUUIDs() ([]uuid.UUID, error) {
	if a.AllowedAgents == "" {
		return []uuid.UUID{}, nil
	}

	var uuids []uuid.UUID
	agentStrs := strings.Split(a.AllowedAgents, ",")
	for _, agentStr := range agentStrs {
		agentStr = strings.TrimSpace(agentStr)
		if agentStr != "" {
			agentUUID, err := uuid.Parse(agentStr)
			if err != nil {
				return nil, err
			}
			uuids = append(uuids, agentUUID)
		}
	}
	return uuids, nil
}

// SetAllowedAgentUUIDs 设置允许访问的Agent UUID列表
func (a *AgentApiKey) SetAllowedAgentUUIDs(uuids []uuid.UUID) {
	var strs []string
	for _, u := range uuids {
		strs = append(strs, u.String())
	}
	a.AllowedAgents = strings.Join(strs, ",")
}
