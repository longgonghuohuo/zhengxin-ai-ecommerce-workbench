package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
)

func TestLoadProviderCheckConfigUsesOnlyStoredEndpointAndCredential(t *testing.T) {
	db := setupModelManagerTestDB(t)
	provider := createTestProvider(t, db, 501, true)
	provider.BaseUrl = "https://saved.example.com/v1"
	provider.ApiKey = "stored-test-key"
	if err := db.Save(&provider).Error; err != nil {
		t.Fatalf("save provider failed: %v", err)
	}
	status := true
	model := mmModel.Model{
		GVA_MODEL:  global.GVA_MODEL{ID: 502},
		ProviderId: provider.ID,
		Name:       "stored-model",
		ModelType:  "llm",
		Status:     &status,
	}
	if err := db.Create(&model).Error; err != nil {
		t.Fatalf("create model failed: %v", err)
	}

	baseURL, apiKey, modelName, err := loadProviderCheckConfig(context.Background(), mmRequest.CheckProviderRequest{
		ID:      provider.ID,
		BaseUrl: "https://attacker.example",
		ApiKey:  "request-controlled-key",
		Model:   "request-controlled-model",
	})
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	if baseURL != provider.BaseUrl || apiKey != provider.ApiKey || modelName != model.Name {
		t.Fatalf("request overrides must not replace stored config: base=%q model=%q", baseURL, modelName)
	}
}
