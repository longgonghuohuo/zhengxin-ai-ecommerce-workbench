package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type ApiKeyRouter struct{}

// Init 初始化API密钥路由
func (r *ApiKeyRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	apiKeyRouter := private.Group("").Use(middleware.OperationRecord())
	apiKeyRouterWithoutRecord := private.Group("")

	{
		// 需要操作记录的接口
		apiKeyRouter.POST("createApiKey", api.Api.ApiKey.CreateApiKey)   // 创建API密钥
		apiKeyRouter.PUT("updateApiKey", api.Api.ApiKey.UpdateApiKey)    // 更新API密钥
		apiKeyRouter.DELETE("deleteApiKey", api.Api.ApiKey.DeleteApiKey) // 删除API密钥
	}
	{
		// 不需要操作记录的接口
		apiKeyRouterWithoutRecord.GET("getApiKeyList", api.Api.ApiKey.GetApiKeyList) // 获取API密钥列表
	}
}
