package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/middleware"
)

type OpenAIChatRouter struct{}

// Init 初始化OpenAI兼容的聊天路由
func (r *OpenAIChatRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 使用public路由组创建v1路由组，应用OpenAI认证中间件
	v1Group := public.Group("v1").Use(middleware.OpenAIAuthMiddleware())
	{
		// OpenAI兼容的聊天完成接口
		v1Group.POST("chat/completions", api.Api.OpenAIChat.ChatCompletions)
	}
}
