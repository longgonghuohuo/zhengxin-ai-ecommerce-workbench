package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

type SessionAuditItem struct {
	SessionID    string `json:"sessionID"`
	Title        string `json:"title"`
	AgentUUID    string `json:"agentUUID"`
	AgentName    string `json:"agentName"`
	AgentAvatar  string `json:"agentAvatar"`
	CreatedBy    *uint  `json:"createdBy"`
	CreatorName  string `json:"creatorName"`
	OrgID        *uint  `json:"orgID"`
	MessageCount int64  `json:"messageCount"`
	ShareCount   int64  `json:"shareCount"`
	IsPinned     bool   `json:"isPinned"`
	IsDebug      bool   `json:"isDebug"`
	IsAnonymous  bool   `json:"isAnonymous"`
	EndUserID    string `json:"endUserID"` // 对外匿名访客标识
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type SessionAuditDetail struct {
	SessionID   string               `json:"sessionID"`
	Title       string               `json:"title"`
	AgentUUID   string               `json:"agentUUID"`
	AgentName   string               `json:"agentName"`
	AgentAvatar string               `json:"agentAvatar"`
	CreatedBy   *uint                `json:"createdBy"`
	CreatorName string               `json:"creatorName"`
	OrgID       *uint                `json:"orgID"`
	IsPinned    bool                 `json:"isPinned"`
	IsDebug     bool                 `json:"isDebug"`
	IsAnonymous bool                 `json:"isAnonymous"`
	EndUserID   string               `json:"endUserID"`
	CreatedAt   string               `json:"createdAt"`
	UpdatedAt   string               `json:"updatedAt"`
	Messages    []model.AgentMessage `json:"messages"`
	Shares      []SessionShareItem   `json:"shares"`
}

type SessionShareItem struct {
	ID           uint   `json:"id"`
	SessionID    string `json:"sessionID"`
	Title        string `json:"title"`
	AgentUUID    string `json:"agentUUID"`
	AgentName    string `json:"agentName"`
	AgentAvatar  string `json:"agentAvatar"`
	Token        string `json:"token"`
	ShareURL     string `json:"shareURL"`
	ShareType    string `json:"shareType"`
	CreatedBy    uint   `json:"createdBy"`
	CreatorName  string `json:"creatorName"`
	ViewCount    int64  `json:"viewCount"`
	CreatedAt    string `json:"createdAt"`
	ExpiresAt    string `json:"expiresAt,omitempty"`
	RevokedAt    string `json:"revokedAt,omitempty"`
	LastViewedAt string `json:"lastViewedAt,omitempty"`
}
