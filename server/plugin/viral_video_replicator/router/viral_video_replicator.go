package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type ViralVideoReplicatorRouter struct{}

func (r *ViralVideoReplicatorRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("viralVideoReplicator")
	{
		read.GET("getConfig", viralVideoReplicatorAPI.GetConfig)
		read.GET("getTaskDetail", viralVideoReplicatorAPI.GetTaskDetail)
		read.GET("getTaskList", viralVideoReplicatorAPI.GetTaskList)
	}
	write := private.Group("viralVideoReplicator").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", viralVideoReplicatorAPI.CreateTask)
		write.POST("confirmTask", orgMiddleware.RequirePositiveAIBalance(), viralVideoReplicatorAPI.ConfirmTask)
		write.POST("retryTask", viralVideoReplicatorAPI.RetryTask)
		write.DELETE("deleteTask", viralVideoReplicatorAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
