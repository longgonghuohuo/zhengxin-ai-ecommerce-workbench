package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

// Menu 注册服饰品类、五个独立模块与历史记录入口。
// 一律走 plugin-tool 的 RegisterMenusForAuthority：它保留管理员在菜单管理里拖过的
// parent_id 与 sort，插件不得手搓 upsert 把编排结果冲掉。
func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	menus := []systemModel.SysBaseMenu{
		{
			ParentId: 0, Path: "apparelVisual", Name: "ApparelVisual", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 16,
			Meta: systemModel.Meta{Title: "服饰饰品", Icon: "shirt"},
		},
		{
			// 仅保留旧地址兼容跳转，不再显示工作台入口。
			Path: "home", Name: "ApparelVisualHome", Hidden: true,
			Component: "plugins/apparel-visual/pages/apparel-home-page.tsx", Sort: 1,
			Meta: systemModel.Meta{Title: "服饰工作台", Icon: "layout-grid"},
		},
		{
			Path: "productSet", Name: "ApparelVisualProductSet", Hidden: false,
			Component: "plugins/apparel-visual/pages/product-set-page.tsx", Sort: 2,
			Meta: systemModel.Meta{Title: "服饰商品套图", Icon: "images"},
		},
		{
			Path: "detailPage", Name: "ApparelVisualDetailPage", Hidden: false,
			Component: "plugins/apparel-visual/pages/apparel-detail-page.tsx", Sort: 3,
			Meta: systemModel.Meta{Title: "服饰详情页", Icon: "panels-top-left"},
		},
		{
			Path: "garmentExtract", Name: "ApparelVisualGarmentExtract", Hidden: false,
			Component: "plugins/apparel-visual/pages/garment-extract.tsx", Sort: 4,
			Meta: systemModel.Meta{Title: "服装提取", Icon: "scissors"},
		},
		{
			Path: "garmentSwap", Name: "ApparelVisualGarmentSwap", Hidden: false,
			Component: "plugins/apparel-visual/pages/garment-swap.tsx", Sort: 5,
			Meta: systemModel.Meta{Title: "智能换装", Icon: "shirt"},
		},
		{
			Path: "poseChange", Name: "ApparelVisualPoseChange", Hidden: false,
			Component: "plugins/apparel-visual/pages/pose-change.tsx", Sort: 6,
			Meta: systemModel.Meta{Title: "模特换姿势", Icon: "person-standing"},
		},
		{
			Path: "history", Name: "ApparelVisualHistory", Hidden: false,
			Component: "plugins/apparel-visual/pages/history.tsx", Sort: 7,
			Meta: systemModel.Meta{Title: "生成记录", Icon: "history"},
		},
	}
	for _, authorityID := range []uint{888, 8881, 9527} {
		if err := utils.RegisterMenusForAuthority(authorityID, menus...); err != nil {
			global.GVA_LOG.Error("注册 apparel_visual 菜单失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
}
