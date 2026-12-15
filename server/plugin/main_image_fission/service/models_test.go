package service

import (
	"context"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"testing"
)

func TestAnalysisModelRejectsOtherFamiliesAndDisabledCapabilities(t *testing.T) {
	yes, no := true, false
	for _, name := range []string{"claude-opus-4-7", "gpt-5.5"} {
		m := mm.Model{Name: name, ModelType: "llm", Status: &yes, Vision: &yes, Provider: mm.ModelProvider{Status: &yes, Type: "muskloveai", BaseUrl: "https://example.com/v1", ApiKey: "test-only"}}
		if err := validateAnalysisModel(m); err != nil {
			t.Fatal(err)
		}
		m.Vision = &no
		if err := validateAnalysisModel(m); err == nil {
			t.Fatal("accepted model without vision")
		}
		m.Vision = &yes
		m.Provider.Status = &no
		if err := validateAnalysisModel(m); err == nil {
			t.Fatal("accepted disabled provider")
		}
	}
	for _, name := range []string{"gemini-3.5-flash", "deepseek-v4-pro", "gpt-image-2", "not-gpt-5.5"} {
		if isAnalysisModelName(name) {
			t.Fatalf("accepted %s", name)
		}
	}
}

func TestExplicitAnalysisModelNeverFallsBack(t *testing.T) {
	db := setupTaskTestDB(t)
	if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}, &mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	yes, no := true, false
	p := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "Test", Type: "muskloveai", Status: &yes, BaseUrl: "https://example.com/v1", ApiKey: "test-only"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	models := []mm.Model{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "gemini-3.5-flash", ModelType: "llm", ProviderId: 1, Status: &yes, Vision: &yes},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "claude-opus-4-7", ModelType: "llm", ProviderId: 1, Status: &yes, Vision: &yes},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "gpt-5.5", ModelType: "llm", ProviderId: 1, Status: &no, Vision: &yes},
	}
	if err := db.Create(&models).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&mm.ModelDefault{Key: "vision", ModelId: 1}).Error; err != nil {
		t.Fatal(err)
	}
	candidates, err := listAnalysisModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].ID != 2 {
		t.Fatalf("wrong candidates: %#v", candidates)
	}
	got, err := resolveAnalysisModel(context.Background(), 0)
	if err != nil || got.ID != 2 {
		t.Fatalf("default=%d err=%v", got.ID, err)
	}
	for _, id := range []uint{1, 3, 999} {
		if _, err := resolveAnalysisModel(context.Background(), id); err == nil {
			t.Fatalf("silently accepted/fell back from %d", id)
		}
	}
}

func TestFissionAnalysisDefaultIsScoped(t *testing.T) {
	db := setupTaskTestDB(t)
	if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}, &mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	yes := true
	provider := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "Test", Type: "muskloveai", Status: &yes, BaseUrl: "https://example.com/v1", ApiKey: "test-only"}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	for id, name := range map[uint]string{1: "gpt-5.6-sol", 2: "gpt-6-astra"} {
		m := mm.Model{GVA_MODEL: global.GVA_MODEL{ID: id}, Name: name, ModelType: "llm", ProviderId: 1, Status: &yes, Vision: &yes}
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}
	for key, id := range map[string]uint{"vision": 1, "main_image_fission_analysis": 2} {
		if err := db.Create(&mm.ModelDefault{Key: key, ModelId: id}).Error; err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	if got, err := resolveAnalysisModel(ctx, 0); err != nil || got.ID != 2 {
		t.Fatalf("module default=%d err=%v", got.ID, err)
	}
	if got, err := resolveAnalysisModel(ctx, 1); err != nil || got.ID != 1 {
		t.Fatalf("explicit choice changed: %d %v", got.ID, err)
	}
	var globalDefault mm.ModelDefault
	if err := db.Where("key = ?", "vision").First(&globalDefault).Error; err != nil || globalDefault.ModelId != 1 {
		t.Fatalf("global default changed: %+v %v", globalDefault, err)
	}
	cfg := (&TaskService{}).GetConfig(ctx)
	if cfg.AnalysisModelID != 2 {
		t.Fatalf("frontend default=%d", cfg.AnalysisModelID)
	}
	if err := db.Model(&mm.Model{}).Where("id = ?", 2).Update("status", false).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := resolveAnalysisModel(ctx, 0); err == nil {
		t.Fatal("silently fell back from disabled module default")
	}
	if err := db.Model(&mm.ModelDefault{}).Where("key = ?", "main_image_fission_analysis").Update("model_id", 999).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := resolveAnalysisModel(ctx, 0); err == nil {
		t.Fatal("silently fell back from missing module default")
	}
	if err := db.Migrator().DropTable(&mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveAnalysisModel(ctx, 0); err == nil {
		t.Fatal("database failure treated as absent default")
	}
}
