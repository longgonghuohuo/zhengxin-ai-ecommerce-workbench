package initialize

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const menuName = "AiOrgSandbox"

// Menu 写入菜单并给超管 888 补授权。
//
// 本仓库没有 utils.SyncMenuTrees（含 main 分支，见 codex_bridge/initialize/menu.go 的同结论注释），
// 沿用 codex_bridge 的本地 upsert 写法：只 upsert 结构性字段（parent_id / path / component），
// Sort 仅在首次创建时写入，标题/图标/显隐/Meta 一律不回写，避免覆盖管理员在后台的编排。
//
// LayoutMode=blank：前端据此①把路由挂到 blankRoutes（独立全屏页，无后台框架）②点菜单新标签页打开。
// 这页是投屏讲课用的沙盘，必须整屏，不能被侧边栏和面包屑切掉。
func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}

	menu := model.SysBaseMenu{
		ParentId:  0,
		Path:      "aiOrgSandbox",
		Name:      menuName,
		Hidden:    false,
		Component: "plugins/ai-org-sandbox/pages/ai-org-sandbox-page.tsx",
		Sort:      18,
		Meta:      model.Meta{Title: "AI 组织沙盘", Icon: "orbit", LayoutMode: "blank"},
	}

	if err := upsertMenu(&menu); err != nil {
		global.GVA_LOG.Error("ai_org_sandbox 菜单注册失败", zap.Error(err), zap.String("menu", menuName))
		return
	}
	if err := ensureMenuForSuperAdmin(); err != nil {
		global.GVA_LOG.Warn("ai_org_sandbox 菜单授权补齐失败", zap.Error(err), zap.String("menu", menuName))
	}
}

func upsertMenu(menu *model.SysBaseMenu) error {
	var existing model.SysBaseMenu
	err := global.GVA_DB.Where("name = ?", menu.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return global.GVA_DB.Create(menu).Error
	}
	if err != nil {
		return err
	}

	updates := map[string]any{
		"parent_id": menu.ParentId,
		"path":      menu.Path,
		"component": menu.Component,
	}
	// layout_mode 属于插件的结构性契约（决定路由挂在 blankRoutes 还是 MainLayout 下），
	// 页面本身是整屏设计，被改回 main 会直接错版，所以这一项由插件持有。
	updates["layout_mode"] = menu.LayoutMode
	if existing.Sort == 0 {
		updates["sort"] = menu.Sort
	}
	return global.GVA_DB.Model(&existing).Updates(updates).Error
}

func ensureMenuForSuperAdmin() error {
	const superAdminAuthorityID = 888

	var auth model.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", superAdminAuthorityID).First(&auth).Error; err != nil {
		return err
	}

	var menu model.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", menuName).First(&menu).Error; err != nil {
		return err
	}

	var current []model.SysBaseMenu
	if err := global.GVA_DB.Model(&auth).Association("SysBaseMenus").Find(&current); err != nil {
		return err
	}
	for _, m := range current {
		if m.ID == menu.ID {
			return nil
		}
	}
	return global.GVA_DB.Model(&auth).Association("SysBaseMenus").Append([]model.SysBaseMenu{menu})
}
