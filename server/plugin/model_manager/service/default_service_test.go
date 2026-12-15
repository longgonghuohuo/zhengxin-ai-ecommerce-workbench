package service

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmModelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	"gorm.io/gorm"
)

func TestDefaultServiceGetDefaultRespectsStatus(t *testing.T) {
	service := DefaultService{}
	ctx := context.Background()

	t.Run("returns default model when model and provider are enabled", func(t *testing.T) {
		db := setupModelManagerTestDB(t)
		provider := createTestProvider(t, db, 101, true)
		model := createTestModel(t, db, 201, provider.ID, true)
		createTestDefault(t, db, mmModel.DefaultKeyLLM, model.ID)

		result, err := service.GetDefault(ctx, mmModel.DefaultKeyLLM)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.ID != model.ID {
			t.Fatalf("expected model ID %d, got %d", model.ID, result.ID)
		}
		if result.Provider.ID != provider.ID {
			t.Fatalf("expected provider ID %d, got %d", provider.ID, result.Provider.ID)
		}
	})

	t.Run("returns error when default model is disabled", func(t *testing.T) {
		db := setupModelManagerTestDB(t)
		provider := createTestProvider(t, db, 102, true)
		model := createTestModel(t, db, 202, provider.ID, false)
		createTestDefault(t, db, mmModel.DefaultKeyLLM, model.ID)

		_, err := service.GetDefault(ctx, mmModel.DefaultKeyLLM)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "默认模型不存在或未启用") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("returns error when default provider is disabled", func(t *testing.T) {
		db := setupModelManagerTestDB(t)
		provider := createTestProvider(t, db, 103, false)
		model := createTestModel(t, db, 203, provider.ID, true)
		createTestDefault(t, db, mmModel.DefaultKeyLLM, model.ID)

		_, err := service.GetDefault(ctx, mmModel.DefaultKeyLLM)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "默认模型服务商不存在或未启用") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestDefaultServiceGetDefaultsIncludesEverySupportedKey(t *testing.T) {
	db := setupModelManagerTestDB(t)
	provider := createTestProvider(t, db, 104, true)
	status := true
	models := []mmModel.Model{
		{
			GVA_MODEL:  global.GVA_MODEL{ID: 204},
			ProviderId: provider.ID,
			Name:       "digital-human-model",
			ModelType:  "digital_human",
			Status:     &status,
		},
		{
			GVA_MODEL:  global.GVA_MODEL{ID: 205},
			ProviderId: provider.ID,
			Name:       "ocr-model",
			ModelType:  "ocr",
			Status:     &status,
		},
	}
	if err := db.Create(&models).Error; err != nil {
		t.Fatalf("create models failed: %v", err)
	}
	createTestDefault(t, db, mmModel.DefaultKeyDigitalHuman, models[0].ID)
	createTestDefault(t, db, mmModel.DefaultKeyOCR, models[1].ID)

	defaults, err := (&DefaultService{}).GetDefaults(context.Background())
	if err != nil {
		t.Fatalf("get defaults failed: %v", err)
	}
	if defaults.DigitalHuman == nil || defaults.DigitalHuman.ModelId != models[0].ID {
		t.Fatalf("digital human default missing: %+v", defaults.DigitalHuman)
	}
	if defaults.OCR == nil || defaults.OCR.ModelId != models[1].ID {
		t.Fatalf("OCR default missing: %+v", defaults.OCR)
	}
}

func TestDefaultServiceSetDefaultRestoresSoftDeletedKey(t *testing.T) {
	db := setupModelManagerTestDB(t)
	provider := createTestProvider(t, db, 105, true)
	oldModel := createTestModel(t, db, 206, provider.ID, true)
	replacement := createTestModel(t, db, 207, provider.ID, true)
	if err := db.Model(&mmModel.Model{}).
		Where("id IN ?", []uint{oldModel.ID, replacement.ID}).
		Update("vision", true).Error; err != nil {
		t.Fatalf("enable vision capability failed: %v", err)
	}

	createTestDefault(t, db, mmModel.DefaultKeyVision, oldModel.ID)
	if err := db.Where("\"key\" = ?", mmModel.DefaultKeyVision).
		Delete(&mmModel.ModelDefault{}).Error; err != nil {
		t.Fatalf("soft delete default config failed: %v", err)
	}

	err := (&DefaultService{}).SetDefault(
		context.Background(),
		mmModelRequest.SetDefaultRequest{Key: mmModel.DefaultKeyVision, ModelId: replacement.ID},
	)
	if err != nil {
		t.Fatalf("set default after soft delete failed: %v", err)
	}

	var restored mmModel.ModelDefault
	if err := db.Where("\"key\" = ?", mmModel.DefaultKeyVision).First(&restored).Error; err != nil {
		t.Fatalf("restored default config not found: %v", err)
	}
	if restored.ModelId != replacement.ID {
		t.Fatalf("restored model ID = %d, want %d", restored.ModelId, replacement.ID)
	}

	var count int64
	if err := db.Unscoped().Model(&mmModel.ModelDefault{}).
		Where("\"key\" = ?", mmModel.DefaultKeyVision).Count(&count).Error; err != nil {
		t.Fatalf("count default configs failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("default config count = %d, want 1", count)
	}
}

func TestDefaultServiceRejectsModelsWithoutRequiredCapabilities(t *testing.T) {
	tests := []struct {
		name       string
		key        string
		model      mmModel.Model
		wantErrMsg string
	}{
		{
			name: "vision default requires vision capability",
			key:  mmModel.DefaultKeyVision,
			model: mmModel.Model{
				Name:      "text-only-llm",
				ModelType: "llm",
				Vision:    boolPtr(false),
			},
			wantErrMsg: "视觉能力",
		},
		{
			name: "image embedding requires image modality",
			key:  mmModel.DefaultKeyImageEmbedding,
			model: mmModel.Model{
				Name:       "text-embedding-3-small",
				ModelType:  "embedding",
				Modalities: "text",
			},
			wantErrMsg: "image 模态",
		},
		{
			name: "knowledge embedding requires compatible dimensions",
			key:  mmModel.DefaultKeyEmbedding,
			model: mmModel.Model{
				Name:      "fixed-1536-embedding",
				ModelType: "embedding",
			},
			wantErrMsg: "1024",
		},
	}

	for index, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupModelManagerTestDB(t)
			provider := createTestProvider(t, db, uint(300+index), true)
			status := true
			tt.model.GVA_MODEL = global.GVA_MODEL{ID: uint(400 + index)}
			tt.model.ProviderId = provider.ID
			tt.model.Status = &status
			if err := db.Create(&tt.model).Error; err != nil {
				t.Fatalf("create model failed: %v", err)
			}

			err := (&DefaultService{}).SetDefault(
				context.Background(),
				mmModelRequest.SetDefaultRequest{Key: tt.key, ModelId: tt.model.ID},
			)
			if err == nil || !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErrMsg, err)
			}
		})
	}
}

func TestSupportsKnowledgeVectorDimensions(t *testing.T) {
	tests := []struct {
		name      string
		modelName string
		want      bool
	}{
		{name: "OpenAI variable dimensions", modelName: "text-embedding-3-small", want: true},
		{name: "BGE fixed 1024 dimensions", modelName: "BAAI/bge-m3", want: true},
		{name: "Volcengine variable dimensions", modelName: "doubao-embedding-large-text-250515", want: true},
		{name: "Volcengine vision variable dimensions", modelName: "doubao-embedding-vision-251215", want: true},
		{name: "unknown fixed dimensions", modelName: "fixed-1536-embedding", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := supportsKnowledgeVectorDimensions(tt.modelName); got != tt.want {
				t.Fatalf("supportsKnowledgeVectorDimensions(%q) = %v, want %v", tt.modelName, got, tt.want)
			}
		})
	}
}

func setupModelManagerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := filepath.Join(t.TempDir(), "model-manager-test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db failed: %v", err)
	}

	if err := db.AutoMigrate(&mmModel.ModelProvider{}, &mmModel.Model{}, &mmModel.ModelDefault{}); err != nil {
		t.Fatalf("migrate test db failed: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = previousDB
	})

	return db
}

func createTestProvider(t *testing.T, db *gorm.DB, id uint, status bool) mmModel.ModelProvider {
	t.Helper()

	provider := mmModel.ModelProvider{
		GVA_MODEL: global.GVA_MODEL{
			ID: id,
		},
		Name:     "Test Provider",
		Type:     mmModel.ProviderTypeMuskLoveAI.String(),
		BaseUrl:  "https://api.muskloveai.com/v1",
		Status:   boolPtr(status),
		IsSystem: false,
	}

	if err := db.Create(&provider).Error; err != nil {
		t.Fatalf("create provider failed: %v", err)
	}

	return provider
}

func createTestModel(t *testing.T, db *gorm.DB, id uint, providerID uint, status bool) mmModel.Model {
	t.Helper()

	model := mmModel.Model{
		GVA_MODEL: global.GVA_MODEL{
			ID: id,
		},
		ProviderId:  providerID,
		Name:        "test-model",
		DisplayName: "Test Model",
		ModelType:   "llm",
		Status:      boolPtr(status),
	}

	if err := db.Create(&model).Error; err != nil {
		t.Fatalf("create model failed: %v", err)
	}

	return model
}

func createTestDefault(t *testing.T, db *gorm.DB, key string, modelID uint) {
	t.Helper()

	defaultConfig := mmModel.ModelDefault{
		Key:     key,
		ModelId: modelID,
	}

	if err := db.Create(&defaultConfig).Error; err != nil {
		t.Fatalf("create default config failed: %v", err)
	}
}

func boolPtr(v bool) *bool {
	return &v
}
