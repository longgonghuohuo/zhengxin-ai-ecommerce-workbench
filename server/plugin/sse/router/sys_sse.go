package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/gin-gonic/gin"
)

var SysSSE = new(Ss)

type Ss struct{}

// InitSseRouter 初始化SSE路由
func (s *Ss) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	{
		group := public.Group("sse").Use(middleware.OperationRecord())
		group.GET("/connect", apiSSE.SSEConnect)
		group.GET("/status", apiSSE.GetSSEStatus)
		group.POST("/notification", apiSSE.SendNotification)
		group.POST("/task-progress", apiSSE.SendTaskProgress)
	}
}
