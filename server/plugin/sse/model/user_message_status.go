package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// UserMessageStatus 记录用户对消息的操作状态
type UserMessageStatus struct {
	global.GVA_MODEL
	UserID    uint `json:"userId" form:"userId" gorm:"comment:用户ID"`
	MessageID uint `json:"messageId" form:"messageId" gorm:"comment:消息ID"`
	IsRead    bool `json:"isRead" form:"isRead" gorm:"comment:是否已读;default:false"`
	IsDeleted bool `json:"isDeleted" form:"isDeleted" gorm:"comment:是否已删除;default:false"`
}

func (UserMessageStatus) TableName() string {
	return "sse_user_message_statuses"
}
