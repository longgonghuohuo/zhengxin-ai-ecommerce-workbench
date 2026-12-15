package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

func TestMuskLoveAIFreshInstallAndAdminConfiguration(t *testing.T) {
	db := setupModelManagerDB(t)
	ctx := context.Background()
	initSystemProviders(ctx)
	initSystemModels(ctx)
	initSystemDefaults(ctx)

	var provider model.ModelProvider
	if err := db.Preload("Models").Where("type = ?", "muskloveai").First(&provider).Error; err != nil {
		t.Fatal(err)
	}
	view := service.BuildProviderResponse(provider, true)
	if view.Name != "MuskLove AI" || view.BaseUrl != "https://api.muskloveai.com/v1" ||
		!view.IsSystem || view.Status || view.HasApiKey || view.HasApiSecret || len(view.Models) != 0 {
		t.Fatal("expected an unconfigured, disabled MuskLove AI provider with only the API URL preset")
	}

	var initialDefaults int64
	if err := db.Model(&model.ModelDefault{}).Where("\"key\" IN ?", []string{model.DefaultKeyLLM, model.DefaultKeyFast}).Count(&initialDefaults).Error; err != nil || initialDefaults != 0 {
		t.Fatalf("unexpected chat defaults before configuration: %d, %v", initialDefaults, err)
	}

	// 模拟管理员保存配置、添加并启用账户支持的模型，随后手动切换。
	provider.BaseUrl = "https://cn.muskloveai.com/v1"
	key := "test-only"
	if err := (&service.ProviderService{}).UpdateProvider(ctx, &provider, &key, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	selected := model.Model{ProviderId: provider.ID, ModelType: "llm", Name: "deepseek-v4-pro", Status: boolPtr(true)}
	models := &service.ModelService{}
	if err := models.CreateModel(ctx, &selected); err != nil {
		t.Fatal(err)
	}
	if err := models.SetTypeStatus(ctx, provider.ID, "llm", true); err != nil {
		t.Fatal(err)
	}
	defaults := &service.DefaultService{}
	backfillModelPrices(ctx)
	for _, route := range []string{model.DefaultKeyLLM, model.DefaultKeyFast} {
		loaded, err := defaults.GetDefault(ctx, route)
		if err != nil || loaded.ID != selected.ID || loaded.Provider.ID != provider.ID || loaded.InputPrice != 0 {
			t.Fatalf("unexpected initial route for %s: %v", route, err)
		}
	}
	selected = model.Model{ProviderId: provider.ID, ModelType: "llm", Name: "admin-selected", Status: boolPtr(true)}
	if err := models.CreateModel(ctx, &selected); err != nil {
		t.Fatal(err)
	}
	if err := defaults.SetDefault(ctx, request.SetDefaultRequest{Key: model.DefaultKeyLLM, ModelId: selected.ID}); err != nil {
		t.Fatal(err)
	}
	if err := models.SetTypeStatus(ctx, provider.ID, "llm", true); err != nil {
		t.Fatal(err)
	}
	initSystemProviders(ctx)
	initSystemDefaults(ctx)
	actual, err := defaults.GetDefaultLLM(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if actual.ID != selected.ID || actual.Provider.ID != provider.ID ||
		actual.Provider.BaseUrl != provider.BaseUrl || actual.Provider.ApiKey != key {
		t.Fatal("reinitialization changed the administrator's model or provider configuration")
	}
}

func TestMuskLoveAIPresetSkipsExistingInstall(t *testing.T) {
	db := setupModelManagerDB(t)
	existing := model.ModelProvider{
		Name: "OpenAI", Type: "openai", BaseUrl: "https://api.openai.com/v1",
		ApiKey: "test-only", Status: boolPtr(true), IsSystem: true,
	}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatal(err)
	}
	initSystemProviders(context.Background())
	var count int64
	if err := db.Model(&model.ModelProvider{}).Where("type = ?", "muskloveai").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	var actual model.ModelProvider
	if err := db.First(&actual, existing.ID).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 || actual.Type != existing.Type || actual.BaseUrl != existing.BaseUrl ||
		actual.ApiKey != existing.ApiKey || actual.Status == nil || !*actual.Status {
		t.Fatal("MuskLove AI preset must not change existing installations")
	}
}

func TestInitSystemModelsPreservesLegacyEmbeddingSeed(t *testing.T) {
	db := setupModelManagerDB(t)
	provider := model.ModelProvider{
		Name:     "火山引擎",
		Type:     "volcengine",
		BaseUrl:  "https://ark.cn-beijing.volces.com/api/v3",
		Status:   boolPtr(true),
		IsSystem: true,
	}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}

	legacy := model.Model{
		ProviderId:  provider.ID,
		Name:        "doubao-embedding-large-text-240915",
		DisplayName: "Administrator Legacy Embedding",
		ModelType:   "embedding",
		Status:      boolPtr(false),
		Modalities:  "text",
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("create legacy model failed: %v", err)
	}

	initSystemModels(context.Background())

	var preserved model.Model
	if err := db.Where("provider_id = ? AND name = ?", provider.ID, legacy.Name).
		First(&preserved).Error; err != nil {
		t.Fatalf("load legacy model failed: %v", err)
	}
	if preserved.ID != legacy.ID || preserved.DisplayName != legacy.DisplayName ||
		preserved.Status == nil || *preserved.Status {
		t.Fatalf("legacy model was overwritten: %+v", preserved)
	}

	var current model.Model
	if err := db.Where(
		"provider_id = ? AND name = ?",
		provider.ID,
		"doubao-embedding-large-text-250515",
	).First(&current).Error; err != nil {
		t.Fatalf("load current embedding model failed: %v", err)
	}
	if current.Modalities != "text" || current.InputPrice != 0.7 {
		t.Fatalf("unexpected current embedding seed: %+v", current)
	}

	var vision model.Model
	if err := db.Where(
		"provider_id = ? AND name = ?",
		provider.ID,
		"doubao-embedding-vision-251215",
	).First(&vision).Error; err != nil {
		t.Fatalf("load vision embedding model failed: %v", err)
	}
	if vision.Modalities != "text,image" || vision.InputPrice != 0.7 {
		t.Fatalf("unexpected vision embedding seed: %+v", vision)
	}
}

func TestInitSystemProvidersSeedsVikingDBRerank(t *testing.T) {
	db := setupModelManagerDB(t)

	initSystemProviders(context.Background())

	var provider model.ModelProvider
	if err := db.Where("type = ?", external_api.ProviderTypeVolcengineRerank).
		First(&provider).Error; err != nil {
		t.Fatalf("load volcengine rerank provider failed: %v", err)
	}
	if provider.BaseUrl != "https://api-knowledgebase.mlp.cn-beijing.volces.com" {
		t.Fatalf("base URL = %q", provider.BaseUrl)
	}
	if !provider.IsSystem || !service.NeedsApiSecret(provider.Type) {
		t.Fatalf("unexpected provider flags: %+v", provider)
	}

	initSystemModels(context.Background())

	var rerankModel model.Model
	if err := db.Where(
		"provider_id = ? AND name = ?",
		provider.ID,
		"doubao-seed-rerank",
	).First(&rerankModel).Error; err != nil {
		t.Fatalf("load volcengine rerank model failed: %v", err)
	}
	if rerankModel.ModelType != "rerank" {
		t.Fatalf("model type = %q, want rerank", rerankModel.ModelType)
	}
}

func TestBackfillModelPricesMigratesLegacyVolcengineVisionPrice(t *testing.T) {
	db := setupModelManagerDB(t)
	provider := model.ModelProvider{
		Name:     "火山引擎",
		Type:     "volcengine",
		BaseUrl:  "https://ark.cn-beijing.volces.com/api/v3",
		Status:   boolPtr(true),
		IsSystem: true,
	}
	provider.ID = 101
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}
	customProvider := model.ModelProvider{
		Name:     "自定义向量服务",
		Type:     "volcengine",
		BaseUrl:  "https://embedding.example.com/v1",
		Status:   boolPtr(true),
		IsSystem: false,
	}
	customProvider.ID = 102
	if err := db.Create(&customProvider).Error; err != nil {
		t.Fatalf("create custom provider failed: %v", err)
	}
	vision := model.Model{
		ProviderId:  provider.ID,
		Name:        "doubao-embedding-vision-251215",
		DisplayName: "Doubao Vision Embedding",
		ModelType:   "embedding",
		InputPrice:  0.5,
		Status:      boolPtr(true),
	}
	vision.ID = 201
	if err := db.Create(&vision).Error; err != nil {
		t.Fatalf("create legacy vision model failed: %v", err)
	}
	customVision := model.Model{
		ProviderId:  customProvider.ID,
		Name:        vision.Name,
		DisplayName: "Custom Vision Embedding",
		ModelType:   "embedding",
		InputPrice:  0.5,
		Status:      boolPtr(true),
	}
	customVision.ID = 202
	if err := db.Create(&customVision).Error; err != nil {
		t.Fatalf("create custom vision model failed: %v", err)
	}

	backfillModelPrices(context.Background())

	var migrated model.Model
	if err := db.Where(
		"provider_id = ? AND name = ?",
		provider.ID,
		vision.Name,
	).First(&migrated).Error; err != nil {
		t.Fatalf("load migrated vision model failed: %v", err)
	}
	if migrated.InputPrice != 0.7 {
		t.Fatalf("vision input price = %v, want 0.7", migrated.InputPrice)
	}
	var preservedCustom model.Model
	if err := db.Where(
		"provider_id = ? AND name = ?",
		customProvider.ID,
		customVision.Name,
	).First(&preservedCustom).Error; err != nil {
		t.Fatalf("load custom vision model failed: %v", err)
	}
	if preservedCustom.InputPrice != 0.5 {
		t.Fatalf("custom vision input price = %v, want preserved 0.5", preservedCustom.InputPrice)
	}

	if err := db.Model(&model.Model{}).
		Where("provider_id = ? AND name = ?", provider.ID, vision.Name).
		Update("input_price", 0.6).Error; err != nil {
		t.Fatalf("set administrator price failed: %v", err)
	}
	backfillModelPrices(context.Background())
	if err := db.Where(
		"provider_id = ? AND name = ?",
		provider.ID,
		vision.Name,
	).First(&migrated).Error; err != nil {
		t.Fatalf("reload administrator price failed: %v", err)
	}
	if migrated.InputPrice != 0.6 {
		t.Fatalf("administrator input price = %v, want preserved 0.6", migrated.InputPrice)
	}
}
