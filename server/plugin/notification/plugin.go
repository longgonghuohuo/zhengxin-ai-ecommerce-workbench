package notification

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()

	initialize.Gorm(ctx)   // 建表
	initialize.Api(ctx)    // 写 sys_apis
	initialize.Casbin(ctx) // 写 casbin 授权 (v0=888)，否则 403
	initialize.Menu(ctx)   // 写 sys_base_menus + 给 888 补 sys_authority_menus
	initialize.Router(group)
}
