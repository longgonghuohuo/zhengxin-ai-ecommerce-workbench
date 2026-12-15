package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
)

func TestBootstrapDashScopeFromEnvRequiresExplicitSecret(t *testing.T) {
	db := setupModelManagerDB(t)
	t.Setenv("NUWA_DASHSCOPE_API_KEY", "")

	if err := bootstrapDashScopeFromEnv(context.Background()); err != nil {
		t.Fatalf("empty bootstrap should be a no-op: %v", err)
	}

	var count int64
	if err := db.Model(&model.ModelProvider{}).
		Where("type IN ?", []string{dashScopeLLMProviderType, dashScopeASRProviderType}).
		Count(&count).Error; err != nil {
		t.Fatalf("count providers failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("providers must not be seeded without an explicit secret, got %d", count)
	}
}

func TestBootstrapDashScopeFromEnvSeedsCallableModelsAndCanSelectDefaults(t *testing.T) {
	db := setupModelManagerDB(t)
	t.Setenv("NUWA_DASHSCOPE_API_KEY", "test-dashscope-key")
	t.Setenv("NUWA_DASHSCOPE_SET_DEFAULTS", "true")
	t.Setenv("NUWA_DASHSCOPE_LLM_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions")

	if err := db.Create(&model.ModelDefault{Key: model.DefaultKeyLLM, ModelId: 999}).Error; err != nil {
		t.Fatalf("seed stale default failed: %v", err)
	}
	if err := bootstrapDashScopeFromEnv(context.Background()); err != nil {
		t.Fatalf("first bootstrap failed: %v", err)
	}
	if err := bootstrapDashScopeFromEnv(context.Background()); err != nil {
		t.Fatalf("second bootstrap failed: %v", err)
	}

	var providers []model.ModelProvider
	if err := db.Where("type IN ?", []string{dashScopeLLMProviderType, dashScopeASRProviderType}).
		Order("type asc").Find(&providers).Error; err != nil {
		t.Fatalf("load providers failed: %v", err)
	}
	if len(providers) != 2 {
		t.Fatalf("expected two idempotent providers, got %d", len(providers))
	}
	for _, provider := range providers {
		if provider.ApiKey != "test-dashscope-key" || provider.Status == nil || !*provider.Status {
			t.Fatalf("provider %s is not usable after bootstrap", provider.Type)
		}
		if provider.Type == dashScopeLLMProviderType && provider.BaseUrl != dashScopeLLMBaseURL {
			t.Fatalf("LLM base URL must be normalized to the API root, got %s", provider.BaseUrl)
		}
	}

	expected := map[string]struct {
		modelType   string
		inputPrice  float64
		outputPrice float64
		hourPrice   float64
	}{
		"qwen3.8-max":                        {modelType: "llm", inputPrice: 12, outputPrice: 36},
		"qwen3.7-plus":                       {modelType: "llm", inputPrice: 2, outputPrice: 8},
		"qwen-audio-3.0-asr-flash-filetrans": {modelType: "asr", hourPrice: 0.792},
	}
	for name, want := range expected {
		var selected model.Model
		if err := db.Where("name = ?", name).First(&selected).Error; err != nil {
			t.Fatalf("load seeded model %s failed: %v", name, err)
		}
		if selected.ModelType != want.modelType || selected.Status == nil || !*selected.Status ||
			selected.InputPrice != want.inputPrice || selected.OutputPrice != want.outputPrice || selected.HourPrice != want.hourPrice {
			t.Fatalf("unexpected model seed for %s: %+v", name, selected)
		}
	}

	assertDashScopeDefault(t, db, model.DefaultKeyLLM, "qwen3.8-max")
	assertDashScopeDefault(t, db, model.DefaultKeyFast, "qwen3.7-plus")
	assertDashScopeDefault(t, db, model.DefaultKeyASR, "qwen-audio-3.0-asr-flash-filetrans")
}

func assertDashScopeDefault(t *testing.T, db *gorm.DB, key, modelName string) {
	t.Helper()
	var selected model.Model
	if err := db.Where("name = ?", modelName).First(&selected).Error; err != nil {
		t.Fatalf("load model %s failed: %v", modelName, err)
	}
	var configured model.ModelDefault
	if err := db.Where("\"key\" = ?", key).First(&configured).Error; err != nil {
		t.Fatalf("load default %s failed: %v", key, err)
	}
	if configured.ModelId != selected.ID {
		t.Fatalf("default %s expected %s (%d), got %d", key, modelName, selected.ID, configured.ModelId)
	}
}
