package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/middleware"
)

type OpenAISessionRouter struct{}

// Init 初始化OpenAI兼容的会话管理路由
func (r *OpenAISessionRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 使用public路由组创建v1路由组，应用OpenAI认证中间件
	v1Group := public.Group("v1").Use(middleware.OpenAIAuthMiddleware())
	{
		// 会话管理接口
		v1Group.GET("getSessionsList", api.Api.OpenAISession.GetSessionsList)               // 获取会话列表
		v1Group.GET("getSessionMessagesList", api.Api.OpenAISession.GetSessionMessagesList) // 获取会话消息历史列表
		v1Group.POST("updateSession", api.Api.OpenAISession.UpdateSession)                  // 更新会话
		v1Group.DELETE("deleteSession", api.Api.OpenAISession.DeleteSession)                // 删除会话
	}
}
