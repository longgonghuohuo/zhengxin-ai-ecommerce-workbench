package initialize

import (
	"context"
	"fmt"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	rules := make([]adapter.CasbinRule, 0, len(detailPageGeneratorAPIs)*3)
	for _, authorityID := range []string{"888", "8881", "9527"} {
		for _, api := range detailPageGeneratorAPIs {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: authorityID, V1: api.Path, V2: api.Method})
		}
	}
	conditions := make([]string, 0, len(rules))
	values := make([]any, 0, len(rules)*4)
	for _, rule := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rule.Ptype, rule.V0, rule.V1, rule.V2)
	}
	existing := make([]adapter.CasbinRule, 0)
	if err := global.GVA_DB.Where("("+strings.Join(conditions, " OR ")+")", values...).Find(&existing).Error; err != nil {
		global.GVA_LOG.Error("查询 detail_page_generator Casbin 规则失败", zap.Error(err))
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
		global.GVA_LOG.Error("注册 detail_page_generator Casbin 规则失败", zap.Error(err))
		return
	}
	global.GVA_LOG.Info(fmt.Sprintf("已注册 %d 条 detail_page_generator Casbin 规则", len(missing)))
}

func casbinKey(rule adapter.CasbinRule) string {
	return rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
}
