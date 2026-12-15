package capability_library

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/initialize"
)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	initialize.Seed(ctx)
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}
