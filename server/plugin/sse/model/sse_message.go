package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

// SSEMessageEvent SSE 推送事件（纯内存 wire 结构，不落库；只有 Data 会被序列化进 data: 帧）
type SSEMessageEvent struct {
	ClientID string `json:"clientID"` // SSE 帧 id
	Event    string `json:"event"`    // 事件类型标识
	Data     any    `json:"data"`     // 事件数据
	Retry    int    `json:"retry"`    // 客户端重连间隔(ms)，>0 时输出
}

// Message 消息 结构体
type SSEMessage struct {
	global.GVA_MODEL
	Title      string         `json:"title" form:"title" gorm:"column:title;comment:;"`                                    //标题
	Content    string         `json:"content" form:"content" gorm:"column:content;comment:;type:text;" `                   //内容
	IsRead     bool           `json:"isRead" form:"isRead" gorm:"-"`                                                       //是否已读
	Type       string         `json:"type" form:"messageType" gorm:"column:message_type;default:default;comment:;"`        //消息类型
	Link       string         `json:"link" form:"link" gorm:"column:link;comment:点击跳转的站内路由(空=弹详情框);"`     //跳转链接
	SenderId   int            `json:"senderId" form:"senderId" gorm:"column:sender_id;comment:;" binding:"gte=0"`          //发送方ID
	ReceiverId uint           `json:"recipientId" form:"recipientId" gorm:"column:recipient_id;comment:;" binding:"gte=0"` //接受者ID
	Receiver   system.SysUser `gorm:"foreignKey:ReceiverId"`
}

// TableName 消息 Message自定义表名 Messages
func (SSEMessage) TableName() string {
	return "sse_message"
}
