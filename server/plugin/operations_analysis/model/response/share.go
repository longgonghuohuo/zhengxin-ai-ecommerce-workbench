package response

import (
	"encoding/json"
	"time"
)

type ShareItem struct {
	ID        uint   `json:"id"`
	Scope     string `json:"scope"`
	Token     string `json:"token"`
	ShareURL  string `json:"shareURL"`
	ExpiresAt string `json:"expiresAt"`
	RevokedAt string `json:"revokedAt,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type ShareProjectPreview struct {
	Name              string `json:"name"`
	Description       string `json:"description"`
	MemberCount       int    `json:"memberCount"`
	ConversationCount int    `json:"conversationCount"`
}

type ShareMemberPreview struct {
	MemberKey   string `json:"memberKey"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ShareMessagePreview struct {
	Role      string          `json:"role"`
	AgentName string          `json:"agentName,omitempty"`
	Content   json.RawMessage `json:"content"`
	CreatedAt time.Time       `json:"createdAt"`
}

type ShareConversationPreview struct {
	MemberKey string                `json:"memberKey"`
	Title     string                `json:"title"`
	CreatedAt time.Time             `json:"createdAt"`
	Messages  []ShareMessagePreview `json:"messages"`
}

type SharePreview struct {
	IncludeConversations *bool                      `json:"includeConversations,omitempty"`
	Scope                string                     `json:"scope"`
	ExpiresAt            string                     `json:"expiresAt"`
	Project              ShareProjectPreview        `json:"project"`
	Members              []ShareMemberPreview       `json:"members"`
	Conversations        []ShareConversationPreview `json:"conversations"`
}

type ShareImportResult struct {
	ProjectID uint   `json:"projectID"`
	SessionID string `json:"sessionID,omitempty"`
	MemberKey string `json:"memberKey,omitempty"`
	Imported  bool   `json:"imported"`
}
