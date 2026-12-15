package initialize

import (
	"context"
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	// 如果有数据库模型需要自动迁移，在这里添加
	// err := global.GVA_DB.WithContext(ctx).AutoMigrate(
	// 	new(model.FeishuConfig),
	// )
	// if err != nil {
	// 	err = errors.Wrap(err, "注册表失败!")
	// 	zap.L().Error(fmt.Sprintf("%+v", err))
	// }
	
	// 目前飞书插件不需要数据库迁移
	_ = fmt.Sprintf
	_ = global.GVA_DB
	_ = errors.New
	_ = zap.L
}