package request

import (
	"time"

	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// CreateAgentShareRequest 创建对外发布凭证
type CreateAgentShareRequest struct {
	AgentUUID  string     `json:"agentUUID" form:"agentUUID" binding:"required"` // 目标Agent UUID
	Name       string     `json:"name" form:"name"`                              // 备注名（可空）
	AccessType string     `json:"accessType" form:"accessType"`                  // public / password，空=public
	Password   string     `json:"password" form:"password"`                      // accessType=password 时必填
	ExpiresAt  *time.Time `json:"expiresAt" form:"expiresAt"`                    // 有效期，空=永久
	CallLimit  *int       `json:"callLimit" form:"callLimit"`                    // 调用次数上限，空/0=不限
}

// UpdateAgentShareRequest 更新对外发布凭证（指针=不更新）
type UpdateAgentShareRequest struct {
	ID         uint       `json:"id" form:"id" binding:"required"`
	Name       *string    `json:"name" form:"name"`
	AccessType *string    `json:"accessType" form:"accessType"`
	Password   *string    `json:"password" form:"password"` // 空字符串=清除口令；非空=重设口令
	ExpiresAt  *time.Time `json:"expiresAt" form:"expiresAt"`
	ClearExpiresAt bool   `json:"clearExpiresAt" form:"clearExpiresAt"` // true=改为永久
	CallLimit  *int       `json:"callLimit" form:"callLimit"`
	ClearCallLimit bool   `json:"clearCallLimit" form:"clearCallLimit"` // true=改为不限
	Enabled    *bool      `json:"enabled" form:"enabled"`
}

// AgentShareSearch 凭证列表查询（按 agent）
type AgentShareSearch struct {
	AgentUUID string `json:"agentUUID" form:"agentUUID" binding:"required"`
	commonRequest.PageInfo
}

// AgentShareIDRequest 单个凭证操作
type AgentShareIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// VerifyShareAccessRequest 校验对外访问（口令门用）
type VerifyShareAccessRequest struct {
	ShareCode string `json:"shareCode" form:"shareCode" binding:"required"` // 分享 token（或兼容旧的 Agent UUID）
	Password  string `json:"password" form:"password"`
}
