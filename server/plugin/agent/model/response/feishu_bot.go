package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

// FeishuBotResponse 飞书机器人绑定的对外视图：密钥类字段不回明文，只回「是否已配置」。
type FeishuBotResponse struct {
	ID                   uint       `json:"ID"`
	Name                 string     `json:"name"`
	AppID                string     `json:"appID"`
	HasAppSecret         bool       `json:"hasAppSecret"`
	HasVerificationToken bool       `json:"hasVerificationToken"`
	HasEncryptKey        bool       `json:"hasEncryptKey"`
	CallbackToken        string     `json:"callbackToken"`
	CallbackPath         string     `json:"callbackPath"` // /agent/feishu/callback?bot=<token>，前端拼 origin
	TargetType           string     `json:"targetType"`
	TargetUUID           string     `json:"targetUUID"`
	Mode                 string     `json:"mode"`      // callback | websocket
	WSRunning            bool       `json:"wsRunning"` // 长连接模式下是否已建连运行中
	Enabled              bool       `json:"enabled"`
	LastEventAt          *time.Time `json:"lastEventAt"`
	CreatedAt            time.Time  `json:"createdAt"`
}

// NewFeishuBotResponse 把模型转为对外视图（脱敏）。wsRunning 由 service 层探测后传入。
func NewFeishuBotResponse(b *model.AgentFeishuBot, wsRunning bool) FeishuBotResponse {
	return FeishuBotResponse{
		ID:                   b.ID,
		Name:                 b.Name,
		AppID:                b.AppID,
		HasAppSecret:         b.AppSecret != "",
		HasVerificationToken: b.VerificationToken != "",
		HasEncryptKey:        b.EncryptKey != "",
		CallbackToken:        b.CallbackToken,
		CallbackPath:         "/agent/feishu/callback?bot=" + b.CallbackToken,
		TargetType:           b.TargetType,
		TargetUUID:           b.TargetUUID,
		Mode:                 b.Mode,
		WSRunning:            wsRunning,
		Enabled:              b.Enabled,
		LastEventAt:          b.LastEventAt,
		CreatedAt:            b.CreatedAt,
	}
}
