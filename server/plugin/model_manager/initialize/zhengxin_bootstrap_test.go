package initialize

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
)

func TestBootstrapZhengxinFromEnvIsExplicitAndIdempotent(t *testing.T) {
	db := setupModelManagerDB(t)
	t.Setenv("NUWA_ZHENGXIN_API_KEY", "")

	if err := bootstrapZhengxinFromEnv(context.Background()); err != nil {
		t.Fatalf("empty bootstrap should be a no-op: %v", err)
	}
	var count int64
	if err := db.Model(&model.ModelProvider{}).Where("name = ?", "MuskLove AI").Count(&count).Error; err != nil {
		t.Fatalf("count provider failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("provider must not be seeded without explicit secret, got %d", count)
	}

	initSystemProviders(context.Background())
	initSystemModels(context.Background())
	var preset model.ModelProvider
	if err := db.Where("type = ? AND is_system = ?", "muskloveai", true).First(&preset).Error; err != nil {
		t.Fatal(err)
	}
	t.Setenv("NUWA_ZHENGXIN_API_KEY", "test-api-key")
	if err := bootstrapZhengxinFromEnv(context.Background()); err != nil {
		t.Fatalf("first bootstrap failed: %v", err)
	}
	if err := db.Model(&model.ModelDefault{}).
		Where("\"key\" = ?", model.DefaultKeyLLM).
		Update("model_id", 999).Error; err != nil {
		t.Fatalf("simulate administrator default change failed: %v", err)
	}
	if err := bootstrapZhengxinFromEnv(context.Background()); err != nil {
		t.Fatalf("second bootstrap failed: %v", err)
	}

	var provider model.ModelProvider
	if err := db.Where("name = ?", "MuskLove AI").First(&provider).Error; err != nil {
		t.Fatalf("load provider failed: %v", err)
	}
	if err := db.Model(&model.ModelProvider{}).Where("type = ?", "muskloveai").Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("expected exactly one system gateway, got %d: %v", count, err)
	}
	if provider.ID != preset.ID || !provider.IsSystem || provider.Status == nil || !*provider.Status ||
		provider.ApiKey != "test-api-key" || provider.BaseUrl != "https://api.muskloveai.com/v1" {
		t.Fatalf("unexpected provider bootstrap: base=%q hasKey=%t", provider.BaseUrl, provider.ApiKey != "")
	}
	var modelCount int64
	if err := db.Model(&model.Model{}).Where("provider_id = ?", provider.ID).Count(&modelCount).Error; err != nil {
		t.Fatalf("count models failed: %v", err)
	}
	if modelCount != 4 {
		t.Fatalf("expected four idempotent models, got %d", modelCount)
	}

	expectedDefaults := map[string]string{
		model.DefaultKeyLLM:       "gpt-5.4-mini",
		model.DefaultKeyFast:      "gpt-4o-mini",
		model.DefaultKeyVision:    "gpt-4o",
		model.DefaultKeyEmbedding: "text-embedding-3-small",
	}
	for key, modelName := range expectedDefaults {
		var seededModel model.Model
		if err := db.Where("provider_id = ? AND name = ?", provider.ID, modelName).First(&seededModel).Error; err != nil {
			t.Fatalf("load seeded model %s failed: %v", modelName, err)
		}
		var configured model.ModelDefault
		if err := db.Where("\"key\" = ?", key).First(&configured).Error; err != nil {
			t.Fatalf("load default %s failed: %v", key, err)
		}
		if key == model.DefaultKeyLLM {
			if configured.ModelId != 999 {
				t.Fatalf("administrator-selected default was overwritten: got %d", configured.ModelId)
			}
			continue
		}
		if configured.ModelId != seededModel.ID {
			t.Fatalf("default %s expected model %s (id %d), got id %d", key, modelName, seededModel.ID, configured.ModelId)
		}
	}
}

func TestZhengxinBootstrapIsolatesCredentials(t *testing.T) {
	db := setupModelManagerDB(t)
	ctx := context.Background()
	other := model.ModelProvider{Name: "MuskLove AI", Type: "custom", BaseUrl: "https://existing.invalid/v1", ApiKey: "test-existing"}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	t.Setenv("NUWA_ZHENGXIN_API_KEY", "  test-new  ")
	if err := bootstrapZhengxinFromEnv(ctx); err != nil {
		t.Fatal(err)
	}
	var original, gateway model.ModelProvider
	if err := db.First(&original, other.ID).Error; err != nil {
		t.Fatal(err)
	}
	if original.ApiKey != other.ApiKey || original.BaseUrl != other.BaseUrl || original.IsSystem || original.Type != "custom" {
		t.Fatal("custom provider was changed")
	}
	if err := db.Where("type = ? AND is_system = ?", "muskloveai", true).First(&gateway).Error; err != nil {
		t.Fatal(err)
	}
	if gateway.ApiKey != "test-new" || gateway.BaseUrl != "https://api.muskloveai.com/v1" {
		t.Fatal("new credential did not use the preset gateway")
	}
}

func TestZhengxinBootstrapExplicitOverrides(t *testing.T) {
	db := setupModelManagerDB(t)
	ctx := context.Background()
	initSystemProviders(ctx)
	t.Setenv("NUWA_ZHENGXIN_API_KEY", "test-override")
	t.Setenv("NUWA_ZHENGXIN_PROVIDER_NAME", "Example Gateway")
	t.Setenv("NUWA_ZHENGXIN_BASE_URL", "https://cn.muskloveai.com/v1/")
	t.Setenv("NUWA_ZHENGXIN_LLM_MODEL", "example-chat")
	if err := bootstrapZhengxinFromEnv(ctx); err != nil {
		t.Fatal(err)
	}
	var provider model.ModelProvider
	if err := db.Where("type = ?", "muskloveai").First(&provider).Error; err != nil {
		t.Fatal(err)
	}
	if provider.BaseUrl != "https://cn.muskloveai.com/v1" || provider.Name != "Example Gateway" || !provider.IsSystem {
		t.Fatal("explicit settings not applied")
	}
	var count int64
	if err := db.Model(&model.Model{}).Where("provider_id = ? AND name = ?", provider.ID, "example-chat").Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("expected one custom model, got %d: %v", count, err)
	}
	t.Setenv("NUWA_ZHENGXIN_BASE_URL", "bad-address")
	if err := bootstrapZhengxinFromEnv(ctx); err == nil {
		t.Fatal("invalid base URL accepted")
	}
	t.Setenv("NUWA_ZHENGXIN_BASE_URL", "https://example.invalid/v1")
	if err := bootstrapZhengxinFromEnv(ctx); err == nil {
		t.Fatal("non-relay base URL accepted")
	}
}

func setupModelManagerDB(t *testing.T) *gorm.DB {
	t.Helper()
	for _, suffix := range []string{"API_KEY", "BASE_URL", "PROVIDER_NAME", "LLM_MODEL", "FAST_MODEL", "VISION_MODEL", "EMBEDDING_MODEL"} {
		t.Setenv("NUWA_ZHENGXIN_"+suffix, "")
	}
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "model-manager.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db failed: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test db handle: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.ModelProvider{}, &model.Model{}, &model.ModelDefault{}); err != nil {
		t.Fatalf("migrate test db failed: %v", err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = previousDB
	})
	return db
}
