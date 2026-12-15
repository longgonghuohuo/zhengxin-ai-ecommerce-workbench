package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type KnowledgeBaseRouter struct{}

func (r *KnowledgeBaseRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	manageRouter := private.Group("").Use(middleware.OperationRecord())
	{
		manageRouter.POST("createKnowledgeBase", api.ApiGroupApp.KnowledgeBaseApi.CreateKnowledgeBase)
		manageRouter.DELETE("deleteKnowledgeBase", api.ApiGroupApp.KnowledgeBaseApi.DeleteKnowledgeBase)
		manageRouter.PUT("updateKnowledgeBase", api.ApiGroupApp.KnowledgeBaseApi.UpdateKnowledgeBase)
	}

	knowledgeRouter := private.Group("")
	{
		// 知识库管理
		knowledgeRouter.GET("getKnowledgeBase", api.ApiGroupApp.KnowledgeBaseApi.GetKnowledgeBase)
		knowledgeRouter.GET("getKnowledgeBaseList", api.ApiGroupApp.KnowledgeBaseApi.GetKnowledgeBaseList)
		knowledgeRouter.POST("retrieveKnowledgeBase", orgMiddleware.RequirePositiveAIBalance(), api.ApiGroupApp.KnowledgeBaseApi.RetrieveKnowledgeBase)
	}

}
