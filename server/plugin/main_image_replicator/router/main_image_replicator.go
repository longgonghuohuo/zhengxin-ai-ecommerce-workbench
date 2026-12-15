package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type MainImageReplicatorRouter struct{}

func (r *MainImageReplicatorRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("mainImageReplicator")
	{
		read.GET("getConfig", mainImageReplicatorAPI.GetConfig)
		read.GET("getTaskDetail", mainImageReplicatorAPI.GetTaskDetail)
		read.GET("getTaskList", mainImageReplicatorAPI.GetTaskList)
	}
	write := private.Group("mainImageReplicator").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", orgMiddleware.RequirePositiveAIBalance(), mainImageReplicatorAPI.CreateTask)
		write.POST("retryTask", orgMiddleware.RequirePositiveAIBalance(), mainImageReplicatorAPI.RetryTask)
		write.DELETE("deleteTask", mainImageReplicatorAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
