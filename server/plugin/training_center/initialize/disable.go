package initialize

import (
	"context"
	"fmt"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

type DisableResult struct {
	MenuGrantsRemoved  int64
	MenusHidden        int64
	CasbinRulesRemoved int64
}

// Disable retracts the training-center entry points while preserving the
// private transcript files and API catalog needed for a later recovery.
func Disable(ctx context.Context) (DisableResult, error) {
	result := DisableResult{}
	if global.GVA_DB == nil {
		return result, nil
	}

	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var menuIDs []uint
		if err := tx.Model(&systemmodel.SysBaseMenu{}).
			Where("name = ?", "TrainingCenter").
			Pluck("id", &menuIDs).Error; err != nil {
			return fmt.Errorf("查询培训中心菜单失败: %w", err)
		}
		if len(menuIDs) > 0 {
			removeGrants := tx.Where("sys_base_menu_id IN ?", menuIDs).
				Delete(&systemmodel.SysAuthorityMenu{})
			if removeGrants.Error != nil {
				return fmt.Errorf("撤销培训中心菜单授权失败: %w", removeGrants.Error)
			}
			result.MenuGrantsRemoved = removeGrants.RowsAffected

			hideMenus := tx.Model(&systemmodel.SysBaseMenu{}).
				Where("id IN ? AND hidden = ?", menuIDs, false).
				Update("hidden", true)
			if hideMenus.Error != nil {
				return fmt.Errorf("隐藏培训中心菜单失败: %w", hideMenus.Error)
			}
			result.MenusHidden = hideMenus.RowsAffected
		}

		removeRules := tx.Where(
			"ptype = ? AND (v1 = ? OR v1 LIKE ?)",
			"p",
			"/trainingCenter",
			"/trainingCenter/%",
		).Delete(&adapter.CasbinRule{})
		if removeRules.Error != nil {
			return fmt.Errorf("撤销培训中心接口授权失败: %w", removeRules.Error)
		}
		result.CasbinRulesRemoved = removeRules.RowsAffected
		return nil
	})
	if err != nil {
		return DisableResult{}, err
	}
	return result, nil
}
