package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestSeedance720pSeedPrices(t *testing.T) {
	wants := map[string]float64{
		"doubao-seedance-2-5-260628":      3.024,
		"doubao-seedance-2-0-mini-260615": 0.398,
		"doubao-seedance-2-0-260128":      1.988,
		"doubao-seedance-2-0-fast-260128": 1.198,
	}
	for modelName, want := range wants {
		price, ok := modelPrices[modelName]
		if !ok {
			t.Errorf("modelPrices 缺少 %s", modelName)
			continue
		}
		if price.Second != want {
			t.Errorf("modelPrices[%q].Second=%v，期望 720p 基准售价 %v", modelName, price.Second, want)
		}
	}
}

// TestMigrateSeedanceVideoBasePrices 存量「一口价/秒」行必须迁移为 720p 基准价，
// 且不在已知历史值集合内的管理员自定价保持原样。
func TestMigrateSeedanceVideoBasePrices(t *testing.T) {
	db := setupModelManagerDB(t)
	provider := model.ModelProvider{Name: "火山引擎", Type: "volcengine", IsSystem: true}
	provider.ID = 111
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}
	rows := []struct {
		id    uint
		name  string
		price float64
		want  float64
	}{
		{301, "doubao-seedance-2-0-260128", 0.99, 1.988},     // 生产实况值 → 迁移
		{302, "doubao-seedance-2-0-fast-260128", 0.6, 1.198}, // 生产实况值 → 迁移
		{303, "doubao-seedance-2-0-mini-260615", 1.0, 0.398}, // 行 69 改名遗留的 1.0 Pro 价 → 迁移
		{304, "doubao-seedance-2-5-260628", 5.5, 5.5},        // 自定价 → 不动
	}
	for _, r := range rows {
		m := model.Model{ProviderId: provider.ID, Name: r.name, ModelType: "video", SecondPrice: r.price}
		m.ID = r.id
		if err := db.Create(&m).Error; err != nil {
			t.Fatalf("create model %s failed: %v", r.name, err)
		}
	}

	migrateSeedanceVideoBasePrices(context.Background())
	migrateSeedanceVideoBasePrices(context.Background()) // 幂等：第二次不应改变结果

	for _, r := range rows {
		var got model.Model
		if err := db.First(&got, r.id).Error; err != nil {
			t.Fatalf("load model %s failed: %v", r.name, err)
		}
		if got.SecondPrice != r.want {
			t.Errorf("%s second_price=%v，期望 %v", r.name, got.SecondPrice, r.want)
		}
	}
}
