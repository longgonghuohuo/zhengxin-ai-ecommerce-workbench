package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type AmazonMainImageRouter struct{}

func (r *AmazonMainImageRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("amazonMainImage")
	{
		read.GET("getConfig", amazonMainImageAPI.GetConfig)
		read.GET("getTaskDetail", amazonMainImageAPI.GetTaskDetail)
		read.GET("getTaskList", amazonMainImageAPI.GetTaskList)
	}
	write := private.Group("amazonMainImage").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", orgMiddleware.RequirePositiveAIBalance(), amazonMainImageAPI.CreateTask)
		write.POST("retryTask", orgMiddleware.RequirePositiveAIBalance(), amazonMainImageAPI.RetryTask)
		write.POST("retryResult", orgMiddleware.RequirePositiveAIBalance(), amazonMainImageAPI.RetryResult)
		write.DELETE("deleteTask", amazonMainImageAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
