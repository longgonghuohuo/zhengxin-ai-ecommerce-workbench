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

var lowAngleMenuNames = []string{"MainImageReplicator", "LowAngleFashion"}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	parent := systemModel.SysBaseMenu{ParentId: 0, Path: "mainImageReplicator", Name: "MainImageReplicator", Component: "components/layout/RouterHolder.tsx", Sort: 15, Meta: systemModel.Meta{Title: "电商图片", Icon: "images"}}
	child := systemModel.SysBaseMenu{Path: "lowAngle", Name: "LowAngleFashion", Component: "plugins/low-angle-fashion/pages/low-angle-fashion-page.tsx", Sort: 4, Meta: systemModel.Meta{Title: "低角度时尚广告照片", Icon: "sparkles"}}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		pid, err := upsertMenu(tx, parent, 0)
		if err != nil {
			return err
		}
		_, err = upsertMenu(tx, child, pid)
		return err
	}); err != nil {
		global.GVA_LOG.Error("注册低角度时尚广告照片菜单失败", zap.Error(err))
		return
	}
	if err := grantMenusToSuperAdmin(); err != nil {
		global.GVA_LOG.Error("补齐低角度时尚广告照片超管菜单失败", zap.Error(err))
	}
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
	updates := map[string]any{
		"parent_id": parentID, "path": menu.Path, "component": menu.Component,
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon, "sort": menu.Sort,
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

func grantMenusToSuperAdmin() error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return fmt.Errorf("查询超级管理员角色失败: %w", err)
	}
	menus := make([]systemModel.SysBaseMenu, 0, len(lowAngleMenuNames))
	if err := global.GVA_DB.Where("name IN ?", lowAngleMenuNames).Find(&menus).Error; err != nil {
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
