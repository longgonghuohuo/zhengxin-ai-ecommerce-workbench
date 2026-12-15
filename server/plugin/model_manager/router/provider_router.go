package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/gin-gonic/gin"
)

type ProviderRouter struct{}

// Init 初始化服务商路由
func (r *ProviderRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 需要鉴权且需要操作记录的路由（写操作）
	{
		group := private.Group("MM/provider").Use(middleware.OperationRecord())
		group.POST("create", apiProvider.CreateModelProvider)   // 创建服务商
		group.PUT("update", apiProvider.UpdateModelProvider)    // 更新服务商
		group.DELETE("delete", apiProvider.DeleteModelProvider) // 删除服务商
		group.POST("check", apiProvider.CheckModelProvider)     // 检测服务商连接
	}
	// 需要鉴权的路由（读操作）
	{
		group := private.Group("MM/provider")
		group.GET("find", apiProvider.FindModelProvider)    // 根据ID获取服务商
		group.GET("list", apiProvider.GetModelProviderList) // 获取服务商列表
		group.GET("balance", apiProvider.GetProviderBalance) // 查询服务商账户余额
	}
}
