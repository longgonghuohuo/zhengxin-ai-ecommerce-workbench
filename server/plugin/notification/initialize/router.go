package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/router"
)

func Router(engine *gin.Engine) {
	private := engine.Group("notification")
	private.Use(middleware.JWTAuth())
	public := engine.Group("notification")

	router.RouterGroupApp.NotificationRouter.Init(public, private)
}
