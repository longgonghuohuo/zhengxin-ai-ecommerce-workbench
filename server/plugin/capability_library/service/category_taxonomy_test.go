package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
)

func TestBuildCategoryTreeIncludesDefaultsAndDynamicValues(t *testing.T) {
	tree := buildCategoryTree([]model.CapabilityAsset{
		{PrimaryCategory: "服饰鞋包", SecondaryCategory: "舞台服"},
		{PrimaryCategory: "新兴品类", SecondaryCategory: "新品类A"},
	})
	if len(tree) < len(defaultCategoryTree)+1 {
		t.Fatalf("category tree length = %d, want at least %d", len(tree), len(defaultCategoryTree)+1)
	}
	if tree[0].PrimaryCategory != "通用" || tree[1].PrimaryCategory != "服饰鞋包" {
		t.Fatalf("default order changed: %#v", tree[:2])
	}
	if tree[1].SecondaryCategories[0] != "女装" || tree[1].SecondaryCategories[1] != "内衣" {
		t.Fatalf("服饰鞋包 secondary order changed: %#v", tree[1].SecondaryCategories)
	}

	secondaryByPrimary := make(map[string]map[string]struct{}, len(tree))
	for _, option := range tree {
		secondaryByPrimary[option.PrimaryCategory] = make(map[string]struct{}, len(option.SecondaryCategories))
		for _, secondary := range option.SecondaryCategories {
			secondaryByPrimary[option.PrimaryCategory][secondary] = struct{}{}
		}
	}
	for _, required := range []string{"女装", "内衣", "家居服", "舞台服"} {
		if _, exists := secondaryByPrimary["服饰鞋包"][required]; !exists {
			t.Errorf("服饰鞋包 missing secondary %q", required)
		}
	}
	if _, exists := secondaryByPrimary["新兴品类"]["新品类A"]; !exists {
		t.Errorf("dynamic category missing")
	}
}
