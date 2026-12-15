package service

import (
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestValidateVisionModelRejectsMissingRemoteCredential(t *testing.T) {
	vision := true
	model := mmModel.Model{Name: "vision-model", ModelType: "llm", Vision: &vision, Provider: mmModel.ModelProvider{
		Type: "openai", BaseUrl: "https://example.com/v1",
	}}
	if err := validateVisionModel(model); err == nil {
		t.Fatal("expected remote vision model without API key to be rejected")
	}
}

func TestValidateVisionModelAllowsLocalOllamaWithoutCredential(t *testing.T) {
	vision := true
	model := mmModel.Model{Name: "llava", ModelType: "llm", Vision: &vision, Provider: mmModel.ModelProvider{
		Type: "ollama", BaseUrl: "http://127.0.0.1:11434",
	}}
	if err := validateVisionModel(model); err != nil {
		t.Fatalf("expected local Ollama vision model to be accepted: %v", err)
	}
}
