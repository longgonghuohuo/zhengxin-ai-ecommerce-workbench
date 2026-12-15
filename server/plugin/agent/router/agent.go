package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type AgentRouter struct{}

var Agent = new(AgentRouter)

// InitAgentRouter 初始化助理路由
func (a *AgentRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	manageRouter := private.Group("").Use(middleware.OperationRecord())
	{
		manageRouter.POST("createAgent", api.Api.Agent.CreateAgent)
		manageRouter.DELETE("deleteAgent", api.Api.Agent.DeleteAgent)
		manageRouter.PUT("updateAgent", api.Api.Agent.UpdateAgent)
		manageRouter.POST("copyAgent", api.Api.Agent.CopyAgent)
		manageRouter.POST("backfillInputGuides", api.Api.Agent.BackfillInputGuides)   // 批量补全输入引导（service 内校验仅超管）
		manageRouter.POST("setAgentOrgGrants", api.Api.Agent.SetAgentOrgGrants)       // 组织分配（service 内校验仅超管）
		manageRouter.POST("setAgentMemberGrants", api.Api.Agent.SetAgentMemberGrants) // 成员白名单（service 内校验超管或节点负责人）
	}

	agentRouter := private.Group("")
	{
		agentRouter.GET("getAgentById", api.Api.Agent.GetAgentById)
		agentRouter.GET("getDefaultAgent", api.Api.Agent.GetDefaultAgent)   // 通用助手（新对话免选 agent 兜底）
		agentRouter.GET("getCreationAgent", api.Api.Agent.GetCreationAgent) // 创作助手（AI 创作台多模态生成）
		agentRouter.GET("getAgentList", api.Api.Agent.GetAgentList)
		agentRouter.GET("getAgentTagGroups", api.Api.Agent.GetAgentTagGroups)           // 按标签分组（分类展示）
		agentRouter.GET("getAgentCategoryGroups", api.Api.Agent.GetAgentCategoryGroups) // 按一级分类分组
		agentRouter.GET("getWorkbench", api.Api.Agent.GetWorkbench)                     // 工作台聚合（我的+可见分组+默认助手）
		agentRouter.GET("getOrgGrantedAgents", api.Api.Agent.GetOrgGrantedAgents)       // 本组织获配助理（级联，登录即可查）
		agentRouter.GET("getAgentOrgGrants", api.Api.Agent.GetAgentOrgGrants)           // 某助理获配组织（service 内校验仅超管）
		agentRouter.GET("getAgentMemberGrants", api.Api.Agent.GetAgentMemberGrants)     // 某助理成员白名单（service 内校验超管或节点负责人）
		agentRouter.GET("getSkillList", api.Api.Agent.GetSkillList)
		agentRouter.GET("browserLiveView", api.Api.Agent.BrowserLiveView)     // 浏览器实时观看(VNC)链接
		agentRouter.GET("getSessionExperts", api.Api.Agent.GetSessionExperts) // @专家：会话可@的专家列表
		// 生成三兄弟消耗平台模型额度且入参自由：除余额闸外补 OperationRecord 留痕，刷量可定位来源
		agentRouter.POST("generatePrompt", orgMiddleware.RequirePositiveAIBalance(), middleware.OperationRecord(), api.Api.Agent.GeneratePrompt)         // 提示词生成器
		agentRouter.POST("generateCapability", orgMiddleware.RequirePositiveAIBalance(), middleware.OperationRecord(), api.Api.Agent.GenerateCapability) // 能力声明生成(快速模型,提示词变更后自动调用)
		agentRouter.POST("generateInputGuide", orgMiddleware.RequirePositiveAIBalance(), middleware.OperationRecord(), api.Api.Agent.GenerateInputGuide) // 输入引导生成(快速模型,输入框placeholder)
		agentRouter.POST("chat", orgMiddleware.RequirePositiveAIBalance(), api.Api.Agent.Chat)
		agentRouter.POST("chat/cancel", api.Api.Agent.CancelChat) // 停止生成
	}

}
