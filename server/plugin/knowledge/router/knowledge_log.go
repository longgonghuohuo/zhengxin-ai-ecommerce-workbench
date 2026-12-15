package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/api"
)

type KnowledgeLogRouter struct{}

func (r *KnowledgeLogRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	logRouter := private.Group("log")
	{
		logRouter.GET("getKnowledgeActivitySummary", api.ApiGroupApp.KnowledgeLogApi.GetKnowledgeActivitySummary)
		logRouter.GET("getKnowledgeActivityList", api.ApiGroupApp.KnowledgeLogApi.GetKnowledgeActivityList)
	}
}
