package system

import (
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

const (
	protectedMenuRootName   = "CustomerIntelligence"
	protectedAPIPathPrefix  = "/customerIntelligence/"
	superAdminAuthorityID   = uint(888)
	internalAuthorityRootID = uint(9999)
)

var ErrSensitivePermissionDenied = errors.New("该角色不允许获得客户情报台权限")

type SensitivePermissionGuard struct{}

var SensitivePermissionGuardApp = new(SensitivePermissionGuard)

func (guard *SensitivePermissionGuard) ValidateMenuAssignment(menus []systemModel.SysBaseMenu, targetAuthorityID uint) error {
	protected, err := guard.containsProtectedMenu(menus)
	if err != nil {
		return err
	}
	if protected {
		return guard.validateTargetAuthority(targetAuthorityID)
	}
	return nil
}

func (guard *SensitivePermissionGuard) ValidateCopiedPermissions(
	menus []systemModel.SysBaseMenu,
	apis []systemReq.CasbinInfo,
	target systemModel.SysAuthority,
) error {
	protectedMenu, err := guard.containsProtectedMenu(menus)
	if err != nil {
		return err
	}
	protectedAPI := false
	for _, api := range apis {
		if strings.HasPrefix(api.Path, protectedAPIPathPrefix) {
			protectedAPI = true
			break
		}
	}
	if !protectedMenu && !protectedAPI {
		return nil
	}
	return guard.validateNewTargetAuthority(target)
}

func (guard *SensitivePermissionGuard) ValidateAPIAssignment(apis []systemReq.CasbinInfo, targetAuthorityID uint) error {
	for _, api := range apis {
		if strings.HasPrefix(api.Path, protectedAPIPathPrefix) {
			return guard.validateTargetAuthority(targetAuthorityID)
		}
	}
	return nil
}

func (guard *SensitivePermissionGuard) ValidateAuthorityPlacement(target systemModel.SysAuthority) error {
	protectedIDs, err := guard.getProtectedMenuIDs()
	if err != nil {
		return err
	}
	menuIDs := make([]uint, 0, len(protectedIDs))
	for menuID := range protectedIDs {
		menuIDs = append(menuIDs, menuID)
	}

	var menuCount int64
	if len(menuIDs) > 0 {
		if err = global.GVA_DB.Table("sys_authority_menus").
			Where("sys_authority_authority_id = ? AND sys_base_menu_id IN ?", target.AuthorityId, menuIDs).
			Count(&menuCount).Error; err != nil {
			return fmt.Errorf("查询角色敏感菜单权限失败 authorityId=%d: %w", target.AuthorityId, err)
		}
	}

	var apiCount int64
	if err = global.GVA_DB.Table("casbin_rule").
		Where("ptype = ? AND v0 = ? AND v1 LIKE ?", "p", fmt.Sprint(target.AuthorityId), protectedAPIPathPrefix+"%").
		Count(&apiCount).Error; err != nil {
		return fmt.Errorf("查询角色敏感API权限失败 authorityId=%d: %w", target.AuthorityId, err)
	}
	if menuCount == 0 && apiCount == 0 {
		return nil
	}
	return guard.validateNewTargetAuthority(target)
}

func (guard *SensitivePermissionGuard) getProtectedMenuIDs() (map[uint]struct{}, error) {
	var allMenus []systemModel.SysBaseMenu
	if err := global.GVA_DB.Select("id", "parent_id", "name").Find(&allMenus).Error; err != nil {
		return nil, fmt.Errorf("查询敏感菜单树失败: %w", err)
	}

	protectedIDs := make(map[uint]struct{})
	for _, menu := range allMenus {
		if menu.Name == protectedMenuRootName {
			protectedIDs[menu.ID] = struct{}{}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, menu := range allMenus {
			if _, parentProtected := protectedIDs[menu.ParentId]; !parentProtected {
				continue
			}
			if _, exists := protectedIDs[menu.ID]; !exists {
				protectedIDs[menu.ID] = struct{}{}
				changed = true
			}
		}
	}
	return protectedIDs, nil
}

func (guard *SensitivePermissionGuard) containsProtectedMenu(menus []systemModel.SysBaseMenu) (bool, error) {
	protectedIDs, err := guard.getProtectedMenuIDs()
	if err != nil {
		return false, err
	}
	for _, menu := range menus {
		if _, protected := protectedIDs[menu.ID]; protected {
			return true, nil
		}
	}
	return false, nil
}

func (guard *SensitivePermissionGuard) validateTargetAuthority(targetAuthorityID uint) error {
	if targetAuthorityID == superAdminAuthorityID {
		return nil
	}
	allowed, err := guard.isInInternalAuthorityTree(targetAuthorityID)
	if err != nil {
		return err
	}
	if allowed {
		return nil
	}
	return fmt.Errorf("%w: authorityId=%d", ErrSensitivePermissionDenied, targetAuthorityID)
}

func (guard *SensitivePermissionGuard) validateNewTargetAuthority(target systemModel.SysAuthority) error {
	if target.AuthorityId == superAdminAuthorityID || target.AuthorityId == internalAuthorityRootID {
		return nil
	}
	if target.ParentId == nil || *target.ParentId == 0 {
		return fmt.Errorf("%w: authorityId=%d", ErrSensitivePermissionDenied, target.AuthorityId)
	}
	allowed, err := guard.isInInternalAuthorityTree(*target.ParentId)
	if err != nil {
		return err
	}
	if allowed {
		return nil
	}
	return fmt.Errorf("%w: authorityId=%d", ErrSensitivePermissionDenied, target.AuthorityId)
}

func (guard *SensitivePermissionGuard) isInInternalAuthorityTree(targetAuthorityID uint) (bool, error) {
	if targetAuthorityID == internalAuthorityRootID {
		return true, nil
	}
	visited := make(map[uint]struct{})
	currentID := targetAuthorityID
	for currentID != 0 {
		if _, seen := visited[currentID]; seen {
			return false, fmt.Errorf("角色层级存在循环: authorityId=%d", targetAuthorityID)
		}
		visited[currentID] = struct{}{}

		var authority systemModel.SysAuthority
		if err := global.GVA_DB.Select("authority_id", "parent_id").
			First(&authority, "authority_id = ?", currentID).Error; err != nil {
			return false, fmt.Errorf("查询目标角色层级失败 authorityId=%d: %w", targetAuthorityID, err)
		}
		if authority.ParentId == nil || *authority.ParentId == 0 {
			break
		}
		if *authority.ParentId == internalAuthorityRootID {
			return true, nil
		}
		currentID = *authority.ParentId
	}
	return false, nil
}
