package service

import (
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestVisualAssetDetailProviderAcceptsOpenLuxGPTImage25(t *testing.T) {
	imageModel := mmModel.Model{Name: "gpt-image-2.5-sunburst", ModelType: mmModel.DefaultKeyImage,
		Provider: mmModel.ModelProvider{Type: "google", BaseUrl: "https://api.openlux.ai/v1", ApiKey: "test-key"}}
	if err := validateDetailImageModel(imageModel); err != nil {
		t.Fatalf("OpenLux GPT Image 2.5 should be accepted: %v", err)
	}
	imageModel.Name = "gemini-3-pro-image-preview"
	if err := validateDetailImageModel(imageModel); err == nil {
		t.Fatal("native Google image model should not be accepted as GPT Image 2.5")
	}
}
