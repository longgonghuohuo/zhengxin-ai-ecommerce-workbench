package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/service"
	"go.uber.org/zap"
)

func Jobs(_ context.Context) {
	if err := service.RegisterDetailGenerationJobs(); err != nil {
		global.GVA_LOG.Error("注册 visual_asset_center 详情图生成任务失败", zap.Error(err))
	}
}
