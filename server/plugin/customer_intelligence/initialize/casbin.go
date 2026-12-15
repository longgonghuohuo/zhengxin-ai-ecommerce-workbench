package initialize

import (
	"context"
	"fmt"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var apiPermissions = []struct {
	Path   string
	Method string
}{
	{Path: "/customerIntelligence/getCustomerList", Method: "GET"},
	{Path: "/customerIntelligence/createCustomer", Method: "POST"},
	{Path: "/customerIntelligence/getCustomerDetail", Method: "GET"},
	{Path: "/customerIntelligence/getCustomerManagement", Method: "GET"},
	{Path: "/customerIntelligence/updateCustomerManagement", Method: "PUT"},
	{Path: "/customerIntelligence/createCustomerManager", Method: "POST"},
	{Path: "/customerIntelligence/getCustomerEvidence", Method: "GET"},
	{Path: "/customerIntelligence/reviewMeetingSummary", Method: "PUT"},
	{Path: "/customerIntelligence/getSourceHealth", Method: "GET"},
	{Path: "/customerIntelligence/getCleaningSummary", Method: "GET"},
	{Path: "/customerIntelligence/createCustomerSession", Method: "POST"},
	{Path: "/customerIntelligence/askCustomerSession", Method: "POST"},
	{Path: "/customerIntelligence/getCustomerChatHistory", Method: "GET"},
	{Path: "/customerIntelligence/getCustomerSessionTranscript", Method: "GET"},
	{Path: "/customerIntelligence/getCustomerPromptSettings", Method: "GET"},
	{Path: "/customerIntelligence/updateCustomerPromptShortcut", Method: "PUT"},
	{Path: "/customerIntelligence/getCustomerManagers", Method: "GET"},
	{Path: "/customerIntelligence/createManagerDirectory", Method: "POST"},
	{Path: "/customerIntelligence/deactivateCustomerManager", Method: "POST"},
	{Path: "/customerIntelligence/getManagerPortfolio", Method: "GET"},
	{Path: "/customerIntelligence/assignCustomerManager", Method: "POST"},
	{Path: "/customerIntelligence/getPendingMeetingReviews", Method: "GET"},
	{Path: "/customerIntelligence/resolvePendingMeeting", Method: "POST"},
	{Path: "/customerIntelligence/searchAllEvidence", Method: "POST"},
	{Path: "/customerIntelligence/getWeeklyFollowUps", Method: "GET"},
	{Path: "/customerIntelligence/updateWeeklyFollowUp", Method: "PUT"},
	{Path: "/customerIntelligence/getCompanyWeeklyFollowUps", Method: "GET"},
}

func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	var authorities []model.SysAuthority
	if err := global.GVA_DB.Select("authority_id", "parent_id").Find(&authorities).Error; err != nil {
		global.GVA_LOG.Error("客户情报台组织角色查询失败", zap.Error(err))
		return
	}
	allowed := customerIntelligenceAuthorityIDs(authorities)
	rules := make([]adapter.CasbinRule, 0, len(apiPermissions)*len(allowed))
	for _, authority := range authorities {
		if _, ok := allowed[authority.AuthorityId]; !ok {
			continue
		}
		authorityID := fmt.Sprint(authority.AuthorityId)
		for _, permission := range apiPermissions {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: authorityID, V1: permission.Path, V2: permission.Method})
		}
	}
	if err := syncCasbinRules(rules, allowed); err != nil {
		global.GVA_LOG.Error("客户情报台 Casbin 注册失败", zap.Error(err))
	}
}

func syncCasbinRules(rules []adapter.CasbinRule, allowed map[uint]struct{}) error {
	allowedIDs := make([]string, 0, len(allowed))
	for authorityID := range allowed {
		allowedIDs = append(allowedIDs, fmt.Sprint(authorityID))
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Where("ptype = ? AND v1 LIKE ?", "p", "/customerIntelligence/%")
		if len(allowedIDs) > 0 {
			query = query.Where("v0 NOT IN ?", allowedIDs)
		}
		if err := query.Delete(&adapter.CasbinRule{}).Error; err != nil {
			return fmt.Errorf("移除非白名单角色客户情报台 Casbin 规则失败: %w", err)
		}
		return registerCasbinRulesWithDB(tx, rules)
	})
}

func registerCasbinRules(rules []adapter.CasbinRule) error {
	return registerCasbinRulesWithDB(global.GVA_DB, rules)
}

func registerCasbinRulesWithDB(db *gorm.DB, rules []adapter.CasbinRule) error {
	if len(rules) == 0 {
		return nil
	}
	conditions := make([]string, 0, len(rules))
	values := make([]any, 0, len(rules)*4)
	for _, rule := range rules {
		conditions = append(conditions, "(ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?)")
		values = append(values, rule.Ptype, rule.V0, rule.V1, rule.V2)
	}
	var existing []adapter.CasbinRule
	if err := db.Where("("+strings.Join(conditions, " OR ")+")", values...).Find(&existing).Error; err != nil {
		return fmt.Errorf("查询已有 Casbin 规则失败: %w", err)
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
		return nil
	}
	if err := db.Create(&missing).Error; err != nil {
		return fmt.Errorf("写入 Casbin 规则失败: %w", err)
	}
	return nil
}

func casbinKey(rule adapter.CasbinRule) string {
	return rule.Ptype + ":" + rule.V0 + ":" + rule.V1 + ":" + rule.V2
}
