package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/router"
)

func Router(engine *gin.Engine) {
	private := engine.Group("taskMonitor")
	private.Use(middleware.JWTAuth())
	public := engine.Group("taskMonitor")

	router.RouterGroupApp.TaskMonitorRouter.Init(public, private)
}
