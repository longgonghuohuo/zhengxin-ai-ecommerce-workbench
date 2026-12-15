package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/router"
)

func Router(engine *gin.Engine) {
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("aiImageGen")
	private.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())

	router.RouterGroupApp.AiImageRouter.InitAiImageRouter(private)
	router.RouterGroupApp.AiVideoRouter.InitAiVideoRouter(private)
	router.RouterGroupApp.PromptTemplateRouter.InitPromptTemplateRouter(private)
	router.RouterGroupApp.PromptDictRouter.InitPromptDictRouter(private)
	router.RouterGroupApp.SubjectRouter.InitSubjectRouter(private)
	router.RouterGroupApp.SchemeRouter.InitSchemeRouter(private)
}
