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

var capabilityLibraryMenuNames = []string{
	"CapabilityLibrary",
	"CapabilityLibraryAssets",
	"CapabilityLibraryClientPlans",
}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	parent := systemModel.SysBaseMenu{
		ParentId: 0, Path: "capabilityLibrary", Name: "CapabilityLibrary", Hidden: false,
		Component: "components/layout/RouterHolder.tsx", Sort: 15,
		Meta: systemModel.Meta{Title: "智能体能力库", Icon: "library"},
	}
	children := []systemModel.SysBaseMenu{
		{Path: "library", Name: "CapabilityLibraryAssets", Hidden: false,
			Component: "plugins/capability-library/pages/capability-library-page.tsx", Sort: 1,
			Meta: systemModel.Meta{Title: "能力库", Icon: "library-big"}},
		{Path: "plans", Name: "CapabilityLibraryClientPlans", Hidden: false,
			Component: "plugins/capability-library/pages/client-plan-page.tsx", Sort: 2,
			Meta: systemModel.Meta{Title: "客户方案", Icon: "clipboard-list"}},
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parentID, err := upsertCapabilityMenu(tx, parent, 0)
		if err != nil {
			return err
		}
		for _, child := range children {
			if _, err := upsertCapabilityMenu(tx, child, parentID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		global.GVA_LOG.Error("注册 capability_library 菜单失败", zap.Error(err))
		return
	}
	if err := grantCapabilityMenusToSuperAdmin(); err != nil {
		global.GVA_LOG.Warn("补齐 capability_library 超级管理员菜单权限失败", zap.Error(err))
	}
}

func upsertCapabilityMenu(tx *gorm.DB, menu systemModel.SysBaseMenu, parentID uint) (uint, error) {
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
	updates := map[string]any{
		"parent_id": parentID, "path": menu.Path, "component": menu.Component,
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
	}
	if existing.Sort == 0 {
		updates["sort"] = menu.Sort
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

func grantCapabilityMenusToSuperAdmin() error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return err
	}
	menus := make([]systemModel.SysBaseMenu, 0)
	if err := global.GVA_DB.Where("name IN ?", capabilityLibraryMenuNames).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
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
