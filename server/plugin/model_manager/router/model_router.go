package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/gin-gonic/gin"
)

type ModelRouter struct{}

// Init 初始化模型路由
func (r *ModelRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 需要鉴权且需要操作记录的路由（写操作）
	{
		group := private.Group("MM/model").Use(middleware.OperationRecord())
		group.POST("create", apiModel.CreateModel)          // 创建模型
		group.PUT("update", apiModel.UpdateModel)           // 更新模型
		group.PUT("setTypeStatus", apiModel.SetTypeStatus)  // 按服务商+模型类型批量启停
		group.DELETE("delete", apiModel.DeleteModel)        // 删除模型
	}
	// 需要鉴权的路由（读操作）
	{
		group := private.Group("MM/model")
		group.GET("list", apiModel.GetModelList) // 获取模型列表
		group.GET("test", apiModel.TestModel)    // 在线测试单个模型可用性
	}
	// 后台专用路由（读操作）
	{
		group := private.Group("MM/model")
		group.GET("all", apiModel.GetAllModelList) // 获取所有启用的模型
	}
}
