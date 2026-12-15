package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("visual_asset_center 数据库未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		&vacModel.Product{}, &vacModel.SKU{}, &vacModel.DetailSection{}, &vacModel.AssetVersion{},
		&vacModel.AssetPublication{}, &vacModel.MetricImportBatch{}, &vacModel.MetricSnapshot{},
		&vacModel.DetailGeneration{},
	); err != nil {
		global.GVA_LOG.Error("迁移 visual_asset_center 数据表失败", zap.Error(err))
	}
}
