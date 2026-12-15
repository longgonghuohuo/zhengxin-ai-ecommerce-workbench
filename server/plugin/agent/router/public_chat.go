package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	"github.com/gin-gonic/gin"
)

type PublicChatRouter struct{}

func (r *PublicChatRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 公开路由（无需登录）
	publicRouter := public.Group("public")
	{
		publicRouter.GET("getAgentInfo", api.PublicChat.GetPublicAgentInfo)       // 获取公开Agent信息
		publicRouter.POST("verifyAccess", api.PublicChat.VerifyShareAccess)      // 校验对外访问（口令门）
		publicRouter.POST("createSession", api.PublicChat.CreatePublicSession)   // 创建匿名会话
		publicRouter.GET("getSessions", api.PublicChat.GetPublicSessions)        // 获取会话列表
		publicRouter.GET("getMessages", api.PublicChat.GetPublicMessages)        // 获取消息历史
		publicRouter.POST("chat", api.PublicChat.Chat)                           // 公开聊天
		publicRouter.GET("getSharedSession", api.PublicChat.GetSharedSession)    // 获取分享的会话详情（只读）
	}
}
