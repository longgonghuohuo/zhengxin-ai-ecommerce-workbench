package initialize

import (
	"context"
	"fmt"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	pluginUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) error {
	authorityIDs, err := analysisAuthorityIDs(ctx)
	if err != nil {
		return err
	}
	menu := systemModel.SysBaseMenu{
		ParentId: 0, Path: "operations-analysis", Name: "OperationsAnalysis", Hidden: false,
		Component: "plugins/operations-analysis/pages/operations-analysis-page.tsx", Sort: 77,
		Meta: systemModel.Meta{Title: "运营分析小组", Icon: "users"},
	}
	shareMenu := systemModel.SysBaseMenu{
		ParentId: 0, Path: "share", Name: "OperationsAnalysisShare", Hidden: true,
		Component: "plugins/operations-analysis/pages/operations-analysis-share-page.tsx", Sort: 78,
		Meta: systemModel.Meta{Title: "继承运营分析项目", Icon: "share-2", ActiveName: "OperationsAnalysis"},
	}
	for _, authorityID := range authorityIDs {
		if err := pluginUtils.RegisterMenusForAuthority(authorityID, menu, shareMenu); err != nil {
			return fmt.Errorf("给角色 %d 注册运营分析小组菜单失败: %w", authorityID, err)
		}
	}
	return nil
}
