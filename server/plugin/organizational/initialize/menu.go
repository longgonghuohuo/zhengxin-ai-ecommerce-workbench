package initialize

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Menu(ctx context.Context) {
	entities := []model.SysBaseMenu{
		{
			ParentId:  0,
			Path:      "organizationalMenu",
			Name:      "organizationalMenu",
			Hidden:    false,
			Component: "components/layout/RouterHolder.tsx",
			Sort:      5,
			Meta:      model.Meta{Title: "组织架构管理", Icon: "graduation-cap"},
		},
		{
			ParentId:  0,
			Path:      "org",
			Name:      "org",
			Hidden:    false,
			Component: "plugins/organizational/pages/OrganizationalPage.tsx",
			Sort:      0,
			Meta:      model.Meta{Title: "组织架构", Icon: "users"},
		},
		{
			ParentId:  0,
			Path:      "syncAuthority",
			Name:      "syncAuthority",
			Hidden:    false,
			Component: "plugins/organizational/pages/SyncAuthorityPage.tsx",
			Sort:      1,
			Meta:      model.Meta{Title: "角色权限设置", Icon: "user"},
		},
		{
			ParentId:  0,
			Path:      "organization-points-management",
			Name:      "organizationPointsManagement",
			Hidden:    false,
			Component: "plugins/organizational/pages/organization-points-management-page.tsx",
			Sort:      2,
			Meta:      model.Meta{Title: "组织积分管理", Icon: "coins"},
		},
	}
	utils.RegisterMenus(entities...)

	// RegisterMenus 在任一菜单已存在时会整体跳过(已装库不会补新菜单),
	// 故插件迭代新增的菜单必须走 ensure 模式单独补种。
	ensureChildMenu(model.SysBaseMenu{
		Path:      "org",
		Name:      "org",
		Hidden:    false,
		Component: "plugins/organizational/pages/OrganizationalPage.tsx",
		Sort:      1,
		Meta:      model.Meta{Title: "组织架构", Icon: "users"},
	}, []uint{888, 8881})
	ensureChildMenu(model.SysBaseMenu{
		Path:      "organization-points-management",
		Name:      "organizationPointsManagement",
		Hidden:    false,
		Component: "plugins/organizational/pages/organization-points-management-page.tsx",
		Sort:      2,
		Meta:      model.Meta{Title: "组织积分管理", Icon: "coins"},
	}, []uint{888})
	ensureChildMenu(model.SysBaseMenu{
		Path:      "my-team",
		Name:      "myTeam",
		Hidden:    false,
		Component: "plugins/organizational/pages/my-team-page.tsx",
		Sort:      3,
		Meta:      model.Meta{Title: "我的团队", Icon: "users"},
	}, []uint{888, 8881})
	ensureChildMenu(model.SysBaseMenu{
		Path:      "api-call-price",
		Name:      "apiCallPrice",
		Hidden:    false,
		Component: "plugins/organizational/pages/api-call-price-page.tsx",
		Sort:      5,
		Meta:      model.Meta{Title: "接口计费配置", Icon: "receipt"},
	}, []uint{888})
	if err := retireEnterpriseMenus(ctx); err != nil {
		zap.L().Error("退役企业管理菜单失败", zap.Error(err))
	}
}

func retireEnterpriseMenus(ctx context.Context) error {
	db := global.GVA_DB.WithContext(ctx)
	menus := make([]model.SysBaseMenu, 0)
	if err := db.Where("name IN ?", []string{"EnterpriseWorkspace", "TenantManagement"}).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
	}
	menuIDs := make([]uint, 0, len(menus))
	for i := range menus {
		menuIDs = append(menuIDs, menus[i].ID)
	}
	if err := db.Model(&model.SysBaseMenu{}).Where("id IN ?", menuIDs).Update("hidden", true).Error; err != nil {
		return err
	}
	if err := db.Exec("DELETE FROM sys_authority_menus WHERE sys_base_menu_id IN ?", menuIDs).Error; err != nil {
		return err
	}
	return nil
}

// ensureChildMenu 保证 organizationalMenu 下存在指定子菜单,并把「父菜单+子菜单」授权给指定角色。
// 幂等:已存在的菜单/授权不重复插入。
func ensureChildMenu(menu model.SysBaseMenu, authorityIds []uint) {
	db := global.GVA_DB
	if db == nil {
		return
	}

	var parent model.SysBaseMenu
	if err := db.Where("name = ?", "organizationalMenu").First(&parent).Error; err != nil {
		zap.L().Warn("organizational 父菜单不存在,跳过子菜单补种", zap.String("menu", menu.Name), zap.Error(err))
		return
	}

	var existing model.SysBaseMenu
	err := db.Where("name = ?", menu.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		menu.ParentId = parent.ID
		if err := db.Create(&menu).Error; err != nil {
			zap.L().Error("补种菜单失败", zap.String("menu", menu.Name), zap.Error(err))
			return
		}
		existing = menu
		zap.L().Info("补种菜单成功", zap.String("menu", menu.Name), zap.Uint("id", existing.ID))
	} else if err != nil {
		zap.L().Error("查询菜单失败", zap.String("menu", menu.Name), zap.Error(err))
		return
	}

	if err := grantMenus(db, []model.SysBaseMenu{parent, existing}, authorityIds); err != nil {
		zap.L().Error("授权组织菜单失败", zap.String("menu", menu.Name), zap.Error(err))
	}
}

func grantMenus(db *gorm.DB, menus []model.SysBaseMenu, authorityIds []uint) error {
	for _, authorityId := range authorityIds {
		var authCount int64
		if err := db.Model(&model.SysAuthority{}).Where("authority_id = ?", authorityId).Count(&authCount).Error; err != nil {
			return err
		}
		if authCount == 0 {
			continue
		}
		for _, m := range menus {
			var cnt int64
			if err := db.Table("sys_authority_menus").
				Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", m.ID, authorityId).
				Count(&cnt).Error; err != nil {
				return err
			}
			if cnt == 0 {
				if err := db.Exec("INSERT INTO sys_authority_menus (sys_base_menu_id, sys_authority_authority_id) VALUES (?, ?)", m.ID, authorityId).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}
