package service

import (
	"bytes"
	"context"
	"mime"
	"mime/multipart"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

func TestFissionImageOverrideIsScopedAndNeverSilentlyFallsBack(t *testing.T) {
	db := setupTaskTestDB(t)
	if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}, &mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	yes := true
	p := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "OpenLux", Type: "muskloveai", Status: &yes, BaseUrl: "https://example.com/v1", ApiKey: "test-only"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	models := []mm.Model{
		{GVA_MODEL: global.GVA_MODEL{ID: 25}, Name: "gpt-image-2", ModelType: "image", ProviderId: 3, Status: &yes},
		{GVA_MODEL: global.GVA_MODEL{ID: 83}, Name: "gpt-image-2.5-sunburst", DisplayName: "GPT Image 2.5 Sunburst (OpenLux)", ModelType: "image", ProviderId: 3, Status: &yes},
		{GVA_MODEL: global.GVA_MODEL{ID: 84}, Name: "gpt-image-2.5-flare", DisplayName: "GPT Image 2.5 Flare (OpenLux)", ModelType: "image", ProviderId: 3, Status: &yes},
	}
	if err := db.Create(&models).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&mm.ModelDefault{Key: "image", ModelId: 83}).Error; err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if got, err := resolveImageModel(ctx); err != nil || got.ID != 83 {
		t.Fatalf("default=%d err=%v", got.ID, err)
	}
	override := mm.ModelDefault{Key: "main_image_fission_image", ModelId: 84}
	if err := db.Create(&override).Error; err != nil {
		t.Fatal(err)
	}
	if got, err := resolveImageModel(ctx); err != nil || got.ID != 84 {
		t.Fatalf("override=%d err=%v", got.ID, err)
	}
	if got, err := mmService.Service.DefaultService.GetDefault(ctx, "image"); err != nil || got.ID != 83 {
		t.Fatalf("global=%d err=%v", got.ID, err)
	}
	config := (&TaskService{}).GetConfig(ctx)
	if !config.GenerationAvailable || config.GenerationModel != models[2].DisplayName {
		t.Fatalf("wrong generation config: %+v", config)
	}
	if err := db.Model(&mm.Model{}).Where("id = ?", 84).Update("status", false).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := resolveImageModel(ctx); err == nil {
		t.Fatal("disabled selection silently fell back")
	}
	if err := db.Model(&mm.ModelDefault{}).Where("id = ?", override.ID).Update("model_id", 999).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := resolveImageModel(ctx); err == nil {
		t.Fatal("missing selection silently fell back")
	}
	if err := db.Migrator().DropTable(&mm.ModelDefault{}); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveImageModel(ctx); err == nil {
		t.Fatal("database error treated as absent override")
	}
}

func TestSunburstOnGoogleLabelledGatewayKeepsImageEditModel(t *testing.T) {
	value := mm.Model{Name: "gpt-image-2.5-sunburst", ModelType: "image", Provider: mm.ModelProvider{Type: "muskloveai", BaseUrl: "https://example.com/v1", ApiKey: "test-only"}}
	if err := validateImageEditModel(value); err != nil {
		t.Fatal(err)
	}
	body, contentType, err := buildImageEditMultipart(value.Name, []imageInput{
		{Content: tinyPNG(), MIMEType: "image/png", Filename: "product.png", Role: "product"},
		{Content: tinyPNG(), MIMEType: "image/png", Filename: "reference.png", Role: "reference"},
	}, "test", "1024x1024")
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := form.RemoveAll(); err != nil {
			t.Error(err)
		}
	}()
	if got := form.Value["model"]; len(got) != 1 || got[0] != value.Name {
		t.Fatalf("model=%v", got)
	}
	value.Name = "gemini-3-pro-image-preview"
	if err := validateImageEditModel(value); err == nil {
		t.Fatal("accepted native Gemini as GPT Images")
	}
	value.Name, value.Provider.BaseUrl = "gpt-image-2.5-sunburst", "http://127.0.0.1/v1"
	if err := validateImageEditModel(value); err == nil {
		t.Fatal("accepted private gateway")
	}
}
