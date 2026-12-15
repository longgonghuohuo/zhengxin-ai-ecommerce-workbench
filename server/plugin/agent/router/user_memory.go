package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type UserMemoryRouter struct{}

// Init 初始化用户全局记忆路由（均为「我的」维度，JWT 即可，无需额外授权）
func (r *UserMemoryRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	manageRouter := private.Group("").Use(middleware.OperationRecord())
	{
		manageRouter.PUT("saveUserMemory", api.Api.UserMemory.SaveUserMemory)
		manageRouter.DELETE("deleteUserMemory", api.Api.UserMemory.DeleteUserMemory)
	}

	queryRouter := private.Group("")
	{
		queryRouter.GET("getMyUserMemory", api.Api.UserMemory.GetMyUserMemory)
	}
}
