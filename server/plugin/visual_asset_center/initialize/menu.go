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
	grantNames := []string{"VisualAssetCenter", "VisualAssetProducts", "VisualAssetProductDetail", "MainImageCTR", "MainImageCTRWorkspace", "MainImageCTRHistory"}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parentID, err := upsertVisualAssetMenu(tx, systemModel.SysBaseMenu{
			ParentId: 0, Path: "visual-assets", Name: "VisualAssetCenter", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 69,
			Meta: systemModel.Meta{Title: "企业视觉资产中心", Icon: "images"},
		}, 0)
		if err != nil {
			return err
		}
		children := []systemModel.SysBaseMenu{
			{Path: "products", Name: "VisualAssetProducts", Hidden: false,
				Component: "plugins/visual-asset-center/pages/product-library-page.tsx", Sort: 1,
				Meta: systemModel.Meta{Title: "商品资产库", Icon: "package-open"}},
			{Path: "product-detail", Name: "VisualAssetProductDetail", Hidden: true,
				Component: "plugins/visual-asset-center/pages/product-detail-page.tsx", Sort: 2,
				Meta: systemModel.Meta{Title: "商品视觉资产", Icon: "image"}},
		}
		for _, child := range children {
			if _, err := upsertVisualAssetMenu(tx, child, parentID); err != nil {
				return err
			}
		}
		ctrParentID, err := upsertVisualAssetMenu(tx, systemModel.SysBaseMenu{
			Path: "main-image-ctr", Name: "MainImageCTR", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 3,
			Meta: systemModel.Meta{Title: "主图CTR诊断", Icon: "mouse-pointer-click"},
		}, parentID)
		if err != nil {
			return err
		}
		ctrChildren := []systemModel.SysBaseMenu{
			{Path: "workspace", Name: "MainImageCTRWorkspace", Hidden: false,
				Component: "plugins/main-image-ctr/pages/main-image-ctr-page.tsx", Sort: 1,
				Meta: systemModel.Meta{Title: "CTR工作台", Icon: "scan-search"}},
			{Path: "history", Name: "MainImageCTRHistory", Hidden: true,
				Component: "plugins/main-image-ctr/pages/main-image-ctr-history-page.tsx", Sort: 2,
				Meta: systemModel.Meta{Title: "CTR诊断历史", Icon: "history"}},
		}
		for _, child := range ctrChildren {
			if _, err := upsertVisualAssetMenu(tx, child, ctrParentID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		global.GVA_LOG.Error("注册 visual_asset_center 菜单失败", zap.Error(err))
		return
	}
	for _, authorityID := range []uint{888, 8881, 9527} {
		if err := grantVisualAssetMenus(grantNames, authorityID); err != nil {
			global.GVA_LOG.Warn("补齐 visual_asset_center 菜单权限失败", zap.Uint("authorityID", authorityID), zap.Error(err))
		}
	}
}

func upsertVisualAssetMenu(tx *gorm.DB, menu systemModel.SysBaseMenu, parentID uint) (uint, error) {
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
	if err := tx.Model(&existing).Updates(map[string]any{
		"path": menu.Path, "component": menu.Component,
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
	}).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

func grantVisualAssetMenus(names []string, authorityID uint) error {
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
	missing := make([]systemModel.SysBaseMenu, 0)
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
