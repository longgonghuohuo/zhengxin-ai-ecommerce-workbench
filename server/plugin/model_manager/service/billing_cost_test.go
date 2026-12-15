package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// TestLLMCostForModel 核对对话计费核心公式：金额(分) = (输入token×输入价 + 输出token×输出价)/百万 × 倍率 × 100
func TestLLMCostForModel(t *testing.T) {
	cases := []struct {
		name       string
		in, out    float64 // 元/百万token
		mult       float64
		prompt     int
		completion int
		wantCents  int
	}{
		// (1000*15 + 500*60)/1e6 = 0.045 元；×倍率2 = 0.09 元 = 9 分
		{"claude-like", 15, 60, 2, 1000, 500, 9},
		// (2000*1 + 1000*2)/1e6 = 0.004 元；×1 = 0.004 元 = 0.4 分 → 截断 floor 到最小 1 分
		{"cheap-floor", 1, 2, 1, 2000, 1000, 1},
		// 未配价（价格全 0）→ 0 分，不扣
		{"free-model", 0, 0, 1, 5000, 5000, 0},
		// 倍率兜底：mult<=0 视为 1。 (1e6*3 + 0)/1e6 = 3 元 = 300 分
		{"mult-zero-fallback", 3, 3, 0, 1_000_000, 0, 300},
	}
	for _, c := range cases {
		mdl := model.Model{
			Name:        c.name,
			InputPrice:  c.in,
			OutputPrice: c.out,
			Provider:    model.ModelProvider{BillingMultiplier: c.mult},
		}
		// cachedTokens=0：这些用例不涉及提示词缓存命中，缓存折扣另有覆盖
		gotCents, gotName := LLMCostForModel(mdl, c.prompt, c.completion, 0)
		if gotCents != c.wantCents {
			t.Errorf("%s: cents = %d, want %d", c.name, gotCents, c.wantCents)
		}
		if gotName != c.name {
			t.Errorf("%s: name = %q, want %q", c.name, gotName, c.name)
		}
	}
}

func TestASRPointsForModelUsesSelectedModelPriceAndProviderMultiplier(t *testing.T) {
	db := setupModelManagerTestDB(t)
	provider := createTestProvider(t, db, 701, true)
	provider.BillingMultiplier = 2
	if err := db.Model(&provider).Update("billing_multiplier", 2).Error; err != nil {
		t.Fatal(err)
	}
	status := true
	selected := model.Model{
		GVA_MODEL: global.GVA_MODEL{ID: 702}, ProviderId: provider.ID, Name: "selected-asr",
		ModelType: "asr", Status: &status, HourPrice: 3,
	}
	if err := db.Create(&selected).Error; err != nil {
		t.Fatal(err)
	}

	points, err := ASRPointsForModel(context.Background(), selected.ID, 1800)
	if err != nil {
		t.Fatal(err)
	}
	// 半小时 × 3 元/小时 × 2 倍率 = 3 元 = 300 积分。
	if points != 300 {
		t.Fatalf("selected ASR points = %d, want 300", points)
	}
}
