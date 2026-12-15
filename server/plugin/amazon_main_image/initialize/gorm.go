package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("amazon_main_image 数据库未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.Task{}, &model.TaskAsset{}, &model.Result{}); err != nil {
		global.GVA_LOG.Error("迁移 amazon_main_image 数据表失败", zap.Error(err))
	}
}
