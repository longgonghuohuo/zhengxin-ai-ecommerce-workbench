package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := utils.RegisterCasbinForAPIPrefixes("888", "/recruitment/"); err != nil {
		global.GVA_LOG.Error("招聘工作台 Casbin 注册失败", zap.Error(err))
	}
}
