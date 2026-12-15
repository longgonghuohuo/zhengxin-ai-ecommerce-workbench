package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 绑定目标类型
const (
	FeishuBotTargetAgent   = "agent"   // 绑定到单个智能体（agent.uuid）
	FeishuBotTargetProject = "project" // 绑定到项目（project.uuid）
)

// 入站接入方式
const (
	FeishuBotModeCallback  = "callback"  // 事件订阅 HTTP 回调（需公网回调 URL）
	FeishuBotModeWebsocket = "websocket" // 长连接（bot 主动连飞书，免公网 URL，适合内网）
)

// AgentFeishuBot 智能体/项目 ↔ 飞书自建应用机器人 的绑定
//
// 一条绑定 = 一个飞书自建应用机器人。存放该应用的 4 个凭证 + 唯一回调令牌
// （拼成专属事件订阅回调 URL：…/agent/feishu/callback?bot=<CallbackToken>），
// 以及它对接的目标（某个 agent 或某个 project）。用户在飞书里跟这个机器人对话，
// 消息经回调入站、Asynq 异步跑 agent/project、再用 App API 把回复发回飞书。
type AgentFeishuBot struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(128);comment:机器人名称(备注用);"`

	// 飞书自建应用凭证（在飞书开放平台「凭证与基础信息」/「事件订阅」获取）
	AppID             string `json:"appID" gorm:"column:app_id;type:varchar(128);index;comment:飞书 App ID;"`
	AppSecret         string `json:"appSecret" gorm:"column:app_secret;type:varchar(255);comment:飞书 App Secret;"`
	VerificationToken string `json:"verificationToken" gorm:"column:verification_token;type:varchar(255);comment:事件订阅 Verification Token;"`
	EncryptKey        string `json:"encryptKey" gorm:"column:encrypt_key;type:varchar(255);comment:事件订阅 Encrypt Key(加密模式,可空);"`

	// 专属回调令牌：每个 bot 一个，拼成事件订阅回调 URL 的 ?bot= 参数。
	// 加密模式下 body 是密文、app_id 在密文里，单端点按 app_id 分发会陷入「先解密才知道用哪个 key」的死循环；
	// 用每个 bot 独立 URL，入站先按 ?bot= 拿到这个 bot 的 token/encryptKey 再交给 SDK 解密。
	CallbackToken string `json:"callbackToken" gorm:"column:callback_token;type:varchar(64);uniqueIndex;comment:专属回调令牌(?bot=);"`

	// 对接目标：agent | project
	TargetType string `json:"targetType" gorm:"column:target_type;type:varchar(16);index;comment:对接目标类型(agent/project);"`
	TargetUUID string `json:"targetUUID" gorm:"column:target_uuid;type:varchar(64);index;comment:对接目标 UUID(agent.uuid 或 project.uuid);"`

	// 入站接入方式：callback(默认,公网回调) | websocket(长连接,免公网)
	Mode string `json:"mode" gorm:"column:mode;type:varchar(16);default:callback;comment:入站方式(callback/websocket);"`

	Enabled     bool       `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用;"`
	CreatedBy   *uint      `json:"createdBy" gorm:"column:created_by;comment:创建者;"`
	LastEventAt *time.Time `json:"lastEventAt" gorm:"column:last_event_at;comment:最近一次收到飞书消息时间;"`
}

func (AgentFeishuBot) TableName() string {
	return "agent_feishu_bots"
}
