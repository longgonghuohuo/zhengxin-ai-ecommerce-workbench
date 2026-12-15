package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

var trainingCenterAuthorityIDs = []uint{888, 8881, 9527}

func trainingCenterMenus() []systemmodel.SysBaseMenu {
	return []systemmodel.SysBaseMenu{
		{
			ParentId:  0,
			Path:      "training-center",
			Name:      "TrainingCenter",
			Hidden:    false,
			Component: "plugins/training-center/pages/training-center-page.tsx",
			Sort:      18,
			Meta: systemmodel.Meta{
				Title: "培训中心",
				Icon:  "graduation-cap",
			},
		},
	}
}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	for _, authorityID := range trainingCenterAuthorityIDs {
		if err := utils.RegisterMenusForAuthority(authorityID, trainingCenterMenus()...); err != nil {
			global.GVA_LOG.Error(
				"培训中心菜单注册失败",
				zap.Uint("authorityID", authorityID),
				zap.Error(err),
			)
		}
	}
}
