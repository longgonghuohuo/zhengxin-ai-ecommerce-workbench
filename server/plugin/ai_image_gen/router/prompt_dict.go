package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type PromptDictRouter struct{}

func (r *PromptDictRouter) InitPromptDictRouter(group *gin.RouterGroup) {
	dictApi := api.ApiGroupApp.PromptDictApi
	dictRouter := group.Group("promptDict")
	dictWrite := group.Group("promptDict").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		dictWrite.POST("create", dictApi.CreatePromptDictWord)
		dictWrite.PUT("update", dictApi.UpdatePromptDictWord)
		dictWrite.DELETE("delete", dictApi.DeletePromptDictWord)
		dictRouter.GET("get", dictApi.GetPromptDictWord)
		dictRouter.GET("list", dictApi.GetPromptDictWordList)
		dictRouter.GET("all", dictApi.GetAllPromptDictWords)
		dictRouter.GET("tree", dictApi.GetPromptDictTree)
		dictWrite.POST("batchImport", dictApi.BatchImportPromptDict)
		dictWrite.POST("translate", orgMiddleware.RequirePositiveAIBalance(), dictApi.TranslatePrompt)
		dictWrite.POST("expandPrompts", orgMiddleware.RequirePositiveAIBalance(), dictApi.ExpandPrompts)
	}
}
