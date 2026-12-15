package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		model.ScheduledTask{},
		model.TaskError{},
		model.AlertConfig{},
	)
	if err != nil {
		err = errors.Wrap(err, "task_monitor 注册表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}
}
