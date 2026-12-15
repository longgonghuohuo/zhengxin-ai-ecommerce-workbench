package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
)

func TestValidateRelayBaseURL(t *testing.T) {
	for _, ok := range []string{"https://api.muskloveai.com/v1", "https://muskloveai.com/v1", "https://CN.MuskLoveAI.com"} {
		if err := mmModel.ValidateRelayBaseURL(ok); err != nil {
			t.Fatalf("%s rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{
		"", "http://api.muskloveai.com/v1", "https://api.openai.com/v1", "https://muskloveai.com.example.com/v1",
		"https://evilmuskloveai.com/v1", "https://user@api.muskloveai.com/v1", "https://api.muskloveai.com/v1?x=1",
	} {
		if err := mmModel.ValidateRelayBaseURL(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestRelayOnlyModelsRequireRelayProvider(t *testing.T) {
	db := setupModelManagerTestDB(t)
	ctx := context.Background()
	relay := createTestProvider(t, db, 1, true)
	other := mmModel.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "Other", Type: "kie", BaseUrl: "https://kie.example.invalid", Status: boolPtr(true)}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	models := &ModelService{}

	for _, modelType := range mmModel.RelayOnlyModelTypes() {
		if err := models.CreateModel(ctx, &mmModel.Model{ProviderId: other.ID, Name: "m-" + modelType, ModelType: modelType, Status: boolPtr(true)}); err == nil {
			t.Fatalf("%s model accepted on a non-relay provider", modelType)
		}
		if err := models.SetTypeStatus(ctx, other.ID, modelType, true); err == nil {
			t.Fatalf("%s enabled on a non-relay provider", modelType)
		}
	}
	if err := models.CreateModel(ctx, &mmModel.Model{ProviderId: other.ID, Name: "song", ModelType: "music", Status: boolPtr(true)}); err != nil {
		t.Fatalf("music model rejected: %v", err)
	}
	if err := models.CreateModel(ctx, &mmModel.Model{ProviderId: relay.ID, Name: "chat", ModelType: "llm", Status: boolPtr(true)}); err != nil {
		t.Fatalf("relay chat model rejected: %v", err)
	}

	// 旧库里已有的其他服务商对话模型：不出现在可选列表，可以停用，不能再保存为启用。
	legacy := mmModel.Model{ProviderId: other.ID, Name: "legacy-chat", ModelType: "llm", Status: boolPtr(true)}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	list, err := models.GetAllModels(ctx, request.AllModelSearch{})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, item := range list {
		names[item.Name] = true
	}
	if names["legacy-chat"] || !names["chat"] || !names["song"] {
		t.Fatalf("unexpected selectable models: %v", names)
	}
	if err := models.UpdateModel(ctx, &legacy); err == nil {
		t.Fatal("legacy chat model saved as enabled")
	}
	legacy.Status = boolPtr(false)
	if err := models.UpdateModel(ctx, &legacy); err != nil {
		t.Fatalf("disabling legacy chat model failed: %v", err)
	}
}

func TestRelayProviderTypeAndAddressAreFixed(t *testing.T) {
	db := setupModelManagerTestDB(t)
	ctx := context.Background()
	relay := createTestProvider(t, db, 1, true)
	other := mmModel.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "Other", Type: "custom", BaseUrl: "https://example.invalid/v1", Status: boolPtr(true)}
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	providers := &ProviderService{}
	update := func(p mmModel.ModelProvider) error { return providers.UpdateProvider(ctx, &p, nil, nil, nil, nil, nil) }

	moved := relay
	moved.BaseUrl = "https://api.openai.com/v1"
	if err := update(moved); err == nil {
		t.Fatal("relay provider pointed at another host")
	}
	retyped := relay
	retyped.Type = "custom"
	if err := update(retyped); err == nil {
		t.Fatal("relay provider type changed")
	}
	disguised := other
	disguised.Type = mmModel.ProviderTypeMuskLoveAI.String()
	disguised.BaseUrl = "https://api.muskloveai.com/v1"
	if err := update(disguised); err == nil {
		t.Fatal("another provider became a relay provider")
	}
	if err := update(relay); err != nil {
		t.Fatalf("unchanged relay provider rejected: %v", err)
	}
	if err := update(other); err != nil {
		t.Fatalf("unchanged custom provider rejected: %v", err)
	}
}

func TestRelayReadGuardBlanksNonCompliantProviders(t *testing.T) {
	db := setupModelManagerTestDB(t)
	mmModel.EnforceRelayReadsForTest(true)
	t.Cleanup(func() { mmModel.EnforceRelayReadsForTest(false) })

	rows := []mmModel.ModelProvider{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "relay", Type: "muskloveai", BaseUrl: "https://api.muskloveai.com/v1", ApiKey: "k1", Status: boolPtr(true)},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "moved relay", Type: "muskloveai", BaseUrl: "https://api.openai.com/v1", ApiKey: "k2", Status: boolPtr(true)},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "openai", Type: "openai", BaseUrl: "https://api.openai.com/v1", ApiKey: "k3", Status: boolPtr(true)},
		{GVA_MODEL: global.GVA_MODEL{ID: 4}, Name: "custom", Type: "custom", BaseUrl: "https://example.invalid/v1", ApiKey: "k4", Status: boolPtr(true)},
		{GVA_MODEL: global.GVA_MODEL{ID: 5}, Name: "kie", Type: "kie", BaseUrl: "https://kie.example.invalid", ApiKey: "k5", Status: boolPtr(true)},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	usable := map[uint]bool{1: true, 5: true}
	var loaded []mmModel.ModelProvider
	if err := db.Order("id").Find(&loaded).Error; err != nil {
		t.Fatal(err)
	}
	for _, provider := range loaded {
		ok := provider.ApiKey != "" && provider.BaseUrl != "" && provider.Status != nil && *provider.Status
		if ok != usable[provider.ID] {
			t.Fatalf("provider %d (%s) usable=%v, want %v", provider.ID, provider.Type, ok, usable[provider.ID])
		}
	}

	// 随模型一起读出的服务商同样被拦截；专用服务商名下的视频模型拿不到凭证。
	video := mmModel.Model{GVA_MODEL: global.GVA_MODEL{ID: 10}, ProviderId: 5, Name: "veo3", ModelType: "video", Status: boolPtr(true)}
	music := mmModel.Model{GVA_MODEL: global.GVA_MODEL{ID: 11}, ProviderId: 5, Name: "song", ModelType: "music", Status: boolPtr(true)}
	chat := mmModel.Model{GVA_MODEL: global.GVA_MODEL{ID: 12}, ProviderId: 1, Name: "chat", ModelType: "llm", Status: boolPtr(true)}
	if err := db.Create(&[]mmModel.Model{video, music, chat}).Error; err != nil {
		t.Fatal(err)
	}
	want := map[uint]bool{10: false, 11: true, 12: true}
	var models []mmModel.Model
	if err := db.Preload("Provider").Order("id").Find(&models).Error; err != nil {
		t.Fatal(err)
	}
	for _, item := range models {
		if got := item.Provider.ApiKey != ""; got != want[item.ID] {
			t.Fatalf("model %s credentials present=%v, want %v", item.Name, got, want[item.ID])
		}
		if err := mmModel.CheckRelayUse(&item.Provider, item.ModelType); (err == nil) != want[item.ID] {
			t.Fatalf("model %s CheckRelayUse=%v, want allowed=%v", item.Name, err, want[item.ID])
		}
	}

	// 把对话模型登记成别的类型挂到专用服务商名下：保存被拒，直接写库后读出来也没有凭证，调用点按类型拒绝。
	models2 := &ModelService{}
	for _, modelType := range []string{"tts", "LLM", "chat", "asr", ""} {
		if err := models2.CreateModel(context.Background(), &mmModel.Model{ProviderId: 5, Name: "x-" + modelType, ModelType: modelType, Status: boolPtr(true)}); err == nil {
			t.Fatalf("model type %q accepted under kie", modelType)
		}
	}
	disguised := mmModel.Model{GVA_MODEL: global.GVA_MODEL{ID: 20}, ProviderId: 5, Name: "deepseek-chat", ModelType: "tts", Status: boolPtr(true)}
	if err := db.Create(&disguised).Error; err != nil {
		t.Fatal(err)
	}
	var reloaded mmModel.Model
	if err := db.Preload("Provider").First(&reloaded, 20).Error; err != nil || reloaded.Provider.ApiKey != "" {
		t.Fatalf("disguised model kept credentials: %v", err)
	}
	if mmModel.RequireModel(&reloaded, mmModel.DefaultKeyLLM) == nil {
		t.Fatal("disguised model accepted as chat")
	}
	var song mmModel.Model
	if err := db.Preload("Provider").First(&song, 11).Error; err != nil || mmModel.RequireModel(&song, mmModel.DefaultKeyLLM) == nil {
		t.Fatal("music model accepted as chat")
	}

	// 默认项被直接改成指向别的类型的模型时不可用。
	if err := db.Create(&mmModel.ModelDefault{Key: mmModel.DefaultKeyLLM, ModelId: 11}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := (&DefaultService{}).GetDefault(context.Background(), mmModel.DefaultKeyLLM); err == nil {
		t.Fatal("llm default resolved to a music model")
	}

	providers := &ProviderService{}
	retyped := rows[4]
	retyped.Type = "volcengine_asr"
	if err := providers.UpdateProvider(context.Background(), &retyped, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("provider type changed")
	}
	if err := providers.CreateProvider(context.Background(), &mmModel.ModelProvider{Name: "new", Type: "custom", BaseUrl: "https://example.invalid/v1"}); err == nil {
		t.Fatal("custom provider created")
	}
	blocked := rows[3]
	blocked.ApiKey = ""
	if err := providers.UpdateProvider(context.Background(), &blocked, nil, nil, nil, nil, nil); err == nil {
		t.Fatal("disallowed provider updated")
	}
}
