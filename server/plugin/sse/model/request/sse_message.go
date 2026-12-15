package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

type SSEMessageSearch struct {
	// CreatedAtRange []time.Time `json:"createdAtRange" form:"createdAtRange[]"`
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	request.PageInfo
	IsRead *bool  `json:"isRead" form:"isRead"`
	Title  string `json:"title" form:"title"`
	Type   string `json:"type" form:"type"`
	Sort   string `json:"sort" form:"sort"`
	Order  string `json:"order" form:"order"`
}
