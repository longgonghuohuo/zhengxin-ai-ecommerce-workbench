package request

// CreateFeishuBotRequest 创建飞书机器人绑定
type CreateFeishuBotRequest struct {
	Name              string `json:"name"`
	AppID             string `json:"appID" binding:"required"`
	AppSecret         string `json:"appSecret" binding:"required"`
	VerificationToken string `json:"verificationToken"`
	EncryptKey        string `json:"encryptKey"`
	TargetType        string `json:"targetType" binding:"required"` // agent | project
	TargetUUID        string `json:"targetUUID" binding:"required"`
	Mode              string `json:"mode"` // callback(默认) | websocket
	Enabled           *bool  `json:"enabled"`
}

// UpdateFeishuBotRequest 更新飞书机器人绑定（密钥类字段留空表示不修改，保留原值）
type UpdateFeishuBotRequest struct {
	ID                uint   `json:"ID" binding:"required"`
	Name              string `json:"name"`
	AppID             string `json:"appID"`
	AppSecret         string `json:"appSecret"`
	VerificationToken string `json:"verificationToken"`
	EncryptKey        string `json:"encryptKey"`
	Mode              string `json:"mode"` // callback | websocket，留空不改
	Enabled           *bool  `json:"enabled"`
}

// ListFeishuBotRequest 按目标过滤绑定（供 agent/project 编辑页拉取自己的绑定）
type ListFeishuBotRequest struct {
	TargetType string `json:"targetType" form:"targetType"`
	TargetUUID string `json:"targetUUID" form:"targetUUID"`
}
