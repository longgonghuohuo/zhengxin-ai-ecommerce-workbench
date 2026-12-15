package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestValidatePlanRequest(t *testing.T) {
	for _, direction := range []string{"swap_wording", "swap_need_form", "swap_scene"} {
		if err := validatePlanRequest("generic", direction, 3); err != nil {
			t.Fatalf("direction %s rejected: %v", direction, err)
		}
	}
	for _, input := range []struct {
		direction string
		count     int
	}{{"other", 3}, {"swap_scene", 0}, {"swap_scene", 8}} {
		if err := validatePlanRequest("generic", input.direction, input.count); err == nil {
			t.Fatalf("expected rejection for %#v", input)
		}
	}
}

func TestPlanQueuePolicyPreventsDuplicatePaidGeneration(t *testing.T) {
	if !canQueuePlan("draft") || !canQueuePlan("failed") || canQueuePlan("queued") || canQueuePlan("processing") {
		t.Fatal("unexpected plan queue policy")
	}
}

func TestBatchGenerationCandidatesAreKnownBeforeQuotaPreflight(t *testing.T) {
	plans := []model.Plan{
		{Position: 1, Status: model.PlanStatusDraft},
		{Position: 2, Status: model.PlanStatusFailed},
		{Position: 3, Status: model.PlanStatusSucceeded, PromptDirty: false},
		{Position: 4, Status: model.PlanStatusSucceeded, PromptDirty: true},
		{Position: 5, Status: model.PlanStatusBlocked},
		{Position: 6, Status: model.PlanStatusQueued},
	}

	candidates := batchGenerationCandidates(plans)
	if len(candidates) != 3 {
		t.Fatalf("candidate count=%d, want 3", len(candidates))
	}
	for index, position := range []int{1, 2, 4} {
		if candidates[index].Position != position {
			t.Fatalf("candidate[%d].position=%d, want %d", index, candidates[index].Position, position)
		}
	}
}

func TestPaidGenerationDisablesAsynqAutomaticRetry(t *testing.T) {
	if externalModelMaxRetry != 0 || paidGenerationMaxRetry != 0 {
		t.Fatalf("external model retries=(%d,%d), want both 0", externalModelMaxRetry, paidGenerationMaxRetry)
	}
}

func TestGenerationWorkerProcessLimitIsTwo(t *testing.T) {
	if cap(generationSlots) != 2 {
		t.Fatalf("generation worker slots=%d, want 2", cap(generationSlots))
	}
}

func TestGenerationCapacityIncludesWholeBatch(t *testing.T) {
	if err := validateGenerationCapacity(4, 1); err != nil {
		t.Fatalf("capacity boundary rejected: %v", err)
	}
	if err := validateGenerationCapacity(4, 2); err == nil {
		t.Fatal("expected whole batch capacity rejection")
	}
}

func TestInterruptedPaidGenerationRequiresManualReview(t *testing.T) {
	updates := interruptedPaidGenerationUpdates()
	if updates["status"] != model.PlanStatusFailed {
		t.Fatalf("interrupted paid generation status=%v, want %s", updates["status"], model.PlanStatusFailed)
	}
	message, _ := updates["error_message"].(string)
	if !strings.Contains(message, "结果不确定") || !strings.Contains(message, "素材库") {
		t.Fatalf("interrupted paid generation error=%q, want manual-review guidance", message)
	}
}

func TestValidateSourceAsset(t *testing.T) {
	if err := validateSourceAsset("image/png", 20*1024*1024); err != nil {
		t.Fatalf("valid image rejected: %v", err)
	}
	if err := validateSourceAsset("application/pdf", 100); err == nil {
		t.Fatal("expected MIME rejection")
	}
	if err := validateSourceAsset("image/png", 20*1024*1024+1); err == nil {
		t.Fatal("expected size rejection")
	}
}

func TestSafeErrorRedactsSecretsAndKeepsValidUTF8(t *testing.T) {
	bearerValue := "sk-live_" + strings.Repeat("1", 10)
	tokenValue := strings.Repeat("abcd", 4)
	userInfo := strings.Join([]string{"user", "pass"}, ":")
	err := errors.New(strings.Join([]string{
		"Authorization: Bearer " + bearerValue,
		"token=" + tokenValue,
		"https://" + userInfo + "@example.com/失败",
	}, " "))
	message := safeError(err)
	for _, secret := range []string{"sk-live", "abcd1234", "user:pass"} {
		if strings.Contains(message, secret) {
			t.Fatalf("secret leaked in %q", message)
		}
	}
}

func TestRedactKnownSecretHandlesUnstructuredProviderEcho(t *testing.T) {
	secret := "A1B2C3D4E5F6G7H8I9J0"
	message := redactKnownSecret("provider echoed "+secret, secret)
	if strings.Contains(message, secret) || !strings.Contains(message, "[REDACTED]") {
		t.Fatalf("known provider secret leaked in %q", message)
	}
}

func TestSanitizeVisionModelErrorRedactsBothProviderCredentials(t *testing.T) {
	value := mmModel.Model{Provider: mmModel.ModelProvider{ApiKey: "primary-credential", ApiSecret: "secondary-credential"}}
	message := sanitizeVisionModelError(errors.New("build echoed primary-credential and secondary-credential"), value).Error()
	if strings.Contains(message, "primary-credential") || strings.Contains(message, "secondary-credential") {
		t.Fatalf("vision provider credential leaked in %q", message)
	}
}
