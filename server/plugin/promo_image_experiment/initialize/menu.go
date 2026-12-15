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

// 本分支没有 utils.SyncMenuTrees，沿用 main_image_replicator / codex_bridge 的本地 upsert 写法。
// 待该工具函数合并进本分支后，这里应改为统一调用，不要长期保留两套。
var promoImageExperimentMenuNames = []string{
	"PromoImageExperiment",
	"PromoImageExperimentBoard",
	"PromoImageExperimentEvidence",
}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}

	// 带子菜单的父菜单自身 component 会被前端忽略，这里挂 RouterHolder 作为壳。
	parent := systemModel.SysBaseMenu{
		ParentId: 0, Path: "promoImageExperiment", Name: promoImageExperimentMenuNames[0], Hidden: false,
		Component: "components/layout/RouterHolder.tsx", Sort: 16,
		Meta: systemModel.Meta{Title: "推广图裂变", Icon: "flask-conical"},
	}
	children := []systemModel.SysBaseMenu{
		{Path: "board", Name: promoImageExperimentMenuNames[1], Hidden: false,
			Component: "plugins/promo-image-experiment/pages/promo-image-experiment-page.tsx", Sort: 1,
			Meta: systemModel.Meta{Title: "推广图实验", Icon: "target"}},
		{Path: "evidence", Name: promoImageExperimentMenuNames[2], Hidden: false,
			Component: "plugins/promo-image-experiment/pages/promo-image-evidence-page.tsx", Sort: 2,
			Meta: systemModel.Meta{Title: "证据库", Icon: "library"}},
	}

	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		parentID, err := upsertMenu(tx, parent, 0)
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
		global.GVA_LOG.Error("注册 promo_image_experiment 菜单失败", zap.Error(err))
		return
	}

	if err := grantMenusToSuperAdmin(); err != nil {
		global.GVA_LOG.Warn("补齐 promo_image_experiment 超级管理员菜单权限失败", zap.Error(err))
	}
}

// upsertMenu 只写插件自己负责的字段。
// 层级、排序、标题、图标属于后台编排范畴，管理员改过之后不该被插件重启覆盖回去——
// 但本分支尚无字段所有权机制，这里保持与同分支其它插件一致的行为，避免两套语义并存。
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

// grantMenusToSuperAdmin 菜单是全有或全无：漏一个，整批在超管那里都看不到。
func grantMenusToSuperAdmin() error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return fmt.Errorf("查询超级管理员角色失败: %w", err)
	}

	menus := make([]systemModel.SysBaseMenu, 0, len(promoImageExperimentMenuNames))
	if err := global.GVA_DB.Where("name IN ?", promoImageExperimentMenuNames).Find(&menus).Error; err != nil {
		return fmt.Errorf("查询插件菜单失败: %w", err)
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
