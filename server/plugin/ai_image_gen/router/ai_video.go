package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type AiVideoRouter struct{}

func (r *AiVideoRouter) InitAiVideoRouter(group *gin.RouterGroup) {
	aiVideoApi := api.ApiGroupApp.AiVideoApi
	aiVideoRouter := group.Group("aiVideo")
	aiVideoWrite := group.Group("aiVideo").Use(limitRequestBody(maxJSONRequestBytes), middleware.OperationRecord())
	{
		aiVideoWrite.POST("createAiVideo", orgMiddleware.RequirePositiveAIBalance(), aiVideoApi.CreateAiVideo)
		aiVideoRouter.GET("getAiVideoList", aiVideoApi.GetAiVideoList)
		aiVideoRouter.GET("getAiVideo", aiVideoApi.GetAiVideo)
		aiVideoWrite.DELETE("deleteAiVideo", aiVideoApi.DeleteAiVideo)
		aiVideoWrite.DELETE("deleteFailedAiVideos", aiVideoApi.DeleteFailedAiVideos)
		aiVideoWrite.POST("batchDeleteAiVideos", aiVideoApi.BatchDeleteAiVideos)
		aiVideoRouter.GET("getSupportedVideoModels", aiVideoApi.GetSupportedVideoModels)
	}
}
