package response

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

// WecomBotResponse 企微机器人绑定对外视图（密钥脱敏）。
type WecomBotResponse struct {
	ID                uint       `json:"ID"`
	Name              string     `json:"name"`
	CorpID            string     `json:"corpID"`
	AgentID           int        `json:"agentID"`
	HasSecret         bool       `json:"hasSecret"`
	HasToken          bool       `json:"hasToken"`
	HasEncodingAESKey bool       `json:"hasEncodingAESKey"`
	CallbackToken     string     `json:"callbackToken"`
	CallbackPath      string     `json:"callbackPath"` // /agent/wecom/callback?bot=<token>
	TargetType        string     `json:"targetType"`
	TargetUUID        string     `json:"targetUUID"`
	Enabled           bool       `json:"enabled"`
	LastEventAt       *time.Time `json:"lastEventAt"`
	CreatedAt         time.Time  `json:"createdAt"`
}

func NewWecomBotResponse(b *model.AgentWecomBot) WecomBotResponse {
	return WecomBotResponse{
		ID:                b.ID,
		Name:              b.Name,
		CorpID:            b.CorpID,
		AgentID:           b.AgentID,
		HasSecret:         b.Secret != "",
		HasToken:          b.Token != "",
		HasEncodingAESKey: b.EncodingAESKey != "",
		CallbackToken:     b.CallbackToken,
		CallbackPath:      "/agent/wecom/callback?bot=" + b.CallbackToken,
		TargetType:        b.TargetType,
		TargetUUID:        b.TargetUUID,
		Enabled:           b.Enabled,
		LastEventAt:       b.LastEventAt,
		CreatedAt:         b.CreatedAt,
	}
}
