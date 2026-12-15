package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

type menuNode struct {
	Menu     model.SysBaseMenu
	Children []menuNode
}

func Menu(ctx context.Context) {
	_ = ctx
	if global.GVA_DB == nil {
		return
	}

	menus := []menuNode{
		{
			Menu: model.SysBaseMenu{
				ParentId:  0,
				Path:      "notification",
				Name:      "Notification",
				Hidden:    false,
				Component: "components/layout/RouterHolder.tsx",
				Sort:      7,
				Meta:      model.Meta{Title: "通知中心", Icon: "bell"},
			},
			Children: []menuNode{
				{
					Menu: model.SysBaseMenu{
						Path:      "channels",
						Name:      "NotificationChannels",
						Hidden:    false,
						Component: "plugins/notification/pages/notification-channel-page.tsx",
						Sort:      1,
						Meta:      model.Meta{Title: "渠道管理", Icon: "send"},
					},
				},
				{
					Menu: model.SysBaseMenu{
						Path:      "logs",
						Name:      "NotificationLogs",
						Hidden:    false,
						Component: "plugins/notification/pages/notification-log-page.tsx",
						Sort:      2,
						Meta:      model.Meta{Title: "通知记录", Icon: "scroll-text"},
					},
				},
			},
		},
	}

	if err := registerMenuTree(menus); err != nil {
		global.GVA_LOG.Error(fmt.Sprintf("Notification 菜单注册失败: %v", err))
		return
	}
	if err := ensureMenusForSuperAdmin(); err != nil {
		global.GVA_LOG.Warn(fmt.Sprintf("Notification 菜单授权补齐失败: %v", err))
	}
}

func registerMenuTree(trees []menuNode) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for i := range trees {
			if err := upsertMenuNode(tx, trees[i], 0); err != nil {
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
		return err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err = tx.Create(&menu).Error; err != nil {
			return err
		}
		existing = menu
	} else {
		// parent_id 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时设置)
		updates := map[string]interface{}{
			"path":      menu.Path,
			"name":      menu.Name,
			"hidden":    menu.Hidden,
			"component": menu.Component,
			"title":     menu.Title,
			"icon":      menu.Icon,
		}
		if existing.Sort == 0 {
			updates["sort"] = menu.Sort
		}
		if err = tx.Model(&existing).Updates(updates).Error; err != nil {
			return err
		}
	}

	for i := range node.Children {
		if err := upsertMenuNode(tx, node.Children[i], existing.ID); err != nil {
			return err
		}
	}
	return nil
}

func ensureMenusForSuperAdmin() error {
	const superAdminAuthorityID = 888

	var auth model.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", superAdminAuthorityID).First(&auth).Error; err != nil {
		return err
	}

	names := []string{"Notification", "NotificationChannels"}
	var menus []model.SysBaseMenu
	if err := global.GVA_DB.Where("name IN ?", names).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
	}

	var currentMenus []model.SysBaseMenu
	if err := global.GVA_DB.Model(&auth).Association("SysBaseMenus").Find(&currentMenus); err != nil {
		return err
	}
	currentMap := make(map[uint]struct{}, len(currentMenus))
	for _, m := range currentMenus {
		currentMap[m.ID] = struct{}{}
	}

	missing := make([]model.SysBaseMenu, 0)
	for _, m := range menus {
		if _, ok := currentMap[m.ID]; !ok {
			missing = append(missing, m)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return global.GVA_DB.Model(&auth).Association("SysBaseMenus").Append(missing)
}
