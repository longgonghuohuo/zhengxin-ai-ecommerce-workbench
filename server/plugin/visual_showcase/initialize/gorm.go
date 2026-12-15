package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("visual_showcase 数据库未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.Showcase{}); err != nil {
		global.GVA_LOG.Error("迁移 visual_showcase 数据表失败", zap.Error(err))
	}
}
