package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/api"
)

type TaskMonitorRouter struct{}

// Init 初始化任务监控路由。
//
//	public  无 JWT
//	private 已挂 JWTAuth（在 initialize/router.go 中）
func (r *TaskMonitorRouter) Init(public, private *gin.RouterGroup) {
	_ = public

	// 写/危险操作：挂操作记录中间件
	write := private.Group("").Use(middleware.OperationRecord())
	{
		write.POST("runTask", api.Api.Monitor.RunTask)
		write.POST("deleteTask", api.Api.Monitor.DeleteTask)
		write.POST("archiveTask", api.Api.Monitor.ArchiveTask)
		write.POST("cancelTask", api.Api.Monitor.CancelTask)
		write.POST("batchTaskAction", api.Api.Monitor.BatchTaskAction)
		write.POST("pauseQueue", api.Api.Monitor.PauseQueue)
		write.POST("unpauseQueue", api.Api.Monitor.UnpauseQueue)
		write.POST("enqueueNow", api.Api.Monitor.EnqueueNow)

		write.POST("createScheduledTask", api.Api.Schedule.CreateScheduledTask)
		write.POST("updateScheduledTask", api.Api.Schedule.UpdateScheduledTask)
		write.POST("deleteScheduledTask", api.Api.Schedule.DeleteScheduledTask)
		write.POST("toggleScheduledTask", api.Api.Schedule.ToggleScheduledTask)
		write.POST("clearTaskError", api.Api.Schedule.ClearTaskError)

		write.POST("updateAlertConfig", api.Api.AlertConfig.UpdateAlertConfig)
	}

	// 读操作
	read := private.Group("")
	{
		read.GET("getQueueOverview", api.Api.Monitor.GetQueueOverview)
		read.GET("listTasks", api.Api.Monitor.ListTasks)
		read.GET("getTaskDetail", api.Api.Monitor.GetTaskDetail)
		read.GET("listTaskTypes", api.Api.Monitor.ListTaskTypes)
		read.GET("listServers", api.Api.Monitor.ListServers)
		read.GET("listScheduledTasks", api.Api.Schedule.ListScheduledTasks)
		read.GET("listSchedulerEntries", api.Api.Schedule.ListSchedulerEntries)

		read.GET("getAlertConfig", api.Api.AlertConfig.GetAlertConfig)
		read.GET("listNotificationChannels", api.Api.AlertConfig.ListNotificationChannels)
	}
}
