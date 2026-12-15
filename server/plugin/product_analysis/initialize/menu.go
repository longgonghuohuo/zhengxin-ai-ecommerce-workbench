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

const (
	productAnalysisMenuName      = "ProductAnalysis"
	productAnalysisMenuComponent = "plugins/product-analysis/pages/product-analysis-page.tsx"
	productAnalysisParentName    = "AiGen"
)

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	menu := systemModel.SysBaseMenu{
		ParentId:  0,
		Path:      "product-analysis",
		Name:      productAnalysisMenuName,
		Hidden:    false,
		Component: productAnalysisMenuComponent,
		Sort:      14,
		Meta:      systemModel.Meta{Title: "产品分析助手", Icon: "chart-no-axes-combined"},
	}
	var stored systemModel.SysBaseMenu
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var parent systemModel.SysBaseMenu
		if err := tx.Where("name = ?", productAnalysisParentName).First(&parent).Error; err != nil {
			return fmt.Errorf("查询 %s 父菜单失败: %w", productAnalysisParentName, err)
		}
		menu.ParentId = parent.ID

		err := tx.Where("name = ?", menu.Name).First(&stored).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := tx.Create(&menu).Error; err != nil {
				return fmt.Errorf("创建 product_analysis 菜单失败: %w", err)
			}
			stored = menu
			return nil
		case err != nil:
			return fmt.Errorf("查询 product_analysis 菜单失败: %w", err)
		}

		updates := map[string]any{
			"parent_id": menu.ParentId, "path": menu.Path,
			"component": menu.Component, "hidden": menu.Hidden,
			"title": menu.Title, "icon": menu.Icon,
		}
		if err := tx.Model(&stored).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新 product_analysis 菜单失败: %w", err)
		}
		return nil
	})
	if err != nil {
		global.GVA_LOG.Error("注册 product_analysis 菜单失败", zap.Error(err))
		return
	}
	if err := grantMenuToSuperAdmin(stored.ID); err != nil {
		global.GVA_LOG.Warn("补齐 product_analysis 超级管理员菜单权限失败", zap.Error(err))
	}
}

func grantMenuToSuperAdmin(menuID uint) error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return fmt.Errorf("查询超级管理员角色失败: %w", err)
	}
	var menu systemModel.SysBaseMenu
	if err := global.GVA_DB.First(&menu, menuID).Error; err != nil {
		return fmt.Errorf("查询产品分析菜单失败: %w", err)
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
