package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type menuNode struct {
	Menu     model.SysBaseMenu
	Children []menuNode
}

var customerIntelligenceMenus = []menuNode{
	{
		Menu: model.SysBaseMenu{
			ParentId: 0, Path: "customerIntelligence", Name: "CustomerIntelligence", Hidden: false,
			Component: "components/layout/RouterHolder.tsx", Sort: 18,
			Meta: model.Meta{Title: "客户情报台", Icon: "contact-round"},
		},
		Children: []menuNode{
			{Menu: model.SysBaseMenu{Path: "customers", Name: "CustomerIntelligenceCustomers", Hidden: false, Component: "plugins/customer-intelligence/pages/customer-list-page.tsx", Sort: 1, Meta: model.Meta{Title: "客户列表", Icon: "users"}}},
			{Menu: model.SysBaseMenu{Path: "detail", Name: "CustomerIntelligenceDetail", Hidden: true, Component: "plugins/customer-intelligence/pages/customer-detail-page.tsx", Sort: 2, Meta: model.Meta{Title: "客户详情", Icon: "contact"}}},
			{Menu: model.SysBaseMenu{Path: "operations", Name: "CustomerIntelligenceOperations", Hidden: false, Component: "plugins/customer-intelligence/pages/customer-operations-page.tsx", Sort: 3, Meta: model.Meta{Title: "资料检索与待匹配会议", Icon: "search"}}},
			{Menu: model.SysBaseMenu{Path: "managers", Name: "CustomerIntelligenceManagers", Hidden: false, Component: "plugins/customer-intelligence/pages/customer-manager-page.tsx", Sort: 4, Meta: model.Meta{Title: "客户经理管理", Icon: "user-round-cog"}}},
			{Menu: model.SysBaseMenu{Path: "health", Name: "CustomerIntelligenceHealth", Hidden: false, Component: "plugins/customer-intelligence/pages/data-health-page.tsx", Sort: 5, Meta: model.Meta{Title: "数据健康", Icon: "heart-pulse"}}},
		},
	},
}

func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := registerMenuTree(customerIntelligenceMenus); err != nil {
		global.GVA_LOG.Error("客户情报台菜单注册失败", zap.Error(err))
		return
	}
	if err := ensureMenusForAuthorities(); err != nil {
		global.GVA_LOG.Warn("客户情报台菜单授权补齐失败", zap.Error(err))
	}
}

func registerMenuTree(trees []menuNode) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, tree := range trees {
			if err := upsertMenuNode(tx, tree, 0); err != nil {
				return err
			}
		}
		return nil
	})
}

func upsertMenuNode(tx *gorm.DB, node menuNode, parentID uint) error {
	menu := node.Menu
	menu.ParentId = parentID
	var existing model.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询菜单 %s 失败: %w", menu.Name, err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&menu).Error; err != nil {
			return fmt.Errorf("创建菜单 %s 失败: %w", menu.Name, err)
		}
		existing = menu
	} else {
		updates := map[string]any{
			"path": menu.Path, "name": menu.Name, "hidden": menu.Hidden,
			"component": menu.Component, "title": menu.Title, "icon": menu.Icon,
		}
		if existing.Sort == 0 {
			updates["sort"] = menu.Sort
		}
		if err := tx.Model(&existing).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
		}
	}
	for _, child := range node.Children {
		if err := upsertMenuNode(tx, child, existing.ID); err != nil {
			return err
		}
	}
	return nil
}

func ensureMenusForAuthorities() error {
	var authorities []model.SysAuthority
	if err := global.GVA_DB.Find(&authorities).Error; err != nil {
		return fmt.Errorf("查询组织角色失败: %w", err)
	}
	if len(authorities) == 0 {
		return fmt.Errorf("未找到可授权的组织角色")
	}
	names := []string{"CustomerIntelligence", "CustomerIntelligenceCustomers", "CustomerIntelligenceDetail", "CustomerIntelligenceOperations", "CustomerIntelligenceManagers", "CustomerIntelligenceHealth"}
	menus := make([]model.SysBaseMenu, 0)
	if err := global.GVA_DB.Where("name IN ?", names).Find(&menus).Error; err != nil {
		return fmt.Errorf("查询客户情报台菜单失败: %w", err)
	}
	if len(menus) == 0 {
		return fmt.Errorf("客户情报台菜单注册后未能回读")
	}
	allowed := customerIntelligenceAuthorityIDs(authorities)
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for i := range authorities {
			authority := &authorities[i]
			if _, ok := allowed[authority.AuthorityId]; !ok {
				if err := tx.Model(authority).Association("SysBaseMenus").Delete(menus); err != nil {
					return fmt.Errorf("移除角色 %d 客户情报台菜单失败: %w", authority.AuthorityId, err)
				}
				continue
			}

			currentMenus := make([]model.SysBaseMenu, 0)
			if err := tx.Model(authority).Association("SysBaseMenus").Find(&currentMenus); err != nil {
				return fmt.Errorf("回读角色 %d 菜单权限失败: %w", authority.AuthorityId, err)
			}
			currentSet := make(map[uint]struct{}, len(currentMenus))
			for _, menu := range currentMenus {
				currentSet[menu.ID] = struct{}{}
			}
			missing := make([]model.SysBaseMenu, 0)
			for _, menu := range menus {
				if _, ok := currentSet[menu.ID]; !ok {
					missing = append(missing, menu)
				}
			}
			if len(missing) > 0 {
				if err := tx.Model(authority).Association("SysBaseMenus").Append(missing); err != nil {
					return fmt.Errorf("补齐角色 %d 菜单权限失败: %w", authority.AuthorityId, err)
				}
			}
		}
		return nil
	})
}
