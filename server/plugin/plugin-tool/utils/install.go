package utils

import (
	"errors"
	"fmt"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

// RegisterCasbinForAPIPrefixes grants every registered API under the prefixes
// to an authority. Call this after RegisterApis/ForceRegisterApis.
func RegisterCasbinForAPIPrefixes(authorityID string, prefixes ...string) error {
	return registerCasbinForAPIPrefixes(global.GVA_DB, authorityID, prefixes...)
}

// RegisterCasbinForAPIPrefixesExcept replaces an authority's rules under the
// requested prefixes while omitting exact paths or subtrees in exclusions.
func RegisterCasbinForAPIPrefixesExcept(authorityID string, prefixes, exclusions []string) error {
	return registerCasbinForAPIPrefixesExcept(global.GVA_DB, authorityID, prefixes, exclusions)
}

// RegisterCasbinForAPIPaths replaces an authority's rules for exact API paths.
// Use this instead of a prefix grant when adjacent routes must remain excluded.
func RegisterCasbinForAPIPaths(authorityID string, paths ...string) error {
	return registerCasbinForAPIPaths(global.GVA_DB, authorityID, paths...)
}

// RegisterCasbinForAPIMethods replaces an authority's rules for the supplied
// paths with only the requested HTTP methods. Use it when a plugin's read-only
// boundary must remain safe even if another method is later registered on the
// same path.
func RegisterCasbinForAPIMethods(authorityID string, apis ...system.SysApi) error {
	return registerCasbinForAPIMethods(global.GVA_DB, authorityID, apis...)
}

func registerCasbinForAPIMethods(db *gorm.DB, authorityID string, apis ...system.SysApi) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	if strings.TrimSpace(authorityID) == "" {
		return errors.New("authority ID is required")
	}

	type apiRef struct {
		path   string
		method string
	}
	refs := make([]apiRef, 0, len(apis))
	paths := make([]string, 0, len(apis))
	seenRefs := make(map[string]struct{}, len(apis))
	seenPaths := make(map[string]struct{}, len(apis))
	for _, api := range apis {
		path := strings.TrimSpace(api.Path)
		method := strings.ToUpper(strings.TrimSpace(api.Method))
		if path == "" || method == "" {
			continue
		}
		key := method + " " + path
		if _, exists := seenRefs[key]; exists {
			continue
		}
		seenRefs[key] = struct{}{}
		refs = append(refs, apiRef{path: path, method: method})
		if _, exists := seenPaths[path]; !exists {
			seenPaths[path] = struct{}{}
			paths = append(paths, path)
		}
	}
	if len(refs) == 0 {
		return errors.New("at least one API path and method is required")
	}

	query := db.Model(&system.SysApi{})
	for index, ref := range refs {
		if index == 0 {
			query = query.Where("path = ? AND method = ?", ref.path, ref.method)
		} else {
			query = query.Or("path = ? AND method = ?", ref.path, ref.method)
		}
	}
	var registered []system.SysApi
	if err := query.Find(&registered).Error; err != nil {
		return fmt.Errorf("query APIs for method-scoped Casbin registration: %w", err)
	}
	found := make(map[string]struct{}, len(registered))
	for _, api := range registered {
		found[strings.ToUpper(api.Method)+" "+api.Path] = struct{}{}
	}
	missing := make([]string, 0)
	for key := range seenRefs {
		if _, exists := found[key]; !exists {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("registered APIs not found for refs %v", missing)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Remove every stale method for these exact paths before granting only
		// the requested method/path pairs.
		if err := tx.Where("ptype = ? AND v0 = ? AND v1 IN ?", "p", authorityID, paths).
			Delete(&adapter.CasbinRule{}).Error; err != nil {
			return fmt.Errorf("replace method-scoped Casbin rules for authority %s: %w", authorityID, err)
		}

		for _, ref := range refs {
			rule := adapter.CasbinRule{
				Ptype: "p",
				V0:    authorityID,
				V1:    ref.path,
				V2:    ref.method,
			}
			if err := tx.Create(&rule).Error; err != nil {
				return fmt.Errorf("create method-scoped Casbin rule %s %s: %w", ref.method, ref.path, err)
			}
		}
		return nil
	})
}

func registerCasbinForAPIPaths(db *gorm.DB, authorityID string, paths ...string) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	if strings.TrimSpace(authorityID) == "" {
		return errors.New("authority ID is required")
	}

	cleanPaths := make([]string, 0, len(paths))
	seenPaths := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		if _, exists := seenPaths[path]; exists {
			continue
		}
		seenPaths[path] = struct{}{}
		cleanPaths = append(cleanPaths, path)
	}
	if len(cleanPaths) == 0 {
		return errors.New("at least one API path is required")
	}

	var apis []system.SysApi
	if err := db.Where("path IN ?", cleanPaths).Find(&apis).Error; err != nil {
		return fmt.Errorf("query APIs for exact Casbin registration: %w", err)
	}
	foundPaths := make(map[string]struct{}, len(apis))
	for _, api := range apis {
		foundPaths[api.Path] = struct{}{}
	}
	missingPaths := make([]string, 0)
	for _, path := range cleanPaths {
		if _, exists := foundPaths[path]; !exists {
			missingPaths = append(missingPaths, path)
		}
	}
	if len(missingPaths) > 0 {
		return fmt.Errorf("registered APIs not found for paths %v", missingPaths)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("ptype = ? AND v0 = ? AND v1 IN ?", "p", authorityID, cleanPaths).
			Delete(&adapter.CasbinRule{}).Error; err != nil {
			return fmt.Errorf("replace exact Casbin rules for authority %s: %w", authorityID, err)
		}

		for _, api := range apis {
			rule := adapter.CasbinRule{
				Ptype: "p",
				V0:    authorityID,
				V1:    api.Path,
				V2:    api.Method,
			}
			if err := tx.Create(&rule).Error; err != nil {
				return fmt.Errorf("create exact Casbin rule %s %s: %w", api.Method, api.Path, err)
			}
		}
		return nil
	})
}

func registerCasbinForAPIPrefixes(db *gorm.DB, authorityID string, prefixes ...string) error {
	return registerCasbinForAPIPrefixesExcept(db, authorityID, prefixes, nil)
}

func registerCasbinForAPIPrefixesExcept(db *gorm.DB, authorityID string, prefixes, exclusions []string) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	if strings.TrimSpace(authorityID) == "" {
		return errors.New("authority ID is required")
	}

	cleanPrefixes := make([]string, 0, len(prefixes))
	for _, prefix := range prefixes {
		if prefix = strings.TrimSpace(prefix); prefix != "" {
			cleanPrefixes = append(cleanPrefixes, prefix)
		}
	}
	if len(cleanPrefixes) == 0 {
		return errors.New("at least one API prefix is required")
	}
	cleanExclusions := make([]string, 0, len(exclusions))
	for _, exclusion := range exclusions {
		if exclusion = strings.TrimSpace(exclusion); exclusion != "" {
			cleanExclusions = append(cleanExclusions, exclusion)
		}
	}

	query := db.Model(&system.SysApi{})
	for index, prefix := range cleanPrefixes {
		if index == 0 {
			query = query.Where("path LIKE ?", prefix+"%")
		} else {
			query = query.Or("path LIKE ?", prefix+"%")
		}
	}

	var apis []system.SysApi
	if err := query.Find(&apis).Error; err != nil {
		return fmt.Errorf("query APIs for Casbin registration: %w", err)
	}
	if len(apis) == 0 {
		return fmt.Errorf("no registered APIs found for prefixes %v", cleanPrefixes)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		ruleQuery := tx.Where("ptype = ? AND v0 = ?", "p", authorityID)
		for index, prefix := range cleanPrefixes {
			condition := "v1 LIKE ?"
			value := prefix + "%"
			if index == 0 {
				ruleQuery = ruleQuery.Where(condition, value)
			} else {
				ruleQuery = ruleQuery.Or("ptype = ? AND v0 = ? AND "+condition, "p", authorityID, value)
			}
		}
		if err := ruleQuery.Delete(&adapter.CasbinRule{}).Error; err != nil {
			return fmt.Errorf("replace Casbin rules for authority %s: %w", authorityID, err)
		}

		for _, api := range apis {
			if casbinPathExcluded(api.Path, cleanExclusions) {
				continue
			}
			rule := adapter.CasbinRule{
				Ptype: "p",
				V0:    authorityID,
				V1:    api.Path,
				V2:    api.Method,
			}
			var count int64
			if err := tx.Model(&adapter.CasbinRule{}).
				Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", rule.Ptype, rule.V0, rule.V1, rule.V2).
				Count(&count).Error; err != nil {
				return fmt.Errorf("check Casbin rule %s %s: %w", api.Method, api.Path, err)
			}
			if count == 0 {
				if err := tx.Create(&rule).Error; err != nil {
					return fmt.Errorf("create Casbin rule %s %s: %w", api.Method, api.Path, err)
				}
			}
		}
		return nil
	})
}

func casbinPathExcluded(path string, exclusions []string) bool {
	for _, exclusion := range exclusions {
		if path == exclusion || (strings.HasSuffix(exclusion, "/") && strings.HasPrefix(path, exclusion)) {
			return true
		}
	}
	return false
}

// RegisterMenusForAuthority upserts a flat parent/children menu set and grants
// every menu to the requested authority. The first item is the parent.
func RegisterMenusForAuthority(authorityID uint, menus ...system.SysBaseMenu) error {
	return registerMenusForAuthority(global.GVA_DB, authorityID, menus...)
}

func registerMenusForAuthority(db *gorm.DB, authorityID uint, menus ...system.SysBaseMenu) error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	if authorityID == 0 {
		return errors.New("authority ID is required")
	}
	if len(menus) == 0 {
		return errors.New("at least one menu is required")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		var authority system.SysAuthority
		if err := tx.Where("authority_id = ?", authorityID).First(&authority).Error; err != nil {
			return fmt.Errorf("find authority %d: %w", authorityID, err)
		}

		parent, err := upsertInstallMenu(tx, menus[0], 0)
		if err != nil {
			return err
		}
		storedMenus := []system.SysBaseMenu{parent}

		for _, child := range menus[1:] {
			stored, childErr := upsertInstallMenu(tx, child, parent.ID)
			if childErr != nil {
				return childErr
			}
			storedMenus = append(storedMenus, stored)
		}

		for _, menu := range storedMenus {
			var count int64
			if err := tx.Table("sys_authority_menus").
				Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menu.ID, authorityID).
				Count(&count).Error; err != nil {
				return fmt.Errorf("check menu grant %s: %w", menu.Name, err)
			}
			if count == 0 {
				if err := tx.Exec(
					"INSERT INTO sys_authority_menus (sys_base_menu_id, sys_authority_authority_id) VALUES (?, ?)",
					menu.ID,
					authorityID,
				).Error; err != nil {
					return fmt.Errorf("grant menu %s to authority %d: %w", menu.Name, authorityID, err)
				}
			}
		}
		return nil
	})
}

func upsertInstallMenu(tx *gorm.DB, menu system.SysBaseMenu, parentID uint) (system.SysBaseMenu, error) {
	if strings.TrimSpace(menu.Name) == "" {
		return system.SysBaseMenu{}, errors.New("menu name is required")
	}
	menu.ParentId = parentID

	var existing system.SysBaseMenu
	err := tx.Where("name = ?", menu.Name).First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return system.SysBaseMenu{}, fmt.Errorf("find menu %s: %w", menu.Name, err)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&menu).Error; err != nil {
			return system.SysBaseMenu{}, fmt.Errorf("create menu %s: %w", menu.Name, err)
		}
		return menu, nil
	}

	// parent_id/sort 由管理员在菜单管理拖拽维护,存量菜单不强制归位(仅创建时给默认值)
	updates := map[string]interface{}{
		"path":            menu.Path,
		"name":            menu.Name,
		"hidden":          menu.Hidden,
		"component":       menu.Component,
		"active_name":     menu.ActiveName,
		"keep_alive":      menu.KeepAlive,
		"default_menu":    menu.DefaultMenu,
		"title":           menu.Title,
		"icon":            menu.Icon,
		"close_tab":       menu.CloseTab,
		"transition_type": menu.TransitionType,
		"layout_mode":     menu.LayoutMode,
	}
	if err := tx.Model(&system.SysBaseMenu{}).
		Where("name = ?", menu.Name).
		Updates(updates).Error; err != nil {
		return system.SysBaseMenu{}, fmt.Errorf("update menu %s: %w", menu.Name, err)
	}
	if err := tx.Where("name = ?", menu.Name).First(&existing).Error; err != nil {
		return system.SysBaseMenu{}, fmt.Errorf("reload menu %s: %w", menu.Name, err)
	}
	return existing, nil
}
