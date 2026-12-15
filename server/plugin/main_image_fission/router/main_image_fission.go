package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type MainImageFissionRouter struct{}

func (r *MainImageFissionRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("mainImageFission")
	{
		read.GET("getConfig", mainImageFissionAPI.GetConfig)
		read.GET("getTaskList", mainImageFissionAPI.GetTaskList)
		read.GET("getTaskDetail", mainImageFissionAPI.GetTaskDetail)
	}
	write := private.Group("mainImageFission").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createTask", mainImageFissionAPI.CreateTask)
		write.POST("createPlans", mainImageFissionAPI.CreatePlans)
		write.POST("updatePlanBrief", mainImageFissionAPI.UpdatePlanBrief)
		write.POST("generatePlan", mainImageFissionAPI.GeneratePlan)
		write.POST("generateAllPlans", mainImageFissionAPI.GenerateAllPlans)
		write.POST("retryTask", mainImageFissionAPI.RetryTask)
		write.POST("retryPlan", mainImageFissionAPI.RetryPlan)
		write.DELETE("deleteTask", mainImageFissionAPI.DeleteTask)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
