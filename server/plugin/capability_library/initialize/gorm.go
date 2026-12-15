package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.CapabilityAsset{}, &model.ClientPlan{}, &model.ClientPlanItem{}, &model.CapabilityInstall{}); err != nil {
		global.GVA_LOG.Error("迁移 capability_library 数据表失败", zap.Error(err))
	}
}
