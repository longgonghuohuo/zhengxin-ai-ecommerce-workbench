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
	rules := buyerShowPhotographerCasbinRules()
	conditions := make([]string, 0, len(rules))
	values := make([]any, 0, len(rules)*4)
	for _, rule := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rule.Ptype, rule.V0, rule.V1, rule.V2)
	}
	existing := make([]adapter.CasbinRule, 0)
	if err := global.GVA_DB.Where("("+strings.Join(conditions, " OR ")+")", values...).Find(&existing).Error; err != nil {
		global.GVA_LOG.Error("查询 buyer_show_photographer Casbin 规则失败", zap.Error(err))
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
		global.GVA_LOG.Error("注册 buyer_show_photographer Casbin 规则失败", zap.Error(err))
		return
	}
	global.GVA_LOG.Info(fmt.Sprintf("已为超管注册 %d 条 buyer_show_photographer Casbin 规则", len(missing)))
}

func buyerShowPhotographerCasbinRules() []adapter.CasbinRule {
	rules := make([]adapter.CasbinRule, 0, len(buyerShowPhotographerAPIs))
	for _, api := range buyerShowPhotographerAPIs {
		rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: "888", V1: api.Path, V2: api.Method})
	}
	return rules
}

func casbinKey(rule adapter.CasbinRule) string {
	return rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
}
