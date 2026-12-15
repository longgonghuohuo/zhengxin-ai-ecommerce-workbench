package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

// Casbin provides routing permissions for the built-in business roles.
// Business services additionally verify live identity and task ownership.
// 登记接口（Api）与发放权限（Casbin）是两件事，少了这步连超管都会 403。
func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	for _, role := range []string{"888", "8881", "9527"} {
		if err := utils.RegisterCasbinForAPIMethods(role, apparelVisualAPIs...); err != nil {
			global.GVA_LOG.Error("注册 apparel_visual Casbin 规则失败", zap.Error(err), zap.String("role", role))
		}
	}
}
