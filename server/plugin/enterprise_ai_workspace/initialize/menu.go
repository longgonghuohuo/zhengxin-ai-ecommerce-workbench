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

const workspaceMenuName = "EnterpriseAIWorkspace"

func workspaceMenu() systemModel.SysBaseMenu {
	return systemModel.SysBaseMenu{
		ParentId:  0,
		Path:      "enterpriseWorkspace",
		Name:      workspaceMenuName,
		Hidden:    false,
		Component: "plugins/enterprise-ai-workspace/pages/enterprise-ai-workspace-page.tsx",
		Sort:      1,
		Meta: systemModel.Meta{
			Title: "企业 AI 工作台",
			Icon:  "sparkles",
			// DefaultMenu 已移交对话中心(AgentChat)：全站默认首页是对话中心，见 agent/initialize/menu.go。
			DefaultMenu: false,
		},
	}
}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}

	menu, err := upsertWorkspaceMenu(global.GVA_DB, workspaceMenu())
	if err != nil {
		global.GVA_LOG.Error("注册 enterprise_ai_workspace 菜单失败", zap.Error(err))
		return
	}
	if err := grantWorkspaceMenuToSuperAdmin(menu); err != nil {
		global.GVA_LOG.Warn("补齐 enterprise_ai_workspace 超级管理员菜单权限失败", zap.Error(err))
	}
}

func upsertWorkspaceMenu(tx *gorm.DB, menu systemModel.SysBaseMenu) (systemModel.SysBaseMenu, error) {
	var existing systemModel.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&menu).Error; err != nil {
			return systemModel.SysBaseMenu{}, fmt.Errorf("创建菜单 %s 失败: %w", menu.Name, err)
		}
		return menu, nil
	}
	if err != nil {
		return systemModel.SysBaseMenu{}, fmt.Errorf("查询菜单 %s 失败: %w", menu.Name, err)
	}

	updates := map[string]any{
		"parent_id":    menu.ParentId,
		"path":         menu.Path,
		"component":    menu.Component,
		"hidden":       menu.Hidden,
		"sort":         menu.Sort,
		"title":        menu.Title,
		"icon":         menu.Icon,
		"default_menu": menu.DefaultMenu,
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return systemModel.SysBaseMenu{}, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	menu.ID = existing.ID
	return menu, nil
}

func grantWorkspaceMenuToSuperAdmin(menu systemModel.SysBaseMenu) error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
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
	for _, existing := range assigned {
		if existing.ID == menu.ID {
			return nil
		}
	}
	return association.Append(&menu)
}
