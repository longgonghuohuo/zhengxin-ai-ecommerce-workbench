package customer_intelligence

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/initialize"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	result, err := initialize.Disable(ctx)
	if err != nil {
		global.GVA_LOG.Error("客户情报台下架清理失败，路由仍保持关闭", zap.Error(err))
		return
	}
	global.GVA_LOG.Warn("客户情报台已下架",
		zap.Int64("menuGrantsRemoved", result.MenuGrantsRemoved),
		zap.Int64("menusHidden", result.MenusHidden),
		zap.Int64("casbinRulesRemoved", result.CasbinRulesRemoved),
	)
}
