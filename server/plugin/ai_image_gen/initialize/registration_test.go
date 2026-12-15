package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

func TestAPIEntriesAndCasbinRulesStayInSync(t *testing.T) {
	t.Parallel()

	const expectedRouteCount = 45
	if got := len(apiEntities); got != expectedRouteCount {
		t.Fatalf("len(apiEntities) = %d, want %d", got, expectedRouteCount)
	}

	rules := buildRulesForAuthorities([]string{superAdminAuthorityIDText})
	if got := len(rules); got != expectedRouteCount {
		t.Fatalf("len(buildRulesForAuthorities(super admin)) = %d, want %d", got, expectedRouteCount)
	}

	apiSet := make(map[string]struct{}, len(apiEntities))
	for _, entry := range apiEntities {
		key := entry.Method + " " + entry.Path
		if _, exists := apiSet[key]; exists {
			t.Fatalf("duplicate API entry %q", key)
		}
		apiSet[key] = struct{}{}
	}

	for _, rule := range rules {
		key := rule.V2 + " " + rule.V1
		if _, exists := apiSet[key]; !exists {
			t.Fatalf("Casbin rule %q has no matching API entry", key)
		}
		delete(apiSet, key)
	}

	if len(apiSet) != 0 {
		t.Fatalf("API entries missing Casbin rules: %v", apiSet)
	}
}

func TestRegisteredRoutesMatchAPIEntries(t *testing.T) {
	originalPrefix := global.GVA_CONFIG.System.RouterPrefix
	global.GVA_CONFIG.System.RouterPrefix = ""
	t.Cleanup(func() {
		global.GVA_CONFIG.System.RouterPrefix = originalPrefix
	})

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Router(engine)

	routeSet := make(map[string]struct{}, len(apiEntities))
	for _, route := range engine.Routes() {
		routeSet[route.Method+" "+route.Path] = struct{}{}
	}
	for _, entry := range apiEntities {
		key := entry.Method + " " + entry.Path
		if _, exists := routeSet[key]; !exists {
			t.Errorf("API entry %q has no matching Gin route", key)
		}
	}
}

// AI 生成是全员功能：规则必须按角色数量展开，每个角色都拿到全部接口，
// 否则非超管账号会出现"菜单可见但接口 403"。
func TestBuildRulesCoversEveryAuthority(t *testing.T) {
	t.Parallel()

	authorityIDs := []string{"888", "8881", "9527", "9528"}
	rules := buildRulesForAuthorities(authorityIDs)

	if want := len(apiEntities) * len(authorityIDs); len(rules) != want {
		t.Fatalf("len(rules) = %d, want %d", len(rules), want)
	}

	perAuthority := make(map[string]map[string]struct{}, len(authorityIDs))
	for _, rule := range rules {
		if rule.Ptype != "p" {
			t.Fatalf("rule ptype = %q, want \"p\"", rule.Ptype)
		}
		if perAuthority[rule.V0] == nil {
			perAuthority[rule.V0] = make(map[string]struct{}, len(apiEntities))
		}
		perAuthority[rule.V0][rule.V2+" "+rule.V1] = struct{}{}
	}

	if len(perAuthority) != len(authorityIDs) {
		t.Fatalf("covered authorities = %d, want %d", len(perAuthority), len(authorityIDs))
	}
	for _, authorityID := range authorityIDs {
		covered := perAuthority[authorityID]
		if len(covered) != len(apiEntities) {
			t.Fatalf("authority %s covers %d APIs, want %d", authorityID, len(covered), len(apiEntities))
		}
		for _, entry := range apiEntities {
			if _, ok := covered[entry.Method+" "+entry.Path]; !ok {
				t.Fatalf("authority %s missing API %s %s", authorityID, entry.Method, entry.Path)
			}
		}
	}
}
