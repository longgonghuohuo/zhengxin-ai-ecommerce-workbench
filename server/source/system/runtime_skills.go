package system

import (
	"fmt"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	sysModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

var runtimeSkillApis = []sysModel.SysApi{
	{ApiGroup: "技能库", Method: "GET", Path: "/skills/getTools", Description: "获取技能工具列表"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getSkillList", Description: "获取技能列表"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getSkillDetail", Description: "获取技能详情"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveSkill", Description: "保存技能"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/deleteSkill", Description: "删除技能"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/createScript", Description: "创建技能脚本"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getScript", Description: "读取技能脚本"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveScript", Description: "保存技能脚本"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/createResource", Description: "创建技能资源"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getResource", Description: "读取技能资源"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveResource", Description: "保存技能资源"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/createReference", Description: "创建技能参考"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getReference", Description: "读取技能参考"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveReference", Description: "保存技能参考"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/createTemplate", Description: "创建技能模板"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getTemplate", Description: "读取技能模板"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveTemplate", Description: "保存技能模板"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/getGlobalConstraint", Description: "获取全局约束"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/saveGlobalConstraint", Description: "保存全局约束"},
	{ApiGroup: "技能库", Method: "POST", Path: "/skills/packageSkill", Description: "打包技能"},
}

var runtimeSkillPolicies = []adapter.CasbinRule{
	{Ptype: "p", V0: "888", V1: "/skills/getTools", V2: "GET"},
	{Ptype: "p", V0: "888", V1: "/skills/getSkillList", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getSkillDetail", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveSkill", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/deleteSkill", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/createScript", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getScript", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveScript", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/createResource", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getResource", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveResource", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/createReference", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getReference", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveReference", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/createTemplate", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getTemplate", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveTemplate", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/getGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/saveGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "888", V1: "/skills/packageSkill", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getTools", V2: "GET"},
	{Ptype: "p", V0: "8881", V1: "/skills/getSkillList", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getSkillDetail", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveSkill", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/deleteSkill", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/createScript", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getScript", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveScript", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/createResource", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getResource", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveResource", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/createReference", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getReference", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveReference", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/createTemplate", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getTemplate", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveTemplate", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/getGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/saveGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "8881", V1: "/skills/packageSkill", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getTools", V2: "GET"},
	{Ptype: "p", V0: "9528", V1: "/skills/getSkillList", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getSkillDetail", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveSkill", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/deleteSkill", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/createScript", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getScript", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveScript", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/createResource", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getResource", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveResource", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/createReference", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getReference", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveReference", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/createTemplate", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getTemplate", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveTemplate", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/getGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/saveGlobalConstraint", V2: "POST"},
	{Ptype: "p", V0: "9528", V1: "/skills/packageSkill", V2: "POST"},
}

func EnsureSkillsRuntimeMigration() error {
	if global.GVA_DB == nil {
		return nil
	}

	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := ensureRuntimeApis(tx, runtimeSkillApis); err != nil {
			return err
		}
		if err := ensureRuntimePolicies(tx, runtimeSkillPolicies); err != nil {
			return err
		}
		if err := ensureRuntimeSkillMenu(tx); err != nil {
			return err
		}
		if err := ensureRuntimeMcpMenuPath(tx); err != nil {
			return err
		}
		return nil
	})
}

func ensureRuntimeApis(tx *gorm.DB, apis []sysModel.SysApi) error {
	for _, api := range apis {
		var existing sysModel.SysApi
		err := tx.Where("path = ? AND method = ?", api.Path, api.Method).First(&existing).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				if createErr := tx.Create(&api).Error; createErr != nil {
					return createErr
				}
				continue
			}
			return err
		}

		if updateErr := tx.Model(&existing).Updates(map[string]interface{}{
			"api_group":   api.ApiGroup,
			"description": api.Description,
		}).Error; updateErr != nil {
			return updateErr
		}
	}
	return nil
}

func ensureRuntimePolicies(tx *gorm.DB, policies []adapter.CasbinRule) error {
	for _, policy := range policies {
		var count int64
		if err := tx.Model(&adapter.CasbinRule{}).
			Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", policy.Ptype, policy.V0, policy.V1, policy.V2).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := tx.Create(&policy).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureRuntimeSkillMenu(tx *gorm.DB) error {
	var parent sysModel.SysBaseMenu
	if err := tx.Where("name = ?", "systemTools").First(&parent).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	menu := sysModel.SysBaseMenu{
		MenuLevel: 1,
		ParentId:  parent.ID,
		Path:      "skills",
		Name:      "skills",
		Hidden:    false,
		Component: "features/skills/pages/SkillsPage.tsx",
		Sort:      7,
		Meta: sysModel.Meta{
			Title: "技能库",
			Icon:  "book-open",
		},
	}

	var existing sysModel.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			if createErr := tx.Create(&menu).Error; createErr != nil {
				return createErr
			}
			existing = menu
		} else {
			return err
		}
	} else {
		// parent_id/sort 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时给默认值)
		updates := map[string]interface{}{
			"menu_level": 1,
			"path":       menu.Path,
			"hidden":     menu.Hidden,
			"component":  menu.Component,
			"title":      menu.Title,
			"icon":       menu.Icon,
		}
		if updateErr := tx.Model(&existing).Updates(updates).Error; updateErr != nil {
			return updateErr
		}
	}

	return ensureMenuAuthorities(tx, fmt.Sprint(existing.ID), []string{"888", "8881", "9528"})
}

func ensureRuntimeMcpMenuPath(tx *gorm.DB) error {
	var existing sysModel.SysBaseMenu
	err := tx.Where("name = ?", "McpServerList").First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	return tx.Model(&existing).Update("component", "plugins/agent/pages/mcp-server-list.tsx").Error
}

func ensureMenuAuthorities(tx *gorm.DB, menuID string, authorityIDs []string) error {
	for _, authorityID := range authorityIDs {
		var count int64
		if err := tx.Model(&sysModel.SysAuthorityMenu{}).
			Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menuID, authorityID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			record := sysModel.SysAuthorityMenu{
				MenuId:      menuID,
				AuthorityId: authorityID,
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
