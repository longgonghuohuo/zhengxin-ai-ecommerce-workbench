package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("main_image_fission 数据库未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.Task{}, &model.Plan{}); err != nil {
		global.GVA_LOG.Error("迁移 main_image_fission 数据表失败", zap.Error(err))
	}
}
