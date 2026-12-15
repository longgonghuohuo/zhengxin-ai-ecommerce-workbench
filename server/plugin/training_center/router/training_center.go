package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center/api"
)

type TrainingCenterRouter struct{}

func (r *TrainingCenterRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("trainingCenter")
	{
		read.GET("getCourseList", api.Api.TrainingCenter.GetCourseList)
		read.GET("getCourse", api.Api.TrainingCenter.GetCourse)
		read.GET("exportAllTranscripts", api.Api.TrainingCenter.ExportAllTranscripts)
	}
}
