package initialize

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestMetasoH3CatalogSeed(t *testing.T) {
	t.Parallel()

	var providerFound bool
	for _, provider := range systemProviders {
		if provider.Type != "metaso_h3" {
			continue
		}
		providerFound = true
		if provider.Name != "秘塔 MiniMax H3" {
			t.Fatalf("provider name = %q, want %q", provider.Name, "秘塔 MiniMax H3")
		}
		if provider.BaseUrl != "https://metaso.cn/api/minimax" {
			t.Fatalf("provider base url = %q", provider.BaseUrl)
		}
		if provider.ApiKey != "" {
			t.Fatal("API key must not be seeded into source code")
		}
	}
	if !providerFound {
		t.Fatal("metaso_h3 system provider seed not found")
	}

	var modelFound bool
	for _, seeded := range systemModels {
		if seeded.ProviderType == "metaso_h3" && seeded.Name == "MiniMax-H3" {
			modelFound = true
			if seeded.DisplayName != "MiniMax H3" || seeded.ModelType != "video" {
				t.Fatalf("unexpected model seed: %+v", seeded)
			}
			if defaultSystemModelEnabled(seeded.Name) {
				t.Fatal("MiniMax-H3 must seed disabled until credentials are configured")
			}
		}
	}
	if !modelFound {
		t.Fatal("MiniMax-H3 video model seed not found")
	}

	price, ok := modelPrices["MiniMax-H3"]
	if !ok {
		t.Fatal("MiniMax-H3 price seed not found")
	}
	if price.Second != 0.2 {
		t.Fatalf("MiniMax-H3 second price = %v, want 0.2", price.Second)
	}
}

func TestMetasoH3PersistsDisabledWithoutSecret(t *testing.T) {
	db := setupModelManagerDB(t)
	initSystemProviders(context.Background())
	initSystemModels(context.Background())

	var provider model.ModelProvider
	if err := db.Where("type = ?", "metaso_h3").First(&provider).Error; err != nil {
		t.Fatalf("load provider: %v", err)
	}
	if provider.ApiKey != "" || provider.Status == nil || *provider.Status {
		t.Fatalf("provider must persist disabled without secret: %+v", provider)
	}

	var seeded model.Model
	if err := db.Where("provider_id = ? AND name = ?", provider.ID, "MiniMax-H3").First(&seeded).Error; err != nil {
		t.Fatalf("load model: %v", err)
	}
	if seeded.Status == nil || *seeded.Status {
		t.Fatalf("MiniMax-H3 must persist disabled: %+v", seeded)
	}
	if seeded.SecondPrice != 0.2 {
		t.Fatalf("MiniMax-H3 second price = %v, want 0.2", seeded.SecondPrice)
	}
}
