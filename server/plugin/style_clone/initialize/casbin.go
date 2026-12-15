package initialize

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
)

const superAdminAuthorityID = "888"

// Casbin 给系统内所有角色授权本插件接口。
//
// 本插件是全员使用的出图工具，不是超管专属；只发 888 会让其他角色菜单可见却接口 403。
// 注意 enforcer 只在启动时加载策略，新规则需重启后生效。
func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	authorityIDs, err := allAuthorityIDs()
	if err != nil {
		// 角色表读不到时退回超管，保证插件仍可用，不因补权限失败而整体不可用
		global.GVA_LOG.Error("查询角色列表失败，style_clone 接口权限回退为仅超级管理员", zap.Error(err))
		authorityIDs = []string{superAdminAuthorityID}
	}

	rules := make([]adapter.CasbinRule, 0, len(styleCloneAPIs)*len(authorityIDs))
	for _, authorityID := range authorityIDs {
		for _, api := range styleCloneAPIs {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: authorityID, V1: api.Path, V2: api.Method})
		}
	}
	if len(rules) == 0 {
		return
	}

	conditions := make([]string, 0, len(rules))
	values := make([]any, 0, len(rules)*4)
	for _, rule := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rule.Ptype, rule.V0, rule.V1, rule.V2)
	}
	existing := make([]adapter.CasbinRule, 0)
	if err := global.GVA_DB.Where("("+strings.Join(conditions, " OR ")+")", values...).Find(&existing).Error; err != nil {
		global.GVA_LOG.Error("查询 style_clone Casbin 规则失败", zap.Error(err))
		return
	}
	existingSet := make(map[string]struct{}, len(existing))
	for _, rule := range existing {
		existingSet[casbinKey(rule)] = struct{}{}
	}
	missing := make([]adapter.CasbinRule, 0)
	for _, rule := range rules {
		if _, ok := existingSet[casbinKey(rule)]; !ok {
			missing = append(missing, rule)
		}
	}
	if len(missing) == 0 {
		return
	}
	if err := global.GVA_DB.Create(&missing).Error; err != nil {
		global.GVA_LOG.Error("注册 style_clone Casbin 规则失败", zap.Error(err))
		return
	}
	global.GVA_LOG.Info(fmt.Sprintf("已注册 %d 条 style_clone Casbin 规则", len(missing)))
}

func allAuthorityIDs() ([]string, error) {
	var raw []uint
	if err := global.GVA_DB.Model(&systemModel.SysAuthority{}).Pluck("authority_id", &raw).Error; err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(raw))
	for _, id := range raw {
		if id == 0 {
			continue
		}
		ids = append(ids, strconv.FormatUint(uint64(id), 10))
	}
	if len(ids) == 0 {
		ids = append(ids, superAdminAuthorityID)
	}
	return ids, nil
}

func casbinKey(rule adapter.CasbinRule) string {
	return rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
}
