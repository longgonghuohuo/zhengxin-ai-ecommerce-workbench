package initialize

import (
	"context"
	"fmt"
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const accessAnchorMenuName = "AgentChat"

// analysisAuthorityIDs returns the roles that can already use the native
// conversation center. The operations workspace depends on that chat runtime,
// so its route and APIs must follow the same access boundary.
func analysisAuthorityIDs(ctx context.Context) ([]uint, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("查询运营分析角色失败: 数据库未初始化")
	}

	type authorityGrant struct {
		AuthorityID string
	}
	grants := make([]authorityGrant, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Table("sys_authority_menus AS sam").
		Select("DISTINCT sam.sys_authority_authority_id AS authority_id").
		Joins("JOIN sys_base_menus AS menu ON menu.id = sam.sys_base_menu_id").
		Where("menu.name = ? AND menu.deleted_at IS NULL", accessAnchorMenuName).
		Scan(&grants).Error; err != nil {
		return nil, fmt.Errorf("查询拥有对话中心的角色失败: %w", err)
	}

	authorityIDs := make([]uint, 0, len(grants)+1)
	seen := make(map[uint]struct{}, len(grants)+1)
	appendAuthority := func(authorityID uint) {
		if _, exists := seen[authorityID]; exists {
			return
		}
		seen[authorityID] = struct{}{}
		authorityIDs = append(authorityIDs, authorityID)
	}
	appendAuthority(888)

	for _, grant := range grants {
		parsed, err := strconv.ParseUint(grant.AuthorityID, 10, 64)
		if err != nil || parsed == 0 {
			return nil, fmt.Errorf("对话中心包含无效角色 ID %q", grant.AuthorityID)
		}
		appendAuthority(uint(parsed))
	}
	return authorityIDs, nil
}
