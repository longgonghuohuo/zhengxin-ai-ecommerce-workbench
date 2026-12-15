package initialize

import (
	"context"
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const superAdminAuthorityID = "888"

// Casbin 分两档授权：
//   - 成员接口（今日工作）：888 + 所有已持有「企业 AI 工作台」菜单的角色——能打开工作台就能看自己的今日工作；
//   - 管理接口（岗位模板 CRUD）：仅 888。
//
// 插件 Register 顺序是 Api → Casbin → Menu，首次启动菜单尚未落库时仅授权 888，下次启动自动补齐；
// 后续新授予菜单的角色同样在下次启动补齐，也可在角色管理里手动勾选。
func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	memberAuthorityIDs, err := workspaceAuthorityIDs()
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		global.GVA_LOG.Info("企业 AI 工作台菜单尚未创建，本次仅授权超管", zap.String("menuName", workspaceMenuName))
		memberAuthorityIDs = []string{superAdminAuthorityID}
	case err != nil:
		global.GVA_LOG.Error("查询拥有企业 AI 工作台菜单的角色失败，仅授权超管",
			zap.Error(err), zap.String("menuName", workspaceMenuName))
		memberAuthorityIDs = []string{superAdminAuthorityID}
	}

	memberPaths := apiPaths(memberAPIs)
	for _, authorityID := range memberAuthorityIDs {
		if err := utils.RegisterCasbinForAPIPaths(authorityID, memberPaths...); err != nil {
			global.GVA_LOG.Error("注册企业 AI 工作台成员接口 Casbin 规则失败",
				zap.Error(err), zap.String("authorityID", authorityID), zap.Strings("paths", memberPaths))
		}
	}
	adminPaths := apiPaths(adminAPIs)
	if err := utils.RegisterCasbinForAPIPaths(superAdminAuthorityID, adminPaths...); err != nil {
		global.GVA_LOG.Error("注册企业 AI 工作台管理接口 Casbin 规则失败",
			zap.Error(err), zap.Strings("paths", adminPaths))
	}
	global.GVA_LOG.Info("企业 AI 工作台接口已授权", zap.Strings("memberAuthorityIDs", memberAuthorityIDs))
}

// workspaceAuthorityIDs 返回 888 + 持有工作台菜单的角色 ID（去重）。
func workspaceAuthorityIDs() ([]string, error) {
	var menu systemModel.SysBaseMenu
	if err := global.GVA_DB.Where("name = ?", workspaceMenuName).First(&menu).Error; err != nil {
		return nil, fmt.Errorf("查询菜单 %s: %w", workspaceMenuName, err)
	}

	var rows []systemModel.SysAuthorityMenu
	if err := global.GVA_DB.Where("sys_base_menu_id = ?", fmt.Sprint(menu.ID)).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询菜单 %d 的角色授权: %w", menu.ID, err)
	}

	ids := []string{superAdminAuthorityID}
	seen := map[string]struct{}{superAdminAuthorityID: {}}
	for _, row := range rows {
		if row.AuthorityId == "" {
			continue
		}
		if _, ok := seen[row.AuthorityId]; ok {
			continue
		}
		seen[row.AuthorityId] = struct{}{}
		ids = append(ids, row.AuthorityId)
	}
	return ids, nil
}
