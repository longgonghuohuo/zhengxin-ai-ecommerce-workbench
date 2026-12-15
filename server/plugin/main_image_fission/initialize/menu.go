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

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	menu := systemModel.SysBaseMenu{
		Path: "main-image-fission", Name: "MainImageFission", Hidden: false,
		Component: "plugins/main-image-fission/pages/main-image-fission-page.tsx", Sort: 9,
		Meta: systemModel.Meta{Title: "爆款主图裂变", Icon: "wand-sparkles"},
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parentID, err := resolveParentMenuID(tx)
		if err != nil {
			return err
		}
		_, err = upsertMenu(tx, menu, parentID)
		return err
	}); err != nil {
		global.GVA_LOG.Error("注册 main_image_fission 菜单失败", zap.Error(err))
		return
	}
	if err := grantMenusToAuthority([]string{"AiGen", "MainImageFission"}, 888); err != nil {
		global.GVA_LOG.Warn("补齐 main_image_fission 菜单权限失败", zap.Uint("authorityID", 888), zap.Error(err))
	}
}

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
	// parent_id/sort 由管理员在菜单管理中维护；只在首次创建时使用默认值。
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
	for _, item := range assigned {
		assignedIDs[item.ID] = struct{}{}
	}
	missing := make([]systemModel.SysBaseMenu, 0, len(menus))
	for _, item := range menus {
		if _, exists := assignedIDs[item.ID]; !exists {
			missing = append(missing, item)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return association.Append(missing)
}
