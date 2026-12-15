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
	// Update the old admin menu first so its former /annotation-agent path is
	// released before the new conversation entry is created.
	menus := []struct {
		menu         systemModel.SysBaseMenu
		authorityIDs []uint
	}{
		{
			menu: systemModel.SysBaseMenu{
				ParentId: 0, Path: "annotation-agent/manage", Name: "AnnotationAgentAdmin", Hidden: true,
				Component: "plugins/annotation-agent/pages/annotation-agent-admin-page.tsx", Sort: 77,
				Meta: systemModel.Meta{Title: "批注式智能体管理", Icon: "settings"},
			},
			authorityIDs: []uint{888, 8881},
		},
		{
			menu: systemModel.SysBaseMenu{
				ParentId: 0, Path: "annotation-agent", Name: "AnnotationAgentChat", Hidden: false,
				Component: "plugins/annotation-agent/pages/annotation-agent-chat-page.tsx", Sort: 76,
				Meta: systemModel.Meta{Title: "批注式智能体", Icon: "message-square-text"},
			},
			authorityIDs: []uint{888, 8881, 9527},
		},
	}
	for _, item := range menus {
		if err := upsertAnnotationMenu(item.menu); err != nil {
			global.GVA_LOG.Error("注册批注式智能体菜单失败", zap.String("name", item.menu.Name), zap.Error(err))
			return
		}
		for _, authorityID := range item.authorityIDs {
			if err := grantAnnotationMenu(item.menu.Name, authorityID); err != nil {
				global.GVA_LOG.Warn("补齐批注式智能体菜单权限失败", zap.String("name", item.menu.Name), zap.Uint("authorityID", authorityID), zap.Error(err))
			}
		}
	}
	if err := revokeAnnotationMenu("AnnotationAgentAdmin", 9527); err != nil {
		global.GVA_LOG.Warn("收紧批注式智能体管理菜单权限失败", zap.Uint("authorityID", 9527), zap.Error(err))
	}
}

func upsertAnnotationMenu(menu systemModel.SysBaseMenu) error {
	var existing systemModel.SysBaseMenu
	err := global.GVA_DB.Where("name = ?", menu.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := global.GVA_DB.Create(&menu).Error; err != nil {
			return fmt.Errorf("创建菜单失败: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("查询菜单失败: %w", err)
	} else {
		menu.ID = existing.ID
		if err := global.GVA_DB.Model(&existing).Updates(map[string]any{
			"parent_id": menu.ParentId, "path": menu.Path, "component": menu.Component,
			"hidden": menu.Hidden, "sort": menu.Sort, "title": menu.Title, "icon": menu.Icon,
		}).Error; err != nil {
			return fmt.Errorf("更新菜单失败: %w", err)
		}
	}
	return nil
}

func grantAnnotationMenu(name string, authorityID uint) error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", authorityID).First(&authority).Error; err != nil {
		return err
	}
	var menu systemModel.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", name).First(&menu).Error; err != nil {
		return err
	}
	association := global.GVA_DB.Model(&authority).Association("SysBaseMenus")
	if association.Error != nil {
		return association.Error
	}
	if err := association.Append(&menu); err != nil {
		return fmt.Errorf("授权菜单失败: %w", err)
	}
	return nil
}

func revokeAnnotationMenu(name string, authorityID uint) error {
	var menu systemModel.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", name).First(&menu).Error; err != nil {
		return err
	}
	return global.GVA_DB.Exec(
		"DELETE FROM sys_authority_menus WHERE sys_base_menu_id = ? AND sys_authority_authority_id = ?",
		menu.ID, authorityID,
	).Error
}
