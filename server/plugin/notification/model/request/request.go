package request

// CreateChannelRequest 创建渠道
//
// webhookUrl 与 recipients 二选一：webhook 类(feishu/wecom)用 webhookUrl；
// email 类用 recipients(逗号分隔)。Service 层按 type 校验，故均不强制 required。
type CreateChannelRequest struct {
	Name       string `json:"name" binding:"required"`
	Type       string `json:"type" binding:"required"` // feishu / wecom / email
	WebhookURL string `json:"webhookUrl"`              // webhook 类必填
	Recipients string `json:"recipients"`              // email 类必填(逗号分隔)
	Secret     string `json:"secret"`
	Enabled    *bool  `json:"enabled"` // 不传默认 true
	Remark     string `json:"remark"`
}

// UpdateChannelRequest 更新渠道
type UpdateChannelRequest struct {
	ID         uint   `json:"id" binding:"required"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	WebhookURL string `json:"webhookUrl"`
	Recipients string `json:"recipients"`
	Secret     string `json:"secret"`
	Enabled    *bool  `json:"enabled"`
	Remark     string `json:"remark"`
}

// ListLogsRequest 分页查询通知记录
type ListLogsRequest struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"pageSize" form:"pageSize"`
}

// IDRequest 通用 ID 入参
type IDRequest struct {
	ID uint `json:"id" binding:"required"`
}

// ToggleChannelRequest 启停渠道
type ToggleChannelRequest struct {
	ID      uint `json:"id" binding:"required"`
	Enabled bool `json:"enabled"`
}

// SendNotificationRequest 手动发送一条通知（调试用）
type SendNotificationRequest struct {
	Title          string `json:"title" binding:"required"`
	Content        string `json:"content"`
	Level          string `json:"level"` // info / warning / error，空默认 info
	DedupKey       string `json:"dedupKey"`
	DedupWindowSec int    `json:"dedupWindowSec"`
}
