package training_center

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center/initialize"
	trainingservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center/service"
	interfaces "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	if err := trainingservice.ValidateStorageIsolation(global.GVA_CONFIG.Local.StorePath); err != nil {
		p.failClosed(ctx, err)
		return
	}
	if err := trainingservice.ValidateAllContent(); err != nil {
		p.failClosed(ctx, err)
		return
	}
	initialize.Api(ctx)
	initialize.Casbin(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}

func (p *plugin) Disable() {
	result, err := initialize.Disable(context.Background())
	if err != nil {
		trainingCenterLogger().Error("培训中心入口撤销失败", zap.Error(err))
		return
	}
	trainingCenterLogger().Warn(
		"培训中心已禁用",
		zap.Int64("menuGrantsRemoved", result.MenuGrantsRemoved),
		zap.Int64("menusHidden", result.MenusHidden),
		zap.Int64("casbinRulesRemoved", result.CasbinRulesRemoved),
	)
}

func (p *plugin) failClosed(ctx context.Context, validationErr error) {
	result, disableErr := initialize.Disable(ctx)
	fields := []zap.Field{zap.Error(validationErr)}
	if disableErr != nil {
		fields = append(fields, zap.NamedError("disableError", disableErr))
	} else {
		fields = append(
			fields,
			zap.Int64("menuGrantsRemoved", result.MenuGrantsRemoved),
			zap.Int64("menusHidden", result.MenusHidden),
			zap.Int64("casbinRulesRemoved", result.CasbinRulesRemoved),
		)
	}
	trainingCenterLogger().Error("培训中心资料校验失败，入口保持关闭", fields...)
}

func trainingCenterLogger() *zap.Logger {
	if global.GVA_LOG != nil {
		return global.GVA_LOG
	}
	return zap.NewNop()
}
