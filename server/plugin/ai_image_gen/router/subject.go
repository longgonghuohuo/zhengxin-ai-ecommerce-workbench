package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
)

type SubjectRouter struct{}

func (r *SubjectRouter) InitSubjectRouter(group *gin.RouterGroup) {
	subjectApi := api.ApiGroupApp.SubjectApi
	subjectRouter := group.Group("subject")
	subjectWrite := group.Group("subject").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		subjectWrite.POST("createSubject", subjectApi.CreateSubject)
		subjectWrite.PUT("updateSubject", subjectApi.UpdateSubject)
		subjectWrite.DELETE("deleteSubject", subjectApi.DeleteSubject)
		subjectRouter.GET("findSubject", subjectApi.FindSubject)
		subjectRouter.GET("listSubject", subjectApi.ListSubject)
	}
}
