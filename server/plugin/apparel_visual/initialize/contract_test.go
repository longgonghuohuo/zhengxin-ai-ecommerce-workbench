package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// A route without a matching API entry cannot receive role permissions through
// the admin UI; a stale entry grants a permission with no reachable operation.
func TestRegisteredAPIsMatchRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousPrefix := global.GVA_CONFIG.System.RouterPrefix
	t.Cleanup(func() { global.GVA_CONFIG.System.RouterPrefix = previousPrefix })
	global.GVA_CONFIG.System.RouterPrefix = ""
	engine := gin.New()
	Router(engine)
	routes := make(map[string]bool)
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, api := range apparelVisualAPIs {
		key := api.Method + " " + api.Path
		if !routes[key] {
			t.Errorf("registered API has no route: %s", key)
		}
		delete(routes, key)
	}
	for key := range routes {
		t.Errorf("route missing API registration: %s", key)
	}
}
