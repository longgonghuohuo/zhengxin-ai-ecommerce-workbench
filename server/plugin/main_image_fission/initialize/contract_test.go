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
	for _, api := range mainImageFissionAPIs {
		key := api.Method + " " + api.Path
		if _, ok := routes[key]; !ok {
			t.Errorf("sys_apis 登记了 %s，但 Gin 路由未注册", key)
		}
	}
	if len(routes) != len(mainImageFissionAPIs) {
		t.Fatalf("Gin 路由数量=%d，sys_apis 数量=%d", len(routes), len(mainImageFissionAPIs))
	}
}

func TestCasbinRulesMatchRegisteredAPIsAndOnlyGrantSuperAdmin(t *testing.T) {
	rules := superAdminCasbinRules()
	if len(rules) != len(mainImageFissionAPIs) {
		t.Fatalf("Casbin 规则数量=%d，sys_apis 数量=%d", len(rules), len(mainImageFissionAPIs))
	}
	apis := make(map[string]struct{}, len(mainImageFissionAPIs))
	for _, api := range mainImageFissionAPIs {
		apis[api.Method+" "+api.Path] = struct{}{}
	}
	for _, rule := range rules {
		if rule.V0 != "888" {
			t.Errorf("插件初始化不应自动授权业务角色: authority=%s", rule.V0)
		}
		if _, ok := apis[rule.V2+" "+rule.V1]; !ok {
			t.Errorf("Casbin 存在未登记 API: %s %s", rule.V2, rule.V1)
		}
	}
}
