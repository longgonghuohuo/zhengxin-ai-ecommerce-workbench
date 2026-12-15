package request

import (
	"time"

	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

type SessionAuditSearch struct {
	AgentUUID      *string    `json:"agentUUID" form:"agentUUID"`
	UserID         *uint      `json:"userID" form:"userID"`
	Keyword        string     `json:"keyword" form:"keyword"`
	Scope          string     `json:"scope" form:"scope"` // ""=全部 internal=内部登录 external=对外匿名
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	commonRequest.PageInfo
}

type SessionAuditDetailRequest struct {
	SessionID string `json:"sessionID" form:"sessionID" binding:"required"`
}

type SessionShareCreateRequest struct {
	SessionID     string `json:"sessionID" form:"sessionID" binding:"required"`
	ExpiresInDays *int   `json:"expiresInDays" form:"expiresInDays"`
	ShareType     string `json:"shareType" form:"shareType"`
}

type SessionShareSearch struct {
	SessionID *string `json:"sessionID" form:"sessionID"`
	AgentUUID *string `json:"agentUUID" form:"agentUUID"`
	Keyword   string  `json:"keyword" form:"keyword"`
	commonRequest.PageInfo
}

type SessionShareRevokeRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
