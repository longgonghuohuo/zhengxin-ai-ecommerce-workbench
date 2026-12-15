package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type WecomBotRouter struct{}

func (r *WecomBotRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	// 公开回调（无 JWT/casbin）：企微「接收消息」回调 URL = …/agent/wecom/callback?bot=<token>
	// GET=URL验证(echostr 解密)，POST=消息事件。验签/解密由 PowerWeChat SDK 完成。
	publicGroup := public.Group("wecom")
	{
		publicGroup.GET("callback", api.WecomBot.HandleWecomVerify)
		publicGroup.POST("callback", api.WecomBot.HandleWecomNotify)
	}

	// 管理接口（JWT）
	manageGroup := private.Group("wecom/bot")
	{
		manageGroup.POST("createWecomBot", api.WecomBot.CreateWecomBot)
		manageGroup.POST("updateWecomBot", api.WecomBot.UpdateWecomBot)
		manageGroup.POST("deleteWecomBot", api.WecomBot.DeleteWecomBot)
		manageGroup.POST("testWecomBot", api.WecomBot.TestWecomBot)
		manageGroup.GET("getWecomBotList", api.WecomBot.GetWecomBotList)
		manageGroup.GET("getWecomBot", api.WecomBot.GetWecomBot)
	}
}
