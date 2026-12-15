package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/api"
)

type NotificationRouter struct{}

// Init 初始化通知中心路由。
//
//	public  无 JWT
//	private 已挂 JWTAuth（在 initialize/router.go 中）
func (r *NotificationRouter) Init(public, private *gin.RouterGroup) {
	_ = public

	// 写/危险操作：挂操作记录中间件
	write := private.Group("").Use(middleware.OperationRecord())
	{
		write.POST("createChannel", api.Api.Notification.CreateChannel)
		write.POST("updateChannel", api.Api.Notification.UpdateChannel)
		write.POST("deleteChannel", api.Api.Notification.DeleteChannel)
		write.POST("toggleChannel", api.Api.Notification.ToggleChannel)
		write.POST("testSend", api.Api.Notification.TestSend)
		write.POST("sendNotification", api.Api.Notification.SendNotification)
	}

	// 读操作
	read := private.Group("")
	{
		read.GET("listChannels", api.Api.Notification.ListChannels)
		read.GET("listLogs", api.Api.Notification.ListLogs)
	}
}
