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
	other := mmModel.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "Other", Type: "volcengine", BaseUrl: "https://ark.example.invalid/v3", Status: boolPtr(true)}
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
	if err := models.CreateModel(ctx, &mmModel.Model{ProviderId: other.ID, Name: "seedance", ModelType: "video", Status: boolPtr(true)}); err != nil {
		t.Fatalf("video model rejected: %v", err)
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
	if names["legacy-chat"] || !names["chat"] || !names["seedance"] {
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
