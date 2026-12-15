package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestAmazonListingDefaults(t *testing.T) {
	if model.OutputCount != 7 {
		t.Fatalf("OutputCount = %d, want 7", model.OutputCount)
	}
	if model.OutputWidth != 1024 || model.OutputHeight != 1024 {
		t.Fatalf("output size = %dx%d, want 1024x1024", model.OutputWidth, model.OutputHeight)
	}
	want := []string{
		"Amazon 白底主图",
		"核心利益点",
		"材质与细节",
		"结构与尺度",
		"使用场景",
		"使用方式",
		"包装与多角度",
	}
	for slot, label := range want {
		if got := defaultVisualRole(slot + 1); got != label {
			t.Errorf("defaultVisualRole(%d) = %q, want %q", slot+1, got, label)
		}
	}
}

func TestValidateTaskInputAllowsOptionalReferences(t *testing.T) {
	if err := validateTaskInput([]uint{11}, nil); err != nil {
		t.Fatalf("validateTaskInput(product only) error = %v, want nil", err)
	}
	if err := validateTaskInput(nil, nil); err == nil {
		t.Fatal("validateTaskInput(no product) error = nil, want validation error")
	}
	if err := validateTaskInput([]uint{11}, []uint{11}); err == nil {
		t.Fatal("validateTaskInput(duplicate across roles) error = nil, want validation error")
	}
}

func TestValidateProductMetadataRejectsBlankRequiredFields(t *testing.T) {
	if err := validateProductMetadata("Product name", "Patio Chairs"); err != nil {
		t.Fatalf("validateProductMetadata(valid) error = %v, want nil", err)
	}
	if err := validateProductMetadata("   ", "Patio Chairs"); err == nil {
		t.Fatal("validateProductMetadata(blank product name) error = nil, want validation error")
	}
	if err := validateProductMetadata("Product name", "\n\t"); err == nil {
		t.Fatal("validateProductMetadata(blank category) error = nil, want validation error")
	}
}

func TestParseVisualPlanAcceptsSevenAmazonSlotsWithoutReferences(t *testing.T) {
	slots := make([]map[string]any, 0, 7)
	for slot := 1; slot <= 7; slot++ {
		headline := fmt.Sprintf("BENEFIT %d", slot)
		supporting := "Short supporting copy"
		if slot == 1 {
			headline = ""
			supporting = ""
		}
		slots = append(slots, map[string]any{
			"slot": slot, "referencePosition": 0, "imageType": map[bool]string{true: "main", false: "secondary"}[slot == 1],
			"visualRole":  defaultVisualRole(slot),
			"composition": "Clear product-first composition", "scene": "Amazon compliant scene",
			"lighting": "Clean studio light", "sellingPoint": "Verified product benefit",
			"textLayout": "Safe text area", "generationPrompt": "Preserve the real product",
			"headline": headline, "supportingCopy": supporting,
		})
	}
	raw, err := json.Marshal(map[string]any{"summary": "Amazon US seven-image strategy", "slots": slots})
	if err != nil {
		t.Fatalf("marshal test plan: %v", err)
	}
	plan, err := parseVisualPlan(string(raw), 0)
	if err != nil {
		t.Fatalf("parseVisualPlan() error = %v, want nil", err)
	}
	if len(plan.Slots) != 7 {
		t.Fatalf("len(plan.Slots) = %d, want 7", len(plan.Slots))
	}
}

func TestAmazonPromptsContainComplianceAndImage2Fields(t *testing.T) {
	task := &model.Task{
		ProductCount:     1,
		ReferenceCount:   0,
		ProductName:      "Test product",
		AmazonCategory:   "Patio Chairs",
		ProductFacts:     "Verified product facts only",
		StyleInstruction: "Neutral catalog style",
	}
	planning := buildPlanningPrompt(task)
	for _, required := range []string{"Amazon US", "7", "pure white", "English", "85%"} {
		if !strings.Contains(planning, required) {
			t.Errorf("planning prompt missing %q", required)
		}
	}

	prompt := buildGenerationPrompt(*task, model.VisualPlanSlot{
		Slot: 2, VisualRole: "核心利益点", Composition: "Product right, copy left",
		Scene: "Clean contextual scene", Lighting: "Soft daylight", SellingPoint: "Verified benefit",
		TextLayout: "Left safe area", GenerationPrompt: "Keep exact product geometry",
	})
	for _, field := range []string{
		"Subject:", "Scene:", "Action:", "Composition:", "Lighting:", "Style:",
		"Color Palette:", "Camera Angle:", "Product Placement:", "Text Layout:",
		"In-Image Text:", "Details:", "Negative Prompt:", "Aspect Ratio: 1:1",
	} {
		if !strings.Contains(prompt, field) {
			t.Errorf("generation prompt missing %q", field)
		}
	}
}

func TestImageEditMultipartAcceptsSingleProductImageAndSquareSize(t *testing.T) {
	body, contentType, err := buildImageEditMultipart("gpt-image-2", []imageInput{{
		Content: tinyPNG(t), MIMEType: "image/png", Filename: "product.png",
	}}, "generate an Amazon listing image")
	if err != nil {
		t.Fatalf("buildImageEditMultipart() error = %v, want nil", err)
	}
	if len(body) == 0 || !strings.HasPrefix(contentType, "multipart/form-data;") {
		t.Fatalf("multipart output invalid: bytes=%d contentType=%q", len(body), contentType)
	}
	if !strings.Contains(string(body), "1024x1024") {
		t.Fatalf("multipart body missing square size: %q", string(body))
	}
}

func TestAmazonPluginRequiresGPTImage25AndPublicProvider(t *testing.T) {
	enabled := true
	valid := mmModel.Model{
		Name: "gpt-image-2.5-sunburst", ModelType: mmModel.DefaultKeyImage, Status: &enabled,
		Provider: mmModel.ModelProvider{Type: "openai", BaseUrl: "https://api.example.com/v1", ApiKey: "test-key", Status: &enabled},
	}
	if err := validateImageEditModel(valid); err != nil {
		t.Fatalf("valid GPT Image 2.5 model rejected: %v", err)
	}
	wrongModel := valid
	wrongModel.Name = "gpt-image-1"
	if err := validateImageEditModel(wrongModel); err == nil {
		t.Fatal("non-GPT Image 2.5 model accepted")
	}
	privateProvider := valid
	privateProvider.Provider.BaseUrl = "http://127.0.0.1:8080/v1"
	if err := validateImageEditModel(privateProvider); err == nil {
		t.Fatal("private provider URL accepted")
	}
	insecureProvider := valid
	insecureProvider.Provider.BaseUrl = "http://api.example.com/v1"
	if err := validateImageEditModel(insecureProvider); err == nil {
		t.Fatal("plaintext HTTP provider URL accepted")
	}
	wrongCase := valid
	wrongCase.Name = "GPT-IMAGE-2.5-SUNBURST"
	if err := validateImageEditModel(wrongCase); err == nil {
		t.Fatal("non-canonical GPT Image 2.5 model name accepted")
	}
	disabled := false
	disabledModel := valid
	disabledModel.Status = &disabled
	if err := validateImageEditModel(disabledModel); err == nil {
		t.Fatal("disabled GPT Image 2.5 model accepted")
	}
	disabledProvider := valid
	disabledProvider.Provider.Status = &disabled
	if err := validateImageEditModel(disabledProvider); err == nil {
		t.Fatal("disabled GPT Image 2.5 provider accepted")
	}
}
