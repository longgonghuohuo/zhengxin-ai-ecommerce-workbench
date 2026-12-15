package initialize

import (
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

func TestRoutesAPIsAndCasbinStayAligned(t *testing.T) {
	old := global.GVA_CONFIG.System.RouterPrefix
	global.GVA_CONFIG.System.RouterPrefix = ""
	t.Cleanup(func() { global.GVA_CONFIG.System.RouterPrefix = old })
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Router(engine)
	routes := map[string]bool{}
	for _, r := range engine.Routes() {
		routes[r.Method+" "+r.Path] = true
	}
	rules := lowAngleFashionCasbinRules()
	if len(rules) != len(lowAngleFashionAPIs) || len(routes) != len(rules) {
		t.Fatal("API, route and permission counts differ")
	}
	for i, a := range lowAngleFashionAPIs {
		if !routes[a.Method+" "+a.Path] {
			t.Errorf("unregistered API %s", a.Path)
		}
		if rules[i].V0 != "888" || rules[i].V1 != a.Path || rules[i].V2 != a.Method {
			t.Errorf("invalid permission for %s", a.Path)
		}
	}
	if _, err := os.Stat("../../../../web/src/plugins/low-angle-fashion/pages/low-angle-fashion-page.tsx"); err != nil {
		t.Fatalf("menu component missing: %v", err)
	}
}
