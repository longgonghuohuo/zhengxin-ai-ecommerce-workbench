package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/service"
	"go.uber.org/zap"
)

func Jobs(_ context.Context) {
	if err := service.RegisterJobs(); err != nil {
		global.GVA_LOG.Error("注册 meeting_assistant Asynq 任务失败", zap.Error(err))
	}
}
