package initialize

import "testing"

// casbin 规则必须与 sys_apis 登记一一对应：只在 casbin 有、sys_apis 没登记的接口，
// 在角色权限页不可见，管理员下次保存角色时授权会被整体清掉（见 PR #67 的线上事故）。
func TestCasbinPathsMatchAPIEntities(t *testing.T) {
	t.Parallel()

	apiSet := make(map[string]struct{}, len(apiEntities))
	for _, entry := range apiEntities {
		key := entry.Method + " " + entry.Path
		if _, exists := apiSet[key]; exists {
			t.Fatalf("duplicate API entry %q", key)
		}
		apiSet[key] = struct{}{}
	}

	casbinSet := make(map[string]struct{}, len(adminAPIPaths)+len(consumerReadAPIPaths))
	for _, p := range adminAPIPaths {
		casbinSet[p.Method+" "+p.Path] = struct{}{}
	}
	for _, p := range consumerReadAPIPaths {
		key := p.Method + " " + p.Path
		if _, exists := casbinSet[key]; exists {
			t.Fatalf("path %q appears in both admin and consumer lists", key)
		}
		casbinSet[key] = struct{}{}
	}

	for key := range casbinSet {
		if _, ok := apiSet[key]; !ok {
			t.Errorf("casbin path %q not registered in sys_apis (apiEntities)", key)
		}
	}
	for key := range apiSet {
		if _, ok := casbinSet[key]; !ok {
			t.Errorf("API entry %q has no casbin rule at all (even super admin would 403)", key)
		}
	}
}

// 消费面只读接口必须覆盖每一个角色，管理面接口必须只有超管：
// 前者缺角色会让业务页面（AI生成图/视频、对话选模型）开屏 403，
// 后者多发角色等于把服务商密钥与模型配置暴露给普通账号。
func TestBuildCasbinRulesScope(t *testing.T) {
	t.Parallel()

	authorityIDs := []string{"888", "8881", "9527", "10001"}
	rules := buildCasbinRules(authorityIDs)

	if want := len(adminAPIPaths) + len(consumerReadAPIPaths)*len(authorityIDs); len(rules) != want {
		t.Fatalf("len(rules) = %d, want %d", len(rules), want)
	}

	consumerSet := make(map[string]struct{}, len(consumerReadAPIPaths))
	for _, p := range consumerReadAPIPaths {
		consumerSet[p.Method+" "+p.Path] = struct{}{}
	}

	perAuthority := make(map[string]map[string]struct{})
	for _, rule := range rules {
		if rule.Ptype != "p" {
			t.Fatalf("rule ptype = %q, want \"p\"", rule.Ptype)
		}
		if perAuthority[rule.V0] == nil {
			perAuthority[rule.V0] = make(map[string]struct{})
		}
		perAuthority[rule.V0][rule.V2+" "+rule.V1] = struct{}{}
	}

	for _, authorityID := range authorityIDs {
		covered := perAuthority[authorityID]
		for key := range consumerSet {
			if _, ok := covered[key]; !ok {
				t.Errorf("authority %s missing consumer path %q", authorityID, key)
			}
		}
		if authorityID == superAdminAuthorityIDText {
			continue
		}
		for key := range covered {
			if _, ok := consumerSet[key]; !ok {
				t.Errorf("authority %s got non-consumer path %q", authorityID, key)
			}
		}
	}

	superAdmin := perAuthority[superAdminAuthorityIDText]
	for _, p := range adminAPIPaths {
		if _, ok := superAdmin[p.Method+" "+p.Path]; !ok {
			t.Errorf("super admin missing admin path %s %s", p.Method, p.Path)
		}
	}
}
