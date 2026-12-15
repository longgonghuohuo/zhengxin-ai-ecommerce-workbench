package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

func TestRegisteredAPIsMatchRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousPrefix := global.GVA_CONFIG.System.RouterPrefix
	t.Cleanup(func() { global.GVA_CONFIG.System.RouterPrefix = previousPrefix })
	global.GVA_CONFIG.System.RouterPrefix = ""
	engine := gin.New()
	Router(engine)

	routes := make(map[string]struct{})
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}
	for _, api := range buyerShowPhotographerAPIs {
		key := api.Method + " " + api.Path
		if _, ok := routes[key]; !ok {
			t.Errorf("sys_apis 登记了 %s，但 Gin 路由未注册", key)
		}
	}
}

func TestDefaultCasbinRulesOnlyGrantSuperAdmin(t *testing.T) {
	rules := buyerShowPhotographerCasbinRules()
	if len(rules) != len(buyerShowPhotographerAPIs) {
		t.Fatalf("Casbin 规则数量 = %d，API 数量 = %d", len(rules), len(buyerShowPhotographerAPIs))
	}
	for _, rule := range rules {
		if rule.Ptype != "p" || rule.V0 != "888" {
			t.Fatalf("默认权限不得授予业务角色: %+v", rule)
		}
	}
}
