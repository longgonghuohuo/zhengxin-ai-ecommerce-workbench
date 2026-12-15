package catalog

import "testing"

func TestReviewedSceneClassification(t *testing.T) {
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Categories) != 12 {
		t.Fatalf("categories = %d, want 12", len(m.Categories))
	}
	keys := make(map[string]bool)
	for _, c := range m.Categories {
		if keys[c.Key] {
			t.Fatalf("duplicate category %q", c.Key)
		}
		keys[c.Key] = true
	}
	for _, a := range m.Assets {
		if !keys[a.Category] {
			t.Fatalf("unknown category for %s: %s", a.Name, a.Category)
		}
	}
	for name, want := range map[string]string{
		"售后争议证据智能体":         "sales-service",
		"跨境物流订舱智能体":         "supply-logistics",
		"多平台订单对账智能体":        "finance-analysis",
		"批量改价风控智能体":         "finance-analysis",
		"跨平台采购优化智能体":        "supply-logistics",
		"搜索广告出价优化智能体":       "marketing-ads",
		"大促活动配置智能体":         "marketing-ads",
		"独立站品牌装修智能体":        "store-operations",
		"跨境店铺诊断智能体":         "store-operations",
		"受限商品恢复智能体":         "store-operations",
		"Listing 合规证据审查智能体": "store-operations",
		"商品变体治理智能体":         "store-operations",
		"小红书买家分享图 Skill":    "image-design",
		"小红书视频 Skill":       "video-content",
		"小红书爆文正文 Skill":     "content-marketing",
		"BOSS知识IP人才筛选Skill": "people-organization",
		"客户新建的小红书万能助手":      "",
	} {
		if got := m.Classify(name); got != want {
			t.Errorf("Classify(%q) = %q, want %q", name, got, want)
		}
	}
}
