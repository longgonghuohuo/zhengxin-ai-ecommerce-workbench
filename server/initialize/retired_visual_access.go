package initialize

import (
	"fmt"

	"gorm.io/gorm"
)

// retireVisualAccess removes system metadata only; historical business data is retained.
// Keep this migration after removing the plugin so existing installations lose stale menus.
func retireVisualAccess(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		names := []string{"VisualAccess"}
		ids := make([]uint, 0)
		if tx.Migrator().HasTable("sys_base_menus") {
			var menus []struct {
				ID   uint
				Name string
			}
			if err := tx.Table("sys_base_menus").Where("name IN ? OR component LIKE ?", names, "plugins/visual-access/%").Find(&menus).Error; err != nil {
				return fmt.Errorf("查找功能开通菜单: %w", err)
			}
			for _, menu := range menus {
				ids = append(ids, menu.ID)
				names = append(names, menu.Name)
			}
		}
		if len(ids) > 0 {
			for _, relation := range []struct{ table, column string }{
				{"sys_authority_btns", "sys_menu_id"},
				{"sys_authority_menus", "sys_base_menu_id"},
				{"sys_base_menu_parameters", "sys_base_menu_id"},
				{"sys_base_menu_btns", "sys_base_menu_id"},
				{"sys_base_menus", "id"},
			} {
				if !tx.Migrator().HasTable(relation.table) {
					continue
				}
				if err := tx.Exec("DELETE FROM "+relation.table+" WHERE "+relation.column+" IN ?", ids).Error; err != nil {
					return fmt.Errorf("清理功能开通 %s: %w", relation.table, err)
				}
			}
		}
		if tx.Migrator().HasTable("sys_authorities") {
			if err := tx.Table("sys_authorities").Where("default_router IN ?", names).Update("default_router", "dashboard").Error; err != nil {
				return fmt.Errorf("重置功能开通默认路由: %w", err)
			}
		}
		for _, metadata := range []struct{ table, column string }{
			{"sys_apis", "path"}, {"casbin_rule", "v1"},
		} {
			if !tx.Migrator().HasTable(metadata.table) {
				continue
			}
			if err := tx.Exec("DELETE FROM "+metadata.table+" WHERE "+metadata.column+" LIKE ?", "/visualAccess/%").Error; err != nil {
				return fmt.Errorf("清理功能开通 %s: %w", metadata.table, err)
			}
		}
		return nil
	})
}
