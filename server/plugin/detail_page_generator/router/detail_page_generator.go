package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type DetailPageGeneratorRouter struct{}

func (r *DetailPageGeneratorRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("detailPageGenerator")
	{
		read.GET("getConfig", detailPageGeneratorAPI.GetConfig)
		read.GET("getTaskDetail", detailPageGeneratorAPI.GetTaskDetail)
		read.GET("getTaskList", detailPageGeneratorAPI.GetTaskList)
	}
	write := private.Group("detailPageGenerator").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", orgMiddleware.RequirePositiveAIBalance(), detailPageGeneratorAPI.CreateTask)
		write.POST("retryTask", orgMiddleware.RequirePositiveAIBalance(), detailPageGeneratorAPI.RetryTask)
		write.POST("retryResult", orgMiddleware.RequirePositiveAIBalance(), detailPageGeneratorAPI.RetryResult)
		write.POST("generateSellingPoints", orgMiddleware.RequirePositiveAIBalance(), detailPageGeneratorAPI.GenerateSellingPoints)
		write.DELETE("deleteTask", detailPageGeneratorAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
