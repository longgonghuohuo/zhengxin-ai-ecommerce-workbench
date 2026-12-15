package system

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

func TestApparelMenuLinksBusinessDependenciesWithoutGrantManagement(t *testing.T) {
	t.Parallel()
	apis := []system.SysApi{
		{Path: "/apparelVisual/createApparelTask", Method: "POST"},
		{Path: "/apparelVisual/retryApparelResult", Method: "POST"},
		{Path: "/detailPageGenerator/createTask", Method: "POST"},
		{Path: "/detailPageGenerator/retryResult", Method: "POST"},
		{Path: "/mediaLibrary/getAssetList", Method: "GET"},
		{Path: "/mediaLibrary/uploadAssets", Method: "POST"},
		{Path: "/mediaLibrary/previewAsset", Method: "GET"},
		{Path: "/visualAccess/getCompanyList", Method: "GET"},
		{Path: "/visualAccess/getCompanyModuleGrants", Method: "GET"},
		{Path: "/visualAccess/setCompanyModuleGrants", Method: "POST"},
		{Path: "/visualAccess/getModuleCatalog", Method: "POST"},
		{Path: "/MM/provider/create", Method: "POST"},
		{Path: "/mediaLibrary/deleteAsset", Method: "DELETE"},
	}
	names := derivePluginNames([]string{
		"plugins/apparel-visual/pages/product-set-page.tsx",
		"plugins/apparel-visual/pages/garment-swap.tsx",
		"plugins/visual-access/pages/company-modules-page.tsx",
	})
	grants := resolveGrants(names, apis)
	got := make(map[string]bool, len(grants))
	for _, grant := range grants {
		got[grant.Method+" "+grant.Path] = true
	}
	for _, want := range apis[:7] {
		if !got[want.Method+" "+want.Path] {
			t.Errorf("apparel menu missing business dependency %s %s", want.Method, want.Path)
		}
	}
	for _, banned := range apis[7:] {
		if got[banned.Method+" "+banned.Path] {
			t.Errorf("apparel menu grants unrelated management API %s %s", banned.Method, banned.Path)
		}
	}
	if len(grants) != 7 {
		t.Errorf("apparel menu grants=%v, want exactly the 7 registered business dependencies", grants)
	}
}

func TestRetiredVisualAccessHasNoAPILinkage(t *testing.T) {
	if _, exists := pluginAPILinks["visual-access"]; exists {
		t.Fatal("retired plugin still mapped")
	}
	grants := resolveGrants([]string{"visual-access"}, []system.SysApi{{Path: "/visualAccess/getModuleCatalog", Method: "GET"}})
	if len(grants) != 0 {
		t.Fatalf("retired feature got grants: %v", grants)
	}
}
