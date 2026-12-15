package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

// AgentShareItem 对外发布凭证（管理端展示）
type AgentShareItem struct {
	ID          uint   `json:"id"`
	AgentUUID   string `json:"agentUUID"`
	Token       string `json:"token"`
	ShareURL    string `json:"shareURL"`    // 完整对外对话链接
	EmbedCode   string `json:"embedCode"`   // iframe 嵌入代码
	Name        string `json:"name"`
	AccessType  string `json:"accessType"`  // public / password
	HasPassword bool   `json:"hasPassword"` // 是否设置了口令（不下发明文/哈希）
	ExpiresAt   string `json:"expiresAt,omitempty"`
	CallLimit   *int   `json:"callLimit"`   // nil=不限
	UsageCount  int    `json:"usageCount"`  // 已调用次数
	Enabled     bool   `json:"enabled"`
	Status      string `json:"status"` // active / disabled / expired / exhausted
	RevokedAt   string `json:"revokedAt,omitempty"`
	CreatedBy   uint   `json:"createdBy"`
	CreatedAt   string `json:"createdAt"`
}

// PublicAgentInfoResponse 公开 Agent 信息（含访问控制提示）
type PublicAgentInfoResponse struct {
	UUID            string      `json:"uuid"`   // 始终返回 Agent UUID（前端聊天用）
	ShareCode       string      `json:"shareCode"` // 回显本次访问凭证（token 或 uuid）
	Name            string      `json:"name"`
	Avatar          string      `json:"avatar"`
	LLM             any         `json:"llm"`
	RequiresPassword bool       `json:"requiresPassword"` // true=前端需先弹口令门
	Unlocked        bool        `json:"unlocked"`         // 本次请求是否已通过访问校验（口令正确/无需口令）
	// Variables 开场变量定义：公开页新会话前展示开场填写表单
	Variables []model.AgentVariable `json:"variables,omitempty"`
}
