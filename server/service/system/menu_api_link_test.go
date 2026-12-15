package system

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
)

func TestPluginNameFromComponent(t *testing.T) {
	t.Parallel()
	cases := []struct {
		component string
		want      string
		ok        bool
	}{
		{"plugins/ai-image-gen/pages/ai-image-page.tsx", "ai-image-gen", true},
		{"/plugins/capability-library/pages/index.tsx", "capability-library", true},
		{"features/role/pages/RolePage.tsx", "", false},
		{"components/layout/RouterHolder.tsx", "", false},
		{"plugins/", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := pluginNameFromComponent(c.component)
		if got != c.want || ok != c.ok {
			t.Errorf("pluginNameFromComponent(%q) = (%q,%v), want (%q,%v)", c.component, got, ok, c.want, c.ok)
		}
	}
}

func TestDerivePluginNamesSkipsExcludedAndUnknown(t *testing.T) {
	t.Parallel()
	names := derivePluginNames([]string{
		"plugins/ai-image-gen/pages/a.tsx",
		"plugins/ai-image-gen/pages/b.tsx",          // 去重
		"plugins/customer-intelligence/pages/x.tsx", // Excluded
		"plugins/not-in-map-yet/pages/y.tsx",        // 未声明
		"features/user/pages/UserPage.tsx",          // 非插件菜单
	})
	if len(names) != 1 || names[0] != "ai-image-gen" {
		t.Fatalf("derivePluginNames = %v, want [ai-image-gen]", names)
	}
}

func TestResolveGrantsInstantiatesFromSysApisOnly(t *testing.T) {
	t.Parallel()
	apis := []system.SysApi{
		{Path: "/aiImageGen/aiImage/getAiImageList", Method: "GET"},
		{Path: "/aiImageGen/aiImage/createAiImage", Method: "POST"},
		{Path: "/MM/model/all", Method: "GET"},
		{Path: "/MM/provider/create", Method: "POST"}, // MM 管理面，ai-image-gen 不应拿到
		{Path: "/knowledge/base/list", Method: "GET"}, // 无关插件
	}
	grants := resolveGrants([]string{"ai-image-gen"}, apis)

	got := make(map[string]bool, len(grants))
	for _, g := range grants {
		got[g.Method+" "+g.Path] = true
	}
	for _, want := range []string{
		"GET /aiImageGen/aiImage/getAiImageList",
		"POST /aiImageGen/aiImage/createAiImage",
		"GET /MM/model/all", // ExtraRefs 精确条目
	} {
		if !got[want] {
			t.Errorf("resolveGrants 缺少 %s；got=%v", want, got)
		}
	}
	for _, banned := range []string{
		"POST /MM/provider/create",
		"GET /knowledge/base/list",
		"GET /MM/default/list", // ExtraRefs 声明了但 sys_apis 未登记 → 不得产出
	} {
		if got[banned] {
			t.Errorf("resolveGrants 不应包含 %s", banned)
		}
	}
}

func TestResolveGrantsDeduplicates(t *testing.T) {
	t.Parallel()
	apis := []system.SysApi{{Path: "/agent/getAgentList", Method: "GET"}}
	// agent 自身前缀 与 capability-library 的 ExtraPrefixes 都命中 /agent/
	grants := resolveGrants([]string{"agent", "capability-library"}, apis)
	count := 0
	for _, g := range grants {
		if g.Path == "/agent/getAgentList" && g.Method == "GET" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("重复条目应去重，got %d", count)
	}
}

// 映射表卫生：非排除项必须声明前缀，且前缀以 / 开头、以 / 结尾（否则 HasPrefix 匹配面会失控）。
func TestPluginAPILinksMapHygiene(t *testing.T) {
	t.Parallel()
	for name, link := range pluginAPILinks {
		if link.Excluded {
			continue
		}
		if len(link.Prefixes) == 0 && len(link.ExtraRefs) == 0 {
			t.Errorf("插件 %s 未声明自身前缀或精确接口", name)
		}
		for _, p := range append(append([]string{}, link.Prefixes...), link.ExtraPrefixes...) {
			if !strings.HasPrefix(p, "/") || !strings.HasSuffix(p, "/") {
				t.Errorf("插件 %s 前缀 %q 必须以 / 开头并以 / 结尾", name, p)
			}
		}
		for _, r := range link.ExtraRefs {
			if r.Path == "" || r.Method == "" {
				t.Errorf("插件 %s 存在空的 ExtraRefs 条目", name)
			}
		}
	}
	if link, ok := pluginAPILinks["customer-intelligence"]; !ok || !link.Excluded {
		t.Error("customer-intelligence 必须显式存在且 Excluded=true（敏感守卫独立管控）")
	}
	// 任何映射前缀/精确条目都不得覆盖客户情报台：这是 SensitivePermissionGuard 之外的第二道锁，
	// 防止映射表被改错后敏感接口经联动绕过守卫下发。
	for name, link := range pluginAPILinks {
		for _, p := range append(append([]string{}, link.Prefixes...), link.ExtraPrefixes...) {
			if strings.HasPrefix("/customerIntelligence/", p) || strings.HasPrefix(p, "/customerIntelligence/") {
				t.Errorf("插件 %s 的前缀 %q 覆盖了客户情报台接口", name, p)
			}
		}
		for _, r := range link.ExtraRefs {
			if strings.HasPrefix(r.Path, "/customerIntelligence/") {
				t.Errorf("插件 %s 的 ExtraRefs 覆盖了客户情报台接口 %s", name, r.Path)
			}
		}
	}
	if _, ok := pluginAPILinks["product-analysis"]; !ok {
		t.Error("product-analysis 必须在映射表中（历史上曾漏网）")
	}
}

func TestTrainingCenterLinkGrantsOnlyDeclaredReadAPIs(t *testing.T) {
	t.Parallel()
	apis := []system.SysApi{
		{Path: "/trainingCenter/getCourseList", Method: "GET"},
		{Path: "/trainingCenter/getCourse", Method: "GET"},
		{Path: "/trainingCenter/exportAllTranscripts", Method: "GET"},
		{Path: "/trainingCenter/getCourse", Method: "POST"},
		{Path: "/trainingCenter/admin", Method: "DELETE"},
	}
	grants := resolveGrants([]string{"training-center"}, apis)
	got := make(map[string]bool, len(grants))
	for _, grant := range grants {
		got[grant.Method+" "+grant.Path] = true
	}
	for _, want := range []string{
		"GET /trainingCenter/getCourseList",
		"GET /trainingCenter/getCourse",
		"GET /trainingCenter/exportAllTranscripts",
	} {
		if !got[want] {
			t.Errorf("培训中心联动缺少 %s；got=%v", want, got)
		}
	}
	for _, banned := range []string{
		"POST /trainingCenter/getCourse",
		"DELETE /trainingCenter/admin",
	} {
		if got[banned] {
			t.Errorf("培训中心联动不应授予 %s", banned)
		}
	}
	if len(grants) != 3 {
		t.Fatalf("培训中心联动应恰好授予 3 个只读接口，实际 %#v", grants)
	}
}

// 管理面高危接口（API 密钥、MCP 配置写操作）即便命中前缀也不得经联动派生。
func TestResolveGrantsFiltersExcludedAdminRefs(t *testing.T) {
	t.Parallel()
	apis := []system.SysApi{
		{Path: "/agent/getAgentList", Method: "GET"},
		{Path: "/agent/createApiKey", Method: "POST"},
		{Path: "/agent/deleteApiKey", Method: "DELETE"},
		{Path: "/MCP/getMcpServerList", Method: "GET"},
		{Path: "/MCP/createMcpServer", Method: "POST"},
		{Path: "/MCP/deleteMcpServerByIds", Method: "DELETE"},
	}
	grants := resolveGrants([]string{"agent"}, apis)
	got := make(map[string]bool, len(grants))
	for _, g := range grants {
		got[g.Method+" "+g.Path] = true
	}
	for _, want := range []string{"GET /agent/getAgentList", "GET /MCP/getMcpServerList"} {
		if !got[want] {
			t.Errorf("普通接口 %s 应被派生", want)
		}
	}
	for _, banned := range []string{
		"POST /agent/createApiKey", "DELETE /agent/deleteApiKey",
		"POST /MCP/createMcpServer", "DELETE /MCP/deleteMcpServerByIds",
	} {
		if got[banned] {
			t.Errorf("管理面接口 %s 不得经联动派生", banned)
		}
	}
}

// 「只加不删」核心：缺失计算的幂等性——第二轮（existing 已含全部派生）必须零新增。
func TestMissingPoliciesIdempotent(t *testing.T) {
	t.Parallel()
	grants := []request.CasbinInfo{
		{Path: "/capabilityLibrary/getCapabilityAssetList", Method: "GET"},
		{Path: "/capabilityLibrary/findCapabilityAsset", Method: "GET"},
	}
	first := missingPolicies("7001", grants, [][]string{
		{"7001", "/base/login", "POST"}, // 既有无关规则不受影响
	})
	if len(first) != 2 {
		t.Fatalf("首轮应补 2 条，got %d", len(first))
	}
	existing := [][]string{{"7001", "/base/login", "POST"}}
	for _, m := range first {
		existing = append(existing, m)
	}
	second := missingPolicies("7001", grants, existing)
	if len(second) != 0 {
		t.Fatalf("二轮应零新增（幂等），got %d: %v", len(second), second)
	}
}
