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

const detailPageGeneratorMenuName = "DetailPageGenerator"

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	menu := systemModel.SysBaseMenu{
		ParentId: 0, Path: "detailPageGenerator", Name: detailPageGeneratorMenuName, Hidden: false,
		Component: "plugins/detail-page-generator/pages/detail-page-generator-page.tsx", Sort: 13,
		Meta: systemModel.Meta{Title: "详情页生成器", Icon: "images"},
	}
	var stored systemModel.SysBaseMenu
	err := global.GVA_DB.Where("name = ?", menu.Name).First(&stored).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		if err := global.GVA_DB.Create(&menu).Error; err != nil {
			global.GVA_LOG.Error("创建 detail_page_generator 菜单失败", zap.Error(err))
			return
		}
		stored = menu
	case err != nil:
		global.GVA_LOG.Error("查询 detail_page_generator 菜单失败", zap.Error(err))
		return
	default:
		// parent_id/sort 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时给默认值)
		updates := map[string]any{
			"path": menu.Path, "component": menu.Component,
			"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
		}
		if err := global.GVA_DB.Model(&stored).Updates(updates).Error; err != nil {
			global.GVA_LOG.Error("更新 detail_page_generator 菜单失败", zap.Error(err))
			return
		}
	}
	for _, authorityID := range []uint{888, 8881, 9527} {
		if err := grantMenuToAuthority(stored.ID, authorityID); err != nil {
			global.GVA_LOG.Warn("补齐 detail_page_generator 菜单权限失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
}

func grantMenuToAuthority(menuID, authorityID uint) error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", authorityID).First(&authority).Error; err != nil {
		return fmt.Errorf("查询角色失败: %w", err)
	}
	var menu systemModel.SysBaseMenu
	if err := global.GVA_DB.First(&menu, menuID).Error; err != nil {
		return fmt.Errorf("查询详情页生成器菜单失败: %w", err)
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
