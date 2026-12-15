package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestEnforceRelayPolicyDisablesNonCompliantRows(t *testing.T) {
	db := setupModelManagerDB(t)
	on := true
	providers := []model.ModelProvider{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "relay", Type: "muskloveai", BaseUrl: "https://api.openai.com/v1", ApiKey: "k", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "openai", Type: "openai", BaseUrl: "https://api.openai.com/v1", ApiKey: "k", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "kie", Type: "kie", BaseUrl: "https://kie.example.invalid", ApiKey: "k", Status: &on},
	}
	if err := db.Create(&providers).Error; err != nil {
		t.Fatal(err)
	}
	models := []model.Model{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, ProviderId: 1, Name: "chat", ModelType: "llm", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, ProviderId: 2, Name: "gpt", ModelType: "llm", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, ProviderId: 3, Name: "veo3", ModelType: "video", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 4}, ProviderId: 3, Name: "song", ModelType: "music", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 5}, ProviderId: 3, Name: "disguised-chat", ModelType: "tts", Status: &on},
		{GVA_MODEL: global.GVA_MODEL{ID: 6}, ProviderId: 3, Name: "wrong-kind", ModelType: "asr", Status: &on},
	}
	if err := db.Create(&models).Error; err != nil {
		t.Fatal(err)
	}

	defaults := []model.ModelDefault{{Key: model.DefaultKeyLLM, ModelId: 2}, {Key: model.DefaultKeyFast, ModelId: 1}}
	if err := db.Create(&defaults).Error; err != nil {
		t.Fatal(err)
	}

	EnforceRelayPolicy(context.Background())
	EnforceRelayPolicy(context.Background())

	var keys []string
	db.Model(&model.ModelDefault{}).Order("key").Pluck("key", &keys)
	if len(keys) != 1 || keys[0] != model.DefaultKeyFast {
		t.Fatalf("defaults after enforcement: %v", keys)
	}

	var relay model.ModelProvider
	if err := db.First(&relay, 1).Error; err != nil || relay.BaseUrl != model.RelayDefaultBaseURL || relay.ApiKey != "k" {
		t.Fatalf("relay address not restored: %q %v", relay.BaseUrl, err)
	}
	wantProvider := map[uint]bool{1: true, 2: false, 3: true}
	var loadedProviders []model.ModelProvider
	db.Find(&loadedProviders)
	for _, provider := range loadedProviders {
		if got := provider.Status != nil && *provider.Status; got != wantProvider[provider.ID] {
			t.Fatalf("provider %s enabled=%v, want %v", provider.Name, got, wantProvider[provider.ID])
		}
	}
	wantModel := map[uint]bool{1: true, 2: false, 3: false, 4: true, 5: false, 6: false}
	var loadedModels []model.Model
	db.Find(&loadedModels)
	if len(loadedModels) != len(models) {
		t.Fatalf("rows were removed: %d", len(loadedModels))
	}
	for _, item := range loadedModels {
		if got := item.Status != nil && *item.Status; got != wantModel[item.ID] {
			t.Fatalf("model %s enabled=%v, want %v", item.Name, got, wantModel[item.ID])
		}
	}
}
