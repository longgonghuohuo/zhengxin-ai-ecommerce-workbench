package request

// CreateWecomBotRequest 创建企微机器人绑定
type CreateWecomBotRequest struct {
	Name           string `json:"name"`
	CorpID         string `json:"corpID" binding:"required"`
	AgentID        int    `json:"agentID" binding:"required"`
	Secret         string `json:"secret" binding:"required"`
	Token          string `json:"token"`
	EncodingAESKey string `json:"encodingAESKey"`
	TargetType     string `json:"targetType" binding:"required"` // agent | project
	TargetUUID     string `json:"targetUUID" binding:"required"`
	Enabled        *bool  `json:"enabled"`
}

// UpdateWecomBotRequest 更新企微机器人绑定（密钥类字段留空表示不修改）
type UpdateWecomBotRequest struct {
	ID             uint   `json:"ID" binding:"required"`
	Name           string `json:"name"`
	CorpID         string `json:"corpID"`
	AgentID        int    `json:"agentID"`
	Secret         string `json:"secret"`
	Token          string `json:"token"`
	EncodingAESKey string `json:"encodingAESKey"`
	Enabled        *bool  `json:"enabled"`
}

// ListWecomBotRequest 按目标过滤
type ListWecomBotRequest struct {
	TargetType string `json:"targetType" form:"targetType"`
	TargetUUID string `json:"targetUUID" form:"targetUUID"`
}
