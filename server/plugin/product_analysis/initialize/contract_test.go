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
	for _, api := range productAnalysisAPIs {
		key := api.Method + " " + api.Path
		if _, ok := routes[key]; !ok {
			t.Errorf("sys_apis 登记了 %s，但 Gin 路由未注册", key)
		}
	}
}

func TestMenuComponentUsesNativePluginPage(t *testing.T) {
	const expected = "plugins/product-analysis/pages/product-analysis-page.tsx"
	if productAnalysisMenuName != "ProductAnalysis" {
		t.Fatalf("unexpected menu name: %s", productAnalysisMenuName)
	}
	if productAnalysisMenuComponent != expected {
		t.Fatalf("unexpected menu component: %s", productAnalysisMenuComponent)
	}
}
