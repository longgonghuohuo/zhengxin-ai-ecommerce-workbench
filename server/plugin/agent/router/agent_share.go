package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AgentShareRouter struct{}

func (r *AgentShareRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 对外发布凭证管理（需登录，agent 路由仅 JWTAuth）
	shareRouter := private.Group("share")
	{
		shareRouter.POST("createAgentShare", api.Api.AgentShare.CreateAgentShare)   // 创建对外发布凭证
		shareRouter.PUT("updateAgentShare", api.Api.AgentShare.UpdateAgentShare)    // 更新（访问控制/启停）
		shareRouter.POST("revokeAgentShare", api.Api.AgentShare.RevokeAgentShare)   // 停用
		shareRouter.DELETE("deleteAgentShare", api.Api.AgentShare.DeleteAgentShare) // 删除
		shareRouter.GET("getAgentShareList", api.Api.AgentShare.GetAgentShareList)  // 列表
	}
}
