package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

func TestRerankServiceSkipsWhenDefaultIsNotConfigured(t *testing.T) {
	setupModelManagerTestDB(t)

	scores, applied, err := (RerankService{}).RerankIfConfigured(
		context.Background(),
		"query",
		[]external_api.RerankDocument{{Content: "candidate"}},
	)
	if err != nil {
		t.Fatalf("RerankIfConfigured() error = %v", err)
	}
	if applied {
		t.Fatal("applied = true, want false")
	}
	if scores != nil {
		t.Fatalf("scores = %v, want nil", scores)
	}
}

func TestRerankServicePreservesLegacyUnsupportedDefault(t *testing.T) {
	db := setupModelManagerTestDB(t)
	enabled := true
	provider := mmModel.ModelProvider{
		GVA_MODEL: global.GVA_MODEL{ID: 502},
		Name:      "SiliconFlow",
		Type:      "siliconflow",
		ApiKey:    "test-key",
		BaseUrl:   "https://api.siliconflow.cn/v1",
		Status:    &enabled,
		IsSystem:  true,
	}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}
	rerankModel := mmModel.Model{
		GVA_MODEL:   global.GVA_MODEL{ID: 602},
		ProviderId:  provider.ID,
		Name:        "BAAI/bge-reranker-v2-m3",
		DisplayName: "BGE Reranker v2 M3",
		ModelType:   "rerank",
		Status:      &enabled,
	}
	if err := db.Create(&rerankModel).Error; err != nil {
		t.Fatalf("create model failed: %v", err)
	}
	if err := db.Create(&mmModel.ModelDefault{
		Key:     mmModel.DefaultKeyRerank,
		ModelId: rerankModel.ID,
	}).Error; err != nil {
		t.Fatalf("create default failed: %v", err)
	}

	scores, applied, err := (RerankService{}).RerankIfConfigured(
		context.Background(),
		"query",
		[]external_api.RerankDocument{{Content: "candidate"}},
	)
	if err != nil {
		t.Fatalf("RerankIfConfigured() error = %v", err)
	}
	if applied {
		t.Fatal("applied = true, want false for a legacy unsupported provider")
	}
	if scores != nil {
		t.Fatalf("scores = %v, want nil", scores)
	}
}

func TestRerankServiceUsesDefaultVikingDBModel(t *testing.T) {
	db := setupModelManagerTestDB(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("missing signed Authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"code": 0,
			"message": "success",
			"requestId": "service-test",
			"data": {"scores": [0.8]}
		}`)
	}))
	defer server.Close()

	enabled := true
	provider := mmModel.ModelProvider{
		GVA_MODEL: global.GVA_MODEL{ID: 501},
		Name:      "火山重排",
		Type:      external_api.ProviderTypeVolcengineRerank,
		ApiKey:    "test-ak",
		ApiSecret: "test-sk",
		BaseUrl:   server.URL,
		Status:    &enabled,
		IsSystem:  true,
	}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}
	rerankModel := mmModel.Model{
		GVA_MODEL:   global.GVA_MODEL{ID: 601},
		ProviderId:  provider.ID,
		Name:        "doubao-seed-rerank",
		DisplayName: "Doubao Seed Rerank",
		ModelType:   "rerank",
		Status:      &enabled,
	}
	if err := db.Create(&rerankModel).Error; err != nil {
		t.Fatalf("create model failed: %v", err)
	}
	if err := db.Create(&mmModel.ModelDefault{
		Key:     mmModel.DefaultKeyRerank,
		ModelId: rerankModel.ID,
	}).Error; err != nil {
		t.Fatalf("create default failed: %v", err)
	}
	if global.GVA_DB != db {
		t.Fatal("test database was not installed")
	}

	scores, applied, err := (RerankService{}).RerankIfConfigured(
		context.Background(),
		"query",
		[]external_api.RerankDocument{{Content: "candidate"}},
	)
	if err != nil {
		t.Fatalf("RerankIfConfigured() error = %v", err)
	}
	if !applied {
		t.Fatal("applied = false, want true")
	}
	if len(scores) != 1 || scores[0] != 0.8 {
		t.Fatalf("scores = %v, want [0.8]", scores)
	}
}
