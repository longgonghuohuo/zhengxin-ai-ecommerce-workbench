package router

import (
	"github.com/gin-gonic/gin"
)

type feishu struct{}

func (s *feishu) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	feishuPublic := public.Group("feishu")
	feishuPrivate := private.Group("feishu")
	{
		feishuPublic.POST("sendTextMessage", apiFeishu.SendTextMessage)
		feishuPublic.POST("sendPostMessage", apiFeishu.SendPostMessage)
		feishuPrivate.GET("getConfig", apiFeishu.GetConfig)
		feishuPrivate.PUT("updateConfig", apiFeishu.UpdateConfig)
	}
}