package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type SchemeRouter struct{}

func (r *SchemeRouter) InitSchemeRouter(group *gin.RouterGroup) {
	schemeApi := api.ApiGroupApp.SchemeApi
	schemeRouter := group.Group("scheme")
	schemeWrite := group.Group("scheme").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		schemeRouter.GET("listSchemeScenes", schemeApi.ListSchemeScenes)
		schemeWrite.POST("createSchemePlan", schemeApi.CreateSchemePlan)
		schemeRouter.GET("findSchemePlan", schemeApi.FindSchemePlan)
		schemeRouter.GET("getSchemePlanList", schemeApi.GetSchemePlanList)
		schemeWrite.DELETE("deleteSchemePlan", schemeApi.DeleteSchemePlan)
		schemeWrite.PUT("updateScheme", schemeApi.UpdateScheme)
		schemeWrite.POST("generateSchemes", orgMiddleware.RequirePositiveAIBalance(), schemeApi.GenerateSchemes)
		schemeWrite.POST("previewAssembledPrompt", schemeApi.PreviewAssembledPrompt)
	}
}
