package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type BuyerShowPhotographerRouter struct{}

func (r *BuyerShowPhotographerRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("buyerShowPhotographer")
	{
		read.GET("getConfig", buyerShowPhotographerAPI.GetConfig)
		read.GET("getTaskDetail", buyerShowPhotographerAPI.GetTaskDetail)
		read.GET("getTaskList", buyerShowPhotographerAPI.GetTaskList)
	}
	write := private.Group("buyerShowPhotographer").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", buyerShowPhotographerAPI.CreateTask)
		write.POST("retryTask", buyerShowPhotographerAPI.RetryTask)
		write.DELETE("deleteTask", buyerShowPhotographerAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
