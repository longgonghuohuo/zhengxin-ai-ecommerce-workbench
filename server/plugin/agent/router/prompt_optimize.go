package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type PromptOptimizeRouter struct{}

func (r *PromptOptimizeRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public
	group := private.Group("promptOptimize")
	{
		group.POST("optimize", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.OptimizePrompt)
		group.POST("optimizeStream", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.OptimizePromptStream)
		group.POST("iterate", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.IteratePrompt)
		group.POST("iterateStream", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.IteratePromptStream)
		group.POST("compareTest", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.CompareTest)
		group.POST("compareTestStream", orgMiddleware.RequirePositiveAIBalance(), api.Api.PromptOptimizer.CompareTestStream)
		group.GET("templateList", api.Api.PromptOptimizer.GetOptimizeTemplateList)
		group.GET("enabledTemplates", api.Api.PromptOptimizer.GetEnabledOptimizeTemplates)
		group.POST("createTemplate", api.Api.PromptOptimizer.CreateOptimizeTemplate)
		group.PUT("updateTemplate", api.Api.PromptOptimizer.UpdateOptimizeTemplate)
		group.DELETE("deleteTemplate", api.Api.PromptOptimizer.DeleteOptimizeTemplate)
		group.POST("createFavorite", api.Api.PromptOptimizer.CreateOptimizeFavorite)
		group.GET("favoriteList", api.Api.PromptOptimizer.GetOptimizeFavoriteList)
		group.DELETE("deleteFavorite", api.Api.PromptOptimizer.DeleteOptimizeFavorite)
	}
}
