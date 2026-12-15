package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"

var (
	Api                 = new(api)
	notificationService = service.Service.Notification
)

type api struct {
	Notification NotificationApi
}
