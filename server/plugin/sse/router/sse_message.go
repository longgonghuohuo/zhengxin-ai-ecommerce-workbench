package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/gin-gonic/gin"
)

var SSEMessage = new(SSEMsg)

type SSEMsg struct{}

// Init 初始化 消息体 路由信息
func (r *SSEMsg) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	{
		//私有接口,新增消息体并且推送给用户
		group := private.Group("SSEMsg").Use(middleware.OperationRecord())
		group.POST("createSSEMessage", apiSSEMessage.CreateSSEMessage)                           // 新建消息体
		group.PUT("updateSSEMessage", apiSSEMessage.UpdateSSEMessage)                            // 更新消息体
		group.GET("getSSEMessageListAll", apiSSEMessage.GetSSEMessageListAll)                    // 获取消息体列表根据用户ID
		group.DELETE("deleteSSEMessageAsAdmin", apiSSEMessage.DeleteSSEMessageAsAdmin)           // 管理员删除消息体
		group.DELETE("deleteSSEMessageByIdsAsAdmin", apiSSEMessage.DeleteSSEMessageByIdsAsAdmin) // 管理员批量删除消息体

	}
	{
		// 消息接收方接口：挂 public 组（不走 casbin，人人可读自己的消息），处理器内用 requireSSEUser 手动鉴权
		group := public.Group("SSEMsg")
		group.GET("getSSEMessageList", apiSSEMessage.GetSSEMessageList)            // 获取消息体列表根据用户ID
		group.GET("findSSEMessage", apiSSEMessage.FindSSEMessage)                  // 根据ID获取消息体
		group.PUT("markAsRead", apiSSEMessage.MarkMessageAsRead)                   // 标记为已读
		group.DELETE("deleteSSEMessage", apiSSEMessage.DeleteSSEMessage)           // 删除消息体
		group.DELETE("deleteSSEMessageByIds", apiSSEMessage.DeleteSSEMessageByIds) // 批量删除消息体
	}
}
