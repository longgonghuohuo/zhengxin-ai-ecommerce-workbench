package organizational

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/initialize"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	serverUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
)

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
	initialize.Gorm(ctx)
	if err := service.Service.Tenant.Backfill(ctx); err != nil {
		panic("organizational tenant backfill failed: " + err.Error())
	}
	serverUtils.RegisterTenantAccessValidator(service.Service.Tenant.ValidateAccess)
	serverUtils.RegisterTenantResolver(func(orgNodeID uint) (uint, error) {
		return service.Service.Tenant.ResolveTenantID(global.GVA_DB, orgNodeID)
	})
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(group)
	//初始化缓存
	var PermissionService = new(permission.Service)
	if err := PermissionService.Init(); err != nil {
		panic("organizational permission cache init failed: " + err.Error())
	}
}
