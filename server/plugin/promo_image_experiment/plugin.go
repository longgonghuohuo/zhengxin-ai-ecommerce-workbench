package promo_image_experiment

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

// Register 五件套顺序固定：建表 → 登记接口 → 发 casbin → 写菜单 → 装路由 → 注册任务。
// Api 只登记接口不发权限，少了 Casbin 这步连超管都会 403。
func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
	initialize.Jobs(ctx)
}
