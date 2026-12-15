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
	// 顶层菜单：本站「AI生成」分组已被移除，同类出图插件(电商主图/亚马逊作图/爆款短视频)
	// 都是顶层入口。挂到不存在的父级下会导致侧边栏完全看不到，故与同类保持一致。
	// Sort 17 紧随「爆款短视频」(16)，落在出图类插件那一簇。
	menu := systemModel.SysBaseMenu{
		ParentId: 0,
		Path:     "style-clone", Name: "StyleClone", Hidden: false,
		Component: "plugins/style-clone/pages/style-clone-page.tsx", Sort: 17,
		Meta: systemModel.Meta{Title: "风格复制·批量出图", Icon: "copy"},
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		_, err := upsertMenu(tx, menu, 0)
		return err
	}); err != nil {
		global.GVA_LOG.Error("注册 style_clone 菜单失败", zap.Error(err))
		return
	}
	// 与 Casbin 同口径：全员可见，否则接口开了菜单却看不到，等于没上架
	if err := grantMenusToAllAuthorities([]string{"StyleClone"}); err != nil {
		global.GVA_LOG.Warn("补齐 style_clone 菜单权限失败: " + err.Error())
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
	// 该插件是独立顶层工作台。历史版本曾挂在视觉资产中心下，必须同步层级和排序，
	// 否则动态路由会变成 /visual-assets/style-clone，原有 /style-clone 入口刷新后失效。
	updates := map[string]any{
		"parent_id": menu.ParentId, "sort": menu.Sort,
		"path": menu.Path, "component": menu.Component,
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

func grantMenusToAllAuthorities(names []string) error {
	menus := make([]systemModel.SysBaseMenu, 0)
	if err := global.GVA_DB.Where("name IN ?", names).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
	}
	authorities := make([]systemModel.SysAuthority, 0)
	if err := global.GVA_DB.Find(&authorities).Error; err != nil {
		return err
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, authority := range authorities {
			for _, menu := range menus {
				var count int64
				if err := tx.Table("sys_authority_menus").
					Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menu.ID, authority.AuthorityId).
					Count(&count).Error; err != nil {
					return fmt.Errorf("检查角色 %d 的菜单 %s 权限失败: %w", authority.AuthorityId, menu.Name, err)
				}
				if count > 0 {
					continue
				}
				if err := tx.Exec(
					"INSERT INTO sys_authority_menus (sys_base_menu_id, sys_authority_authority_id) VALUES (?, ?)",
					menu.ID,
					authority.AuthorityId,
				).Error; err != nil {
					return fmt.Errorf("授予角色 %d 菜单 %s 失败: %w", authority.AuthorityId, menu.Name, err)
				}
			}
		}
		return nil
	})
}
