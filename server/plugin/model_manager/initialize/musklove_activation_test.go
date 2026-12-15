package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// API 导入可以分别保存服务商和模型，未必经过页面上的整组开关。
func TestMuskLoveAIActivationOrder(t *testing.T) {
	for _, order := range []string{"provider-first", "model-first", "enable-single-model"} {
		t.Run(order, func(t *testing.T) {
			ctx := context.Background()
			db := setupModelManagerDB(t)
			initSystemProviders(ctx)
			var p model.ModelProvider
			if err := db.Where("type = ?", model.ProviderTypeMuskLoveAI.String()).First(&p).Error; err != nil {
				t.Fatal(err)
			}
			m := model.Model{ProviderId: p.ID, ModelType: "llm", Name: "demo-llm", Status: boolPtr(order != "enable-single-model")}
			ms := &service.ModelService{}
			enableProvider := func() {
				t.Helper()
				k := "test-only"
				p.Status = boolPtr(true)
				if err := (&service.ProviderService{}).UpdateProvider(ctx, &p, &k, nil, nil, nil, nil); err != nil {
					t.Fatal(err)
				}
			}
			expectUnset := func() {
				t.Helper()
				var n int64
				if err := db.Model(&model.ModelDefault{}).Where("\"key\" IN ?", []string{model.DefaultKeyLLM, model.DefaultKeyFast}).Count(&n).Error; err != nil || n != 0 {
					t.Fatalf("incomplete configuration created %d defaults: %v", n, err)
				}
			}
			if order != "model-first" {
				enableProvider()
				expectUnset()
			}
			if err := ms.CreateModel(ctx, &m); err != nil {
				t.Fatal(err)
			}
			switch order {
			case "model-first":
				expectUnset()
				enableProvider()
			case "enable-single-model":
				expectUnset()
				m.Status = boolPtr(true)
				if err := ms.UpdateModel(ctx, &m); err != nil {
					t.Fatal(err)
				}
			}
			for _, route := range []string{model.DefaultKeyLLM, model.DefaultKeyFast} {
				target, err := (&service.DefaultService{}).GetDefault(ctx, route)
				if err != nil || target.ID != m.ID || target.Provider.ID != p.ID || target.Provider.BaseUrl != "https://api.muskloveai.com/v1" {
					t.Fatalf("missing or incorrect %s route: %v", route, err)
				}
			}
		})
	}
}
