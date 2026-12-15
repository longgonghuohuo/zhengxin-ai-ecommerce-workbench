package initialize

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/router"
)

func TestRouterMatchesRegisteredPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	router.Router.CustomerIntelligence.Init(engine.Group(""))

	routes := engine.Routes()
	actual := make(map[string]struct{}, len(routes))
	for _, route := range routes {
		actual[route.Method+":"+route.Path] = struct{}{}
	}
	if len(actual) != len(apiPermissions) {
		t.Fatalf("registered routes = %d, permissions = %d", len(actual), len(apiPermissions))
	}
	for _, permission := range apiPermissions {
		key := permission.Method + ":" + permission.Path
		if _, ok := actual[key]; !ok {
			t.Errorf("permission %s has no matching route", key)
		}
	}
	if _, ok := actual[http.MethodPost+":"+"/customerIntelligence/askCustomerSession"]; !ok {
		t.Error("customer session ask route is missing")
	}
}

func TestMenuComponentsExist(t *testing.T) {
	for _, tree := range customerIntelligenceMenus {
		assertMenuComponentsExist(t, tree)
	}
}

func assertMenuComponentsExist(t *testing.T, node menuNode) {
	t.Helper()
	component := node.Menu.Component
	if component == "" {
		t.Fatalf("menu %s has empty component", node.Menu.Name)
	}
	path := filepath.Join("..", "..", "..", "..", "web", "src", filepath.FromSlash(component))
	if _, err := os.Stat(path); err != nil {
		t.Errorf("menu %s component %s missing: %v", node.Menu.Name, component, err)
	}
	for _, child := range node.Children {
		assertMenuComponentsExist(t, child)
	}
}

func TestGormIsSafeWithoutCustomerTables(t *testing.T) {
	Gorm(context.Background())
}
