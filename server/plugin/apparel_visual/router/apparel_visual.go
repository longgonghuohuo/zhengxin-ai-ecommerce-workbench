package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type ApparelVisualRouter struct{}

func (r *ApparelVisualRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("apparelVisual")
	{
		read.GET("getApparelOperationList", apparelVisualAPI.GetApparelOperationList)
		read.GET("getApparelTaskList", apparelVisualAPI.GetApparelTaskList)
		read.GET("findApparelTask", apparelVisualAPI.FindApparelTask)
	}
	write := private.Group("apparelVisual").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createApparelTask", orgMiddleware.RequirePositiveAIBalance(), apparelVisualAPI.CreateApparelTask)
		write.POST("retryApparelResult", orgMiddleware.RequirePositiveAIBalance(), apparelVisualAPI.RetryApparelResult)
		write.POST("cancelApparelTask", apparelVisualAPI.CancelApparelTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
