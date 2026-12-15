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
	registered := make(map[string]struct{}, len(detailPageGeneratorAPIs))
	for _, api := range detailPageGeneratorAPIs {
		key := api.Method + " " + api.Path
		registered[key] = struct{}{}
		if _, ok := routes[key]; !ok {
			t.Errorf("sys_apis 登记了 %s，但 Gin 路由未注册", key)
		}
	}
	// The reverse direction matters more in practice: a route that is not in
	// sys_apis gets no casbin policy, so every caller including the super admin
	// hits 403 with nothing in the permission UI to flip.
	for key := range routes {
		if _, ok := registered[key]; !ok {
			t.Errorf("Gin 注册了路由 %s，但 sys_apis 未登记，将导致 casbin 403", key)
		}
	}
}
