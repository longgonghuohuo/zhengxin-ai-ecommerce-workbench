package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentWecomBot 智能体/项目 ↔ 企业微信自建应用机器人 的绑定
//
// 一条绑定 = 一个企微自建应用。存放该应用的 CorpID/AgentID/Secret + 回调 Token/EncodingAESKey
// + 唯一回调令牌（拼成专属回调 URL：…/agent/wecom/callback?bot=<CallbackToken>），
// 以及它对接的目标（某个 agent 或某个 project）。复用 PowerWeChat SDK 收发消息。
//
// 复用与飞书相同的 TargetType 取值常量（FeishuBotTargetAgent/Project）。
type AgentWecomBot struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(128);comment:机器人名称(备注用);"`

	// 企微自建应用凭证（在企业微信管理后台「应用管理」获取）
	CorpID         string `json:"corpID" gorm:"column:corp_id;type:varchar(128);index;comment:企业 CorpID;"`
	AgentID        int    `json:"agentID" gorm:"column:agent_id;comment:应用 AgentID;"`
	Secret         string `json:"secret" gorm:"column:secret;type:varchar(255);comment:应用 Secret;"`
	Token          string `json:"token" gorm:"column:token;type:varchar(255);comment:接收消息 Token;"`
	EncodingAESKey string `json:"encodingAESKey" gorm:"column:encoding_aes_key;type:varchar(255);comment:接收消息 EncodingAESKey;"`

	// 专属回调令牌：每个 bot 一个，拼成「接收消息」回调 URL 的 ?bot= 参数。
	CallbackToken string `json:"callbackToken" gorm:"column:callback_token;type:varchar(64);uniqueIndex;comment:专属回调令牌(?bot=);"`

	// 对接目标：agent | project（取值同飞书）
	TargetType string `json:"targetType" gorm:"column:target_type;type:varchar(16);index;comment:对接目标类型(agent/project);"`
	TargetUUID string `json:"targetUUID" gorm:"column:target_uuid;type:varchar(64);index;comment:对接目标 UUID;"`

	Enabled     bool       `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用;"`
	CreatedBy   *uint      `json:"createdBy" gorm:"column:created_by;comment:创建者;"`
	LastEventAt *time.Time `json:"lastEventAt" gorm:"column:last_event_at;comment:最近一次收到消息时间;"`
}

func (AgentWecomBot) TableName() string {
	return "agent_wecom_bots"
}
