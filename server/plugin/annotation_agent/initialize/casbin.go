package initialize

import (
	"context"
	"strings"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// Casbin lets every employee reach creation, workspace and creator-owned
// management routes. Resource ownership, tenant boundaries and current member
// access are enforced again in the service layer. Export is reachable by an
// employee only so a creator can export their own profile; the service still
// requires profile-level feedback-manager rights. Global audit and deletion
// review remain role-gated here as well.
func Casbin(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	rules := make([]adapter.CasbinRule, 0, len(annotationAgentAPIs)*2+5)
	for _, authorityID := range []string{"888", "8881"} {
		for _, api := range annotationAgentAPIs {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: authorityID, V1: api.Path, V2: api.Method})
		}
	}
	employeeRoutes := map[string]struct{}{
		"GET /annotationAgent/getWorkspaceAgents":         {},
		"GET /annotationAgent/getSourceAgents":            {},
		"GET /annotationAgent/getWorkspaceSessions":       {},
		"GET /annotationAgent/getPublishedSession":        {},
		"GET /annotationAgent/getProfile":                 {},
		"GET /annotationAgent/getEntryContext":            {},
		"GET /annotationAgent/getSessionContext":          {},
		"GET /annotationAgent/getOwnMessageAnnotations":   {},
		"GET /annotationAgent/getVersionFeedback":         {},
		"GET /annotationAgent/getMemberAccess":            {},
		"GET /annotationAgent/getPromptVersions":          {},
		"GET /annotationAgent/getDeletionRequests":        {},
		"POST /annotationAgent/createProfile":             {},
		"PUT /annotationAgent/setMemberAccess":            {},
		"PUT /annotationAgent/updateSessionVisibility":    {},
		"POST /annotationAgent/createPromptDraft":         {},
		"PUT /annotationAgent/updatePromptDraft":          {},
		"POST /annotationAgent/startPromptGray":           {},
		"POST /annotationAgent/publishPromptVersion":      {},
		"POST /annotationAgent/stopPromptGray":            {},
		"POST /annotationAgent/rollbackPromptVersion":     {},
		"POST /annotationAgent/retirePromptVersion":       {},
		"POST /annotationAgent/requestProfileDeletion":    {},
		"POST /annotationAgent/exportAnnotations":         {},
		"POST /annotationAgent/createMessageAnnotation":   {},
		"PUT /annotationAgent/updateMessageAnnotation":    {},
		"DELETE /annotationAgent/deleteMessageAnnotation": {},
	}
	for _, api := range annotationAgentAPIs {
		if _, ok := employeeRoutes[api.Method+" "+api.Path]; ok {
			rules = append(rules, adapter.CasbinRule{Ptype: "p", V0: "9527", V1: api.Path, V2: api.Method})
			continue
		}
		// Keep upgrades fail-closed if an earlier local build granted employees
		// a management route before the plugin was formally installed.
		if err := global.GVA_DB.Where(
			"ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", "p", "9527", api.Path, api.Method,
		).Delete(&adapter.CasbinRule{}).Error; err != nil {
			global.GVA_LOG.Error("收紧 annotation_agent 员工 Casbin 规则失败", zap.String("path", api.Path), zap.Error(err))
			return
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
		global.GVA_LOG.Error("查询 annotation_agent Casbin 规则失败", zap.Error(err))
		return
	}
	existingSet := make(map[string]struct{}, len(existing))
	for _, rule := range existing {
		existingSet[rule.V0+":"+rule.V1+":"+rule.V2] = struct{}{}
	}
	missing := make([]adapter.CasbinRule, 0)
	for _, rule := range rules {
		if _, ok := existingSet[rule.V0+":"+rule.V1+":"+rule.V2]; !ok {
			missing = append(missing, rule)
		}
	}
	if len(missing) > 0 {
		if err := global.GVA_DB.Create(&missing).Error; err != nil {
			global.GVA_LOG.Error("注册 annotation_agent Casbin 规则失败", zap.Error(err))
		}
	}
}
