package initialize

import (
	"context"
	"fmt"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

// DisableResult records the access artifacts removed while taking the plugin offline.
type DisableResult struct {
	MenuGrantsRemoved  int64
	MenusHidden        int64
	CasbinRulesRemoved int64
}

// Disable removes all runtime access to customer intelligence without deleting
// customer data or the API catalog. It is idempotent and safe to run at every startup.
func Disable(ctx context.Context) (DisableResult, error) {
	result := DisableResult{}
	if global.GVA_DB == nil {
		return result, nil
	}

	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		menuIDs := make([]uint, 0, 6)
		if err := tx.Model(&model.SysBaseMenu{}).
			Where("name LIKE ?", "CustomerIntelligence%").
			Pluck("id", &menuIDs).Error; err != nil {
			return fmt.Errorf("查询客户情报台菜单失败: %w", err)
		}
		if len(menuIDs) > 0 {
			removeGrants := tx.Where("sys_base_menu_id IN ?", menuIDs).
				Delete(&model.SysAuthorityMenu{})
			if removeGrants.Error != nil {
				return fmt.Errorf("撤销客户情报台菜单授权失败: %w", removeGrants.Error)
			}
			result.MenuGrantsRemoved = removeGrants.RowsAffected

			hideMenus := tx.Model(&model.SysBaseMenu{}).
				Where("id IN ?", menuIDs).
				Update("hidden", true)
			if hideMenus.Error != nil {
				return fmt.Errorf("隐藏客户情报台菜单失败: %w", hideMenus.Error)
			}
			result.MenusHidden = hideMenus.RowsAffected
		}

		removeRules := tx.Where("ptype = ? AND (v1 = ? OR v1 LIKE ?)", "p", "/customerIntelligence", "/customerIntelligence/%").
			Delete(&adapter.CasbinRule{})
		if removeRules.Error != nil {
			return fmt.Errorf("撤销客户情报台接口授权失败: %w", removeRules.Error)
		}
		result.CasbinRulesRemoved = removeRules.RowsAffected
		return nil
	})
	if err != nil {
		return DisableResult{}, err
	}
	return result, nil
}
