package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentCategoryRouter struct{}

// Init 初始化智能体一级分类路由。写接口在 API 层继续校验超级管理员身份。
func (r *AgentCategoryRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public
	readRouter := private.Group("category")
	readRouter.GET("getAgentCategoryList", api.Api.AgentCategory.GetAgentCategoryList)

	manageRouter := private.Group("category").Use(middleware.OperationRecord())
	{
		manageRouter.PUT("assignAgentCategory", api.Api.AgentCategory.AssignAgentCategory)
		manageRouter.POST("createAgentCategory", api.Api.AgentCategory.CreateAgentCategory)
		manageRouter.PUT("updateAgentCategory", api.Api.AgentCategory.UpdateAgentCategory)
		manageRouter.DELETE("deleteAgentCategory", api.Api.AgentCategory.DeleteAgentCategory)
		manageRouter.PUT("reorderAgentCategories", api.Api.AgentCategory.ReorderAgentCategories)
	}
}
