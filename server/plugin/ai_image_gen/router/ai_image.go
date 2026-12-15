package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type AiImageRouter struct{}

func (r *AiImageRouter) InitAiImageRouter(group *gin.RouterGroup) {
	aiImageApi := api.ApiGroupApp.AiImageApi
	aiImageRouter := group.Group("aiImage")
	// 写操作记入操作审计(OperationRecord)；读/代理图不记(响应大/二进制)
	aiImageWrite := group.Group("aiImage").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		aiImageWrite.POST("createAiImage", orgMiddleware.RequirePositiveAIBalance(), aiImageApi.CreateAiImage)
		aiImageWrite.POST("batchCreateAiImage", orgMiddleware.RequirePositiveAIBalance(), aiImageApi.BatchCreateAiImage)
		aiImageWrite.DELETE("deleteAiImage", aiImageApi.DeleteAiImage)
		aiImageWrite.DELETE("deleteFailedAiImages", aiImageApi.DeleteFailedAiImages)
		aiImageWrite.POST("batchDeleteAiImages", aiImageApi.BatchDeleteAiImages)

		aiImageRouter.GET("getAiImageList", aiImageApi.GetAiImageList)
		aiImageRouter.GET("getAiImage", aiImageApi.GetAiImage)
		aiImageRouter.GET("getSupportedModels", aiImageApi.GetSupportedModels)
		aiImageRouter.GET("proxyImage", aiImageApi.ProxyImage)
	}
}
