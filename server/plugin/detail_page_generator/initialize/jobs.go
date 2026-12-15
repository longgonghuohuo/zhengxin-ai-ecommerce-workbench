package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/service"
	"go.uber.org/zap"
)

func Jobs(_ context.Context) {
	if err := service.RegisterJobs(); err != nil {
		global.GVA_LOG.Error("注册 detail_page_generator Asynq 任务失败", zap.Error(err))
	}
}
