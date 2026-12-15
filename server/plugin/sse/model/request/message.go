package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

type MessageSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	request.PageInfo
	Sort   string `json:"sort" form:"sort"`
	Order  string `json:"order" form:"order"`
	IsRead *bool  `json:"isRead" form:"isRead"`
	Title  string `json:"title" form:"title"`
}

type MarkAsReadRequest struct {
	MessageID uint `json:"messageID"`
}
