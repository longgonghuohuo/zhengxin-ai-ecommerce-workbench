package initialize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// sys_apis 登记与 Gin 路由必须一一对应。
// 只登记不注册 → 前端授权了却 404；只注册不登记 → 角色权限页里勾不到，业务角色永远 403。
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

	for _, api := range promoImageExperimentAPIs {
		key := api.Method + " " + api.Path
		if _, ok := routes[key]; !ok {
			t.Errorf("sys_apis 登记了 %s，但 Gin 路由未注册", key)
		}
	}
	for key := range routes {
		found := false
		for _, api := range promoImageExperimentAPIs {
			if api.Method+" "+api.Path == key {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Gin 注册了 %s，但没有登记进 sys_apis，业务角色将永远无法被授权", key)
		}
	}
}

// 默认只给超管发权限，不得预置任何业务角色。
func TestDefaultCasbinRulesOnlyGrantSuperAdmin(t *testing.T) {
	rules := promoImageExperimentCasbinRules()
	if len(rules) != len(promoImageExperimentAPIs) {
		t.Fatalf("Casbin 规则数量 = %d，API 数量 = %d", len(rules), len(promoImageExperimentAPIs))
	}
	for _, rule := range rules {
		if rule.Ptype != "p" || rule.V0 != "888" {
			t.Fatalf("默认权限不得授予业务角色: %+v", rule)
		}
	}
}

// 路径不得使用 :id 这类路径参数。
func TestRoutesUseNoPathParameters(t *testing.T) {
	for _, api := range promoImageExperimentAPIs {
		if strings.Contains(api.Path, ":") || strings.Contains(api.Path, "*") {
			t.Errorf("接口路径不得使用路径参数: %s", api.Path)
		}
	}
}

// 菜单里配的组件路径必须真实存在，否则前端动态加载会静默拿不到页面。
func TestMenuComponentsExistOnDisk(t *testing.T) {
	webSrc := filepath.Join("..", "..", "..", "..", "web", "src")
	if _, err := os.Stat(webSrc); err != nil {
		t.Skipf("未找到前端源码目录，跳过菜单组件检查: %v", err)
	}

	components := []string{
		"plugins/promo-image-experiment/pages/promo-image-experiment-page.tsx",
		"plugins/promo-image-experiment/pages/promo-image-evidence-page.tsx",
	}
	for _, component := range components {
		if _, err := os.Stat(filepath.Join(webSrc, filepath.FromSlash(component))); err != nil {
			t.Errorf("菜单配置的组件不存在: %s (%v)", component, err)
		}
	}
}
