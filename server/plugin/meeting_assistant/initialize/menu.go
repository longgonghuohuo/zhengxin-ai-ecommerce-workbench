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

var meetingAssistantMenuNames = []string{"MeetingAssistant"}

// Menu 注册「会议助理」顶级叶子菜单并给 888 补授权。
// Name/Path/Component 是与前端冻结的契约，不能改动。
func Menu(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	menu := systemModel.SysBaseMenu{
		ParentId: 0, Path: "meeting-assistant", Name: "MeetingAssistant", Hidden: false,
		Component: "plugins/meeting-assistant/pages/meeting-assistant-page.tsx", Sort: 15,
		Meta: systemModel.Meta{Title: "会议助理", Icon: "audio-lines"},
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		_, err := upsertMenu(tx, menu, 0)
		return err
	}); err != nil {
		global.GVA_LOG.Error("注册 meeting_assistant 菜单失败", zap.Error(err))
		return
	}
	if err := grantMenusToSuperAdmin(); err != nil {
		global.GVA_LOG.Warn("补齐 meeting_assistant 超级管理员菜单权限失败", zap.Error(err))
	}
}

// upsertMenu 按 name 幂等写入菜单：已存在则更新层级/路径/组件/标题/图标（保留用户手工排序时的 sort）。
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
		"hidden": menu.Hidden, "title": menu.Title, "icon": menu.Icon,
	}
	if existing.Sort == 0 {
		updates["sort"] = menu.Sort
	}
	if err := tx.Model(&existing).Updates(updates).Error; err != nil {
		return 0, fmt.Errorf("更新菜单 %s 失败: %w", menu.Name, err)
	}
	return existing.ID, nil
}

// grantMenusToSuperAdmin 把本插件菜单补进 888 角色的 sys_authority_menus 关联。
// 其它角色要看到菜单需管理员在「角色管理 → 菜单权限」勾选。
func grantMenusToSuperAdmin() error {
	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Where("authority_id = ?", 888).First(&authority).Error; err != nil {
		return err
	}
	menus := make([]systemModel.SysBaseMenu, 0)
	if err := global.GVA_DB.Where("name IN ?", meetingAssistantMenuNames).Find(&menus).Error; err != nil {
		return err
	}
	if len(menus) == 0 {
		return nil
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
