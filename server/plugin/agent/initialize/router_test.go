package initialize

import (
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	agentPermission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/permission"
)

func TestRouterDoesNotExposeAnonymousPublicChat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Router(engine)

	for _, route := range engine.Routes() {
		if strings.HasPrefix(route.Path, "/agent/public/") {
			t.Fatalf("anonymous public chat route must stay disabled: %s %s", route.Method, route.Path)
		}
	}
}

func TestEnterpriseRolesCannotManageAgentCategories(t *testing.T) {
	t.Parallel()

	writes := []string{
		"/agent/category/assignAgentCategory",
		"/agent/category/createAgentCategory",
		"/agent/category/updateAgentCategory",
		"/agent/category/deleteAgentCategory",
		"/agent/category/reorderAgentCategories",
	}
	for _, path := range writes {
		if !slices.Contains(enterpriseAgentExclusions, path) {
			t.Fatalf("enterprise category write must stay excluded from Casbin grants: %s", path)
		}
	}
}

func TestAgentCategoryManagerRolesStayExplicit(t *testing.T) {
	t.Parallel()

	want := []uint{888, 1112, 8886, 9999}
	if got := agentPermission.AgentCategoryManagerAuthorityIDs(); !slices.Equal(got, want) {
		t.Fatalf("category manager roles = %v, want %v", got, want)
	}
}

func TestAgentCategoryManagerGrantsStayMinimal(t *testing.T) {
	t.Parallel()

	wantPrefixes := []string{
		"/agent/category/",
	}
	if !slices.Equal(agentCategoryManagerAPIPrefixes, wantPrefixes) {
		t.Fatalf("category manager API prefixes = %v, want %v", agentCategoryManagerAPIPrefixes, wantPrefixes)
	}
	wantPaths := []string{
		"/agent/getAgentList",
		"/agent/getAgentCategoryGroups",
	}
	if !slices.Equal(agentCategoryManagerAPIPaths, wantPaths) {
		t.Fatalf("category manager API paths = %v, want %v", agentCategoryManagerAPIPaths, wantPaths)
	}
	if wantMenus := []string{"Agent", "AgentList"}; !slices.Equal(agentCategoryManagerMenuNames, wantMenus) {
		t.Fatalf("category manager menus = %v, want %v", agentCategoryManagerMenuNames, wantMenus)
	}
}
