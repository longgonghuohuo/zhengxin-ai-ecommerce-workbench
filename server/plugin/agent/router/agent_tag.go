package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentTagRouter struct{}

// Init 初始化Agent标签路由
func (r *AgentTagRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	tagRouter := private.Group("tag")
	{
		tagRouter.POST("createAgentTag", api.Api.AgentTag.CreateAgentTag)
		tagRouter.DELETE("deleteAgentTag", api.Api.AgentTag.DeleteAgentTag)
		tagRouter.DELETE("deleteAgentTagByIds", api.Api.AgentTag.DeleteAgentTagByIds)
		tagRouter.PUT("updateAgentTag", api.Api.AgentTag.UpdateAgentTag)
		tagRouter.GET("getAgentTag", api.Api.AgentTag.GetAgentTag)
		tagRouter.GET("getAgentTagList", api.Api.AgentTag.GetAgentTagList)
		tagRouter.GET("getAllAgentTags", api.Api.AgentTag.GetAllAgentTags)
	}
}
