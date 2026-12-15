package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type ScheduledTaskRouter struct{}

// Init 初始化周期任务路由(均为「我的」维度，JWT 即可)
func (r *ScheduledTaskRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	manageRouter := private.Group("").Use(middleware.OperationRecord())
	{
		manageRouter.POST("saveScheduledTask", api.Api.ScheduledTask.SaveScheduledTask)
		manageRouter.DELETE("deleteScheduledTask", api.Api.ScheduledTask.DeleteScheduledTask)
		manageRouter.POST("runScheduledTaskNow", orgMiddleware.RequirePositiveAIBalance(), api.Api.ScheduledTask.RunScheduledTaskNow)
	}

	queryRouter := private.Group("")
	{
		queryRouter.GET("listScheduledTasks", api.Api.ScheduledTask.ListScheduledTasks)
		queryRouter.GET("getScheduledTaskDetail", api.Api.ScheduledTask.GetScheduledTaskDetail)
		queryRouter.GET("listScheduledTaskWorkFiles", api.Api.ScheduledTask.ListScheduledTaskWorkFiles)
		queryRouter.GET("getScheduledTaskWorkFileURL", api.Api.ScheduledTask.GetScheduledTaskWorkFileURL)
		queryRouter.POST("markScheduledTaskRead", api.Api.ScheduledTask.MarkScheduledTaskRead)
	}
}
