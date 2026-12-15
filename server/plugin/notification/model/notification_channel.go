package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// 通知渠道类型枚举
const (
	ChannelTypeFeishu   = "feishu"   // 飞书群机器人
	ChannelTypeWecom    = "wecom"    // 企业微信群机器人
	ChannelTypeDingtalk = "dingtalk" // 钉钉群机器人（webhook + 可选加签密钥）
	ChannelTypeEmail    = "email"    // 邮箱（走 email 插件 SMTP，收件人存在 Recipients）
)

// 通知级别枚举
const (
	LevelInfo    = "info"
	LevelWarning = "warning"
	LevelError   = "error"
)

// NotificationChannel 通知渠道配置。
//
// 一条记录对应一个 webhook 群机器人（飞书/企微）。Send 时取所有 Enabled 渠道逐个推送。
type NotificationChannel struct {
	global.GVA_MODEL
	Name       string `json:"name" gorm:"column:name;comment:渠道名称"`
	Type       string `json:"type" gorm:"column:type;index;comment:渠道类型 feishu/wecom/email"`
	WebhookURL string `json:"webhookUrl" gorm:"column:webhook_url;type:text;comment:webhook 地址(email 类型不用)"`
	Recipients string `json:"recipients" gorm:"column:recipients;type:text;comment:邮箱收件人,逗号分隔(仅 email 类型用)"`
	Secret     string `json:"secret" gorm:"column:secret;comment:签名密钥(飞书可空)"`
	Enabled    bool   `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用"`
	Remark     string `json:"remark" gorm:"column:remark;comment:备注"`
}

func (NotificationChannel) TableName() string { return "notification_channels" }
