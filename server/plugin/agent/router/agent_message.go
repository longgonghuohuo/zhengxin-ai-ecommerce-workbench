package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentMessageRouter struct{}

var AgentMessage = new(AgentMessageRouter)

// Init initializes the agent message routes
func (a *AgentMessageRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	agentMessageRouter := private.Group("message")
	{
		api := api.Api.AgentMessage
		agentMessageRouter.POST("createAgentMessage", api.CreateAgentMessage)
		agentMessageRouter.GET("getAgentMessageList", api.GetAgentMessageList)
		agentMessageRouter.GET("getMessageHistory", api.GetAgentMessageHistory)
		agentMessageRouter.PUT("updateAgentMessage", api.UpdateAgentMessage)
		agentMessageRouter.DELETE("deleteAgentMessage", api.DeleteAgentMessage)
		agentMessageRouter.DELETE("deleteAgentMessageByIds", api.DeleteAgentMessageByIds)
	}
}
