package operations_analysis

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/initialize"
	pluginV2 "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
)

var _ pluginV2.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	if err := initialize.Gorm(ctx); err != nil {
		panic(fmt.Errorf("运营分析小组插件启动终止: %w", err))
	}
	if err := initialize.Api(ctx); err != nil {
		panic(fmt.Errorf("运营分析小组插件启动终止: %w", err))
	}
	if err := initialize.Casbin(ctx); err != nil {
		panic(fmt.Errorf("运营分析小组插件启动终止: %w", err))
	}
	if err := initialize.Menu(ctx); err != nil {
		panic(fmt.Errorf("运营分析小组插件启动终止: %w", err))
	}
	initialize.Router(engine)
}
