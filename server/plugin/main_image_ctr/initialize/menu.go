package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Menu 把「主图点击率预测」挂到 ai_image_gen 的「AI生成」(AiGen) 菜单组下:
// 工作台是可见菜单,点击即预测;诊断历史注册为隐藏菜单,路由可达但不占菜单位。
// AiGen 不存在(如被禁用)时回退为自建父菜单,保证插件独立可用。
func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	children := []systemModel.SysBaseMenu{
		{Path: "main-image-ctr", Name: "MainImageCTR", Hidden: false,
			Component: "plugins/main-image-ctr/pages/main-image-ctr-page.tsx", Sort: 7,
			Meta: systemModel.Meta{Title: "主图点击率预测", Icon: "mouse-pointer-click"}},
		{Path: "main-image-ctr-history", Name: "MainImageCTRHistory", Hidden: true,
			Component: "plugins/main-image-ctr/pages/main-image-ctr-history-page.tsx", Sort: 8,
			Meta: systemModel.Meta{Title: "诊断历史", Icon: "history"}},
	}
	// 父菜单一并授权:兜底自建 AiGen 时若不授权父级,整棵子树在菜单树里成为孤儿
	grantNames := []string{"AiGen", "MainImageCTR", "MainImageCTRHistory"}

	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parentID, err := resolveParentMenuID(tx)
		if err != nil {
			return err
		}
		for _, child := range children {
			if _, err := upsertMenu(tx, child, parentID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		global.GVA_LOG.Error("注册 main_image_ctr 菜单失败", zap.Error(err))
		return
	}
	for _, authorityID := range []uint{888, 8881, 9527} {
		if err := grantMenusToAuthority(grantNames, authorityID); err != nil {
			global.GVA_LOG.Warn("补齐 main_image_ctr 菜单权限失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
}

// resolveParentMenuID 优先复用 ai_image_gen 的 AiGen 父菜单;缺席时按同名同路径自建,
// ai_image_gen 之后重新启用时会按 Name upsert 收敛到同一行,不会产生重复的 ai-gen 顶级菜单。
func resolveParentMenuID(tx *gorm.DB) (uint, error) {
	var parent systemModel.SysBaseMenu
	err := tx.Where("name = ?", "AiGen").First(&parent).Error
	if err == nil {
		return parent.ID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, fmt.Errorf("查询 AiGen 父菜单失败: %w", err)
	}
	fallback := systemModel.SysBaseMenu{
		ParentId: 0, Path: "ai-gen", Name: "AiGen", Hidden: false,
		Component: "components/layout/RouterHolder.tsx", Sort: 72,
		Meta: systemModel.Meta{Title: "AI生成", Icon: "sparkle"},
	}
	return upsertMenu(tx, fallback, 0)
}

func upsertMenu(tx *gorm.DB, menu systemModel.SysBaseMenu, parentID uint) (uint, error) {
	menu.ParentId = parentID
	var existing systemModel.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&menu).Error; err != nil {
			return 0, fmt.Errorf("创建菜单 %s 失败: %w", menu.Name, err)
		}
		return menu.ID, nil
	}
	if err != nil {
		return 0, fmt.Errorf("查询菜单 %s 失败: %w", menu.Name, err)
	}
	// parent_id/sort 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时给默认值)
	updates := map[string]any{
		"path": menu.Path, "component": menu.Component,
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

func grantMenusToAuthority(names []string, authorityID uint) error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", authorityID).First(&authority).Error; err != nil {
		return err
	}
	menus := make([]systemModel.SysBaseMenu, 0)
	if err := global.GVA_DB.Where("name IN ?", names).Find(&menus).Error; err != nil {
		return err
	}
	association := global.GVA_DB.Model(&authority).Association("SysBaseMenus")
	if association.Error != nil {
		return association.Error
	}
	assigned := make([]systemModel.SysBaseMenu, 0)
	if err := association.Find(&assigned); err != nil {
		return err
	}
	assignedIDs := make(map[uint]struct{}, len(assigned))
	for _, menu := range assigned {
		assignedIDs[menu.ID] = struct{}{}
	}
	missing := make([]systemModel.SysBaseMenu, 0, len(menus))
	for _, menu := range menus {
		if _, exists := assignedIDs[menu.ID]; !exists {
			missing = append(missing, menu)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return association.Append(missing)
}
