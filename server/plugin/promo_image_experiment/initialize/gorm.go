package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("promo_image_experiment 数据库未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		&model.Product{}, &model.Experiment{}, &model.Variant{}, &model.Intake{},
	); err != nil {
		global.GVA_LOG.Error("迁移 promo_image_experiment 数据表失败", zap.Error(err))
	}
}
