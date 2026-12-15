package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/router"
)

// Router 初始化路由
func Router(engine *gin.Engine) {
	// 创建API路由组
	private := engine.Group("knowledge")
	private.Use(middleware.JWTAuth())
	public := engine.Group("knowledge")

	// 初始化路由
	router.RouterGroupApp.KnowledgeBaseRouter.Init(public, private)
	router.RouterGroupApp.DocumentRouter.Init(public, private)
	router.RouterGroupApp.ChunkRouter.Init(public, private)
	router.RouterGroupApp.QaRouter.Init(public, private)
	router.RouterGroupApp.KnowledgeLogRouter.Init(public, private)
}
