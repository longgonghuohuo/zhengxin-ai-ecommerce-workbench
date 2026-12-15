package service

import (
	"fmt"
	"strings"
	"testing"
)

func validVisualPlanContent(referenceCount int) string {
	items := make([]string, 0, 7)
	for slot := 1; slot <= 7; slot++ {
		imageType := "secondary"
		headline := fmt.Sprintf("Clear Benefit %d", slot)
		supporting := "Short supporting copy"
		if slot == 1 {
			imageType = "main"
			headline = ""
			supporting = ""
		}
		referencePosition := 0
		if referenceCount > 0 {
			referencePosition = (slot-1)%referenceCount + 1
		}
		items = append(items, fmt.Sprintf(`{"slot":%d,"referencePosition":%d,"imageType":%q,"visualRole":%q,"headline":%q,"supportingCopy":%q,"composition":"product-first composition","scene":"clean compliant scene","lighting":"soft studio light","sellingPoint":"verified benefit","textLayout":"clear safe area","generationPrompt":"preserve the real product"}`,
			slot, referencePosition, imageType, defaultVisualRole(slot), headline, supporting))
	}
	return "```json\n{\"summary\":\"Amazon US seven-image strategy\",\"slots\":[" + strings.Join(items, ",") + "]}\n```"
}

func TestParseVisualPlan(t *testing.T) {
	plan, err := parseVisualPlan(validVisualPlanContent(2), 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	if len(plan.Slots) != 7 || plan.Slots[6].Slot != 7 {
		t.Fatalf("parseVisualPlan() slots = %#v", plan.Slots)
	}
	if plan.Slots[0].Headline != "" || plan.Slots[1].Headline == "" {
		t.Fatalf("main/secondary copy contract violated: %#v", plan.Slots[:2])
	}
}

func TestParseVisualPlanNormalizesOptionalReferencePosition(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(2), `"slot":1,"referencePosition":1`, `"slot":1,"referencePosition":99`, 1)
	plan, err := parseVisualPlan(content, 2)
	if err != nil {
		t.Fatalf("parseVisualPlan() unexpected error: %v", err)
	}
	if plan.Slots[0].ReferencePosition != 1 || plan.Slots[1].ReferencePosition != 2 {
		t.Fatalf("reference positions = %d,%d, want 1,2", plan.Slots[0].ReferencePosition, plan.Slots[1].ReferencePosition)
	}
}

func TestParseVisualPlanRejectsMainImageCopy(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(0), `"headline":""`, `"headline":"SALE"`, 1)
	if _, err := parseVisualPlan(content, 0); err == nil {
		t.Fatal("parseVisualPlan() expected main-image copy validation error")
	}
}

func TestParseVisualPlanRejectsChineseSecondaryCopy(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(0), `"headline":"Clear Benefit 2"`, `"headline":"核心卖点"`, 1)
	if _, err := parseVisualPlan(content, 0); err == nil {
		t.Fatal("parseVisualPlan() expected English-copy validation error")
	}
}

func TestParseVisualPlanRejectsNonLatinSecondaryCopy(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(0), `"headline":"Clear Benefit 2"`, `"headline":"Надежный выбор"`, 1)
	if _, err := parseVisualPlan(content, 0); err == nil {
		t.Fatal("parseVisualPlan() expected non-Latin copy validation error")
	}
}

func TestParseVisualPlanRejectsSymbolOnlyHeadline(t *testing.T) {
	content := strings.Replace(validVisualPlanContent(0), `"headline":"Clear Benefit 2"`, `"headline":"360° + 20%"`, 1)
	if _, err := parseVisualPlan(content, 0); err == nil {
		t.Fatal("parseVisualPlan() expected a Latin-letter headline validation error")
	}
}

func TestBuildPlanningImagePartRejectsSpoofedImage(t *testing.T) {
	if _, err := buildPlanningImagePart([]byte("not an image"), "image/png"); err == nil {
		t.Fatal("buildPlanningImagePart() accepted spoofed image bytes")
	}
}
