package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
)

type PromptTemplateRouter struct{}

func (r *PromptTemplateRouter) InitPromptTemplateRouter(group *gin.RouterGroup) {
	promptApi := api.ApiGroupApp.PromptTemplateApi
	promptRouter := group.Group("promptTemplate")
	promptWrite := group.Group("promptTemplate").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		promptWrite.POST("create", promptApi.CreatePromptTemplate)
		promptWrite.PUT("update", promptApi.UpdatePromptTemplate)
		promptWrite.DELETE("delete", promptApi.DeletePromptTemplate)
		promptRouter.GET("get", promptApi.GetPromptTemplate)
		promptRouter.GET("list", promptApi.GetPromptTemplateList)
		promptRouter.GET("all", promptApi.GetAllPromptTemplates)
	}
}
