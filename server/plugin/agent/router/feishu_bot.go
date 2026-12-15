package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type FeishuBotRouter struct{}

func (r *FeishuBotRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 公开回调（无 JWT/casbin）：飞书事件订阅 URL = …/agent/feishu/callback?bot=<token>
	// challenge 校验 / AES 解密 / 验签 / 事件路由由飞书 SDK 分发器在 service 内完成。
	publicGroup := public.Group("feishu")
	{
		publicGroup.POST("callback", api.FeishuBot.HandleFeishuCallback)
	}

	// 管理接口（JWT）：绑定 CRUD + 连通自测
	manageGroup := private.Group("feishu/bot")
	{
		manageGroup.POST("createFeishuBot", api.FeishuBot.CreateFeishuBot)
		manageGroup.POST("updateFeishuBot", api.FeishuBot.UpdateFeishuBot)
		manageGroup.POST("deleteFeishuBot", api.FeishuBot.DeleteFeishuBot)
		manageGroup.POST("testFeishuBot", api.FeishuBot.TestFeishuBot)
		manageGroup.GET("getFeishuBotList", api.FeishuBot.GetFeishuBotList)
		manageGroup.GET("getFeishuBot", api.FeishuBot.GetFeishuBot)
	}
}
