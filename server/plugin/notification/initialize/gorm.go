package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		model.NotificationChannel{},
		model.NotificationLog{},
	)
	if err != nil {
		err = errors.Wrap(err, "notification 注册表失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}
}
