package initialize

import (
	"context"
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	for _, authorityID := range trainingCenterAuthorityIDs {
		authority := strconv.FormatUint(uint64(authorityID), 10)
		if err := utils.RegisterCasbinForAPIMethods(authority, trainingCenterAPIs()...); err != nil {
			global.GVA_LOG.Error(
				"培训中心 Casbin 注册失败",
				zap.Uint("authorityID", authorityID),
				zap.Error(err),
			)
		}
	}
}
