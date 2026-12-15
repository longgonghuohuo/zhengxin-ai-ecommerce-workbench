package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
)

func InstallPlugin(PrivateGroup *gin.RouterGroup, PublicRouter *gin.RouterGroup, engine *gin.Engine) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Info("项目暂未初始化，无法安装插件，初始化后重启项目即可完成插件安装")
		return
	}
	bizPluginV1(PrivateGroup, PublicRouter)
	bizPluginV2(engine)
	// 插件菜单/接口都已就位后做菜单→接口联动的启动对齐（只加不删），
	// 自愈「有菜单无接口」的存量角色；失败在服务内部记日志+告警，不阻断启动。
	systemService.MenuAPILinkServiceApp.EnsureAllOnBoot()
}
