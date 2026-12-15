package initialize

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/router"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	public.Use()
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	// jwtOnly: 仅登录校验、不过 casbin(组织品牌等全员可读接口)
	jwtOnly := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	jwtOnly.Use(middleware.JWTAuth())
	router.Router.Organizational.Init(public, private, jwtOnly)
}
