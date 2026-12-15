package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type MainImageCTRRouter struct{}

func (r *MainImageCTRRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("mainImageCTR")
	{
		read.GET("getConfig", mainImageCTRAPI.GetConfig)
		read.GET("getTaskList", mainImageCTRAPI.GetTaskList)
		read.GET("getTaskDetail", mainImageCTRAPI.GetTaskDetail)
	}
	write := private.Group("mainImageCTR").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", orgMiddleware.RequirePositiveAIBalance(), mainImageCTRAPI.CreateTask)
		write.POST("retryTask", orgMiddleware.RequirePositiveAIBalance(), mainImageCTRAPI.RetryTask)
		write.DELETE("deleteTask", mainImageCTRAPI.DeleteTask)
		write.POST("createGeneration", orgMiddleware.RequirePositiveAIBalance(), mainImageCTRAPI.CreateGeneration)
		write.POST("retryGeneration", orgMiddleware.RequirePositiveAIBalance(), mainImageCTRAPI.RetryGeneration)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
