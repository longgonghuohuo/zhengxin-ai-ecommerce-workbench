package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentSkillRouter struct{}

// Init 初始化Agent技能路由
func (r *AgentSkillRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	skillRouter := private.Group("skill")
	{
		skillRouter.POST("createAgentSkill", api.Api.AgentSkill.CreateAgentSkill)
		skillRouter.DELETE("deleteAgentSkill", api.Api.AgentSkill.DeleteAgentSkill)
		skillRouter.DELETE("deleteAgentSkillByIds", api.Api.AgentSkill.DeleteAgentSkillByIds)
		skillRouter.PUT("updateAgentSkill", api.Api.AgentSkill.UpdateAgentSkill)
		skillRouter.PUT("assignAgentSkillCategory", api.Api.AgentSkill.AssignAgentSkillCategory)
		skillRouter.GET("getAgentSkill", api.Api.AgentSkill.GetAgentSkill)
		skillRouter.GET("getAgentSkillList", api.Api.AgentSkill.GetAgentSkillList)
		skillRouter.GET("getAllAgentSkills", api.Api.AgentSkill.GetAllAgentSkills)
	}
}
