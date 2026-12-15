package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

// Casbin grants tenant-scoped Knowledge APIs to platform and enterprise roles.
func Casbin(_ context.Context) {
	for _, authorityID := range []string{"888", "8881", "9527"} {
		if err := utils.RegisterCasbinForAPIPrefixes(authorityID, "/knowledge/"); err != nil {
			global.GVA_LOG.Error("知识库 Casbin 权限注册失败", zap.String("authorityID", authorityID), zap.Error(err))
		}
	}
}
