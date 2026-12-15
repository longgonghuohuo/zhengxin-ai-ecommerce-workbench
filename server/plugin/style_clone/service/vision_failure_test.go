package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
	"gorm.io/gorm"
)

func TestVisionAnalysisFailsWithoutIssuingProofAndReleasesSlots(t *testing.T) {
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var input struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if input.Model != "configured-vision" {
			t.Errorf("unexpected model %q", input.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"Gemini 3.5 Flash is no longer available. Please switch to Gemini 3.7 Flash."}}]}`); err != nil {
			t.Error(err)
		}
	}))
	defer upstream.Close()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "vision.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	oldDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = oldDB
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&mm.ModelProvider{}, &mm.Model{}, &mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	enabled := true
	provider := mm.ModelProvider{Name: "test", Type: mm.ProviderTypeMuskLoveAI.String(), BaseUrl: upstream.URL, ApiKey: "test-only", Status: &enabled}
	if err := db.Create(&provider).Error; err != nil {
		t.Fatal(err)
	}
	model := mm.Model{Name: "configured-vision", ProviderId: provider.ID, Status: &enabled, Vision: &enabled}
	if err := db.Create(&model).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&mm.ModelDefault{Key: mm.DefaultKeyVision, ModelId: model.ID}).Error; err != nil {
		t.Fatal(err)
	}
	// Public IP literals pass URL validation without external DNS/network access.
	urls := []string{"https://8.8.8.8/1.png", "https://8.8.8.8/2.png", "https://8.8.8.8/3.png"}
	for i := 0; i < 4; i++ {
		style, err := Service.Analyze.AnalyzeReference(context.Background(), &request.AnalyzeReferenceRequest{ImageURLs: urls}, 1, 1)
		if style != nil || err == nil || !strings.Contains(err.Error(), "默认视觉模型") {
			t.Fatalf("style failure %d: %v %v", i, style, err)
		}
		product, err := Service.Product.AnalyzeProduct(context.Background(), &request.AnalyzeProductRequest{ImageURLs: urls[:1]}, 1, 1)
		if product != nil || err == nil || !strings.Contains(err.Error(), "默认视觉模型") {
			t.Fatalf("product failure %d: %v %v", i, product, err)
		}
	}
	if calls != 16 {
		t.Fatalf("requests=%d, want 16 (one retry each); slots may not have been released", calls)
	}
}
