package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentSessionRouter struct{}

var AgentSession = new(AgentSessionRouter)

// Init initializes the agent message routes
func (a *AgentSessionRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	agentSessionRouter := private.Group("session")
	{
		api := api.Api.AgentSession
		agentSessionRouter.POST("createAgentSession", api.CreateAgentSession)
		agentSessionRouter.GET("getAgentSessionList", api.GetAgentSessionList)
		agentSessionRouter.DELETE("deleteAgentSession", api.DeleteAgentSession)
		agentSessionRouter.DELETE("deleteAgentSessionByIDs", api.DeleteAgentSessionByIDs)
		agentSessionRouter.PUT("updateAgentSession", api.UpdateAgentSession)
		agentSessionRouter.PUT("markSessionRead", api.MarkSessionRead) // 打开会话时清未读小圆点
		agentSessionRouter.GET("getAgentSessionBySessionID", api.GetAgentSession)

	}
}
