package knowledge

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

// 兼容旧版插件接口
var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

// 如果需要配置文件，请到config.Config中填充配置结构，且到下方发放中填入其在config.yaml中的key并添加如下方法
// initialize.Viper()
// 安装插件时候自动注册的api数据请到下方法.Api方法中实现并添加如下方法
// initialize.Api(ctx)
// 安装插件时候自动注册的api数据请到下方法.Menu方法中实现并添加如下方法
// initialize.Menu(ctx)
func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()

	initialize.Gorm(ctx)     // 初始化数据库
	initialize.Api(ctx)      // 注册API到数据库
	initialize.Casbin(ctx)   // 给超级管理员补齐接口权限
	initialize.Menu(ctx)     // 注册菜单到数据库
	initialize.Router(group) // 初始化路由
	initialize.Viper()
	service.ServiceGroupApp.DocumentService.StartDocumentProcessor()
}
