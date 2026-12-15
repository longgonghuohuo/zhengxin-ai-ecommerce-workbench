package service

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type providerOutcomeTestGenerator struct {
	err            error
	calls          int
	beforeGenerate func()
}

func (g *providerOutcomeTestGenerator) Generate(req *external_api.ImageGenerateRequest) (*external_api.ImageGenerateResponse, error) {
	g.calls++
	if g.beforeGenerate != nil {
		g.beforeGenerate()
	}
	if err := external_api.MarkImageProviderAttempt(req); err != nil {
		return nil, err
	}
	return nil, g.err
}

func (g *providerOutcomeTestGenerator) GetModelName() string { return "outcome-test-model" }

func setupProviderOutcomeTest(t *testing.T) (*gorm.DB, *model.AiImage) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}); err != nil {
		t.Fatalf("migrate ai image: %v", err)
	}
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLog
	})

	orgID, userID := uint(21), uint(22)
	task := &model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 801},
		Model:     "outcome-test-model", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1,
		Status: model.StatusPending, BillingStatus: model.BillingPending, OrgID: &orgID, CreatedBy: &userID,
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("create image task: %v", err)
	}
	return db, task
}

func TestProviderOutcomeUnknownChargesOnceAndNeverReplays(t *testing.T) {
	db, task := setupProviderOutcomeTest(t)
	billing := &fakeImageBillingGateway{points: 19}
	generator := &providerOutcomeTestGenerator{
		err: external_api.ProviderOutcomeUnknown(errors.New("provider response lost")),
		beforeGenerate: func() {
			stored := reloadImageBillingTask(t, db, task.ID)
			if stored.BillingQuantity != 1 || stored.BillingIntendedPoints != 19 {
				t.Fatalf("provider called before immutable billing snapshot: %+v", stored)
			}
			if stored.ProviderAttemptedAt != nil {
				t.Fatalf("provider marker persisted before request write: %+v", stored)
			}
		},
	}
	service := &AiImageService{billingGateway: billing}
	req := &request.CreateAiImageRequest{Model: task.Model, Action: task.Action, Prompt: "paid request", AspectRatio: task.AspectRatio}

	if err := service.generateImage(task, generator, req); err == nil {
		t.Fatal("unknown provider outcome returned nil error")
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.Status != model.StatusUnknown || stored.BillingStatus != model.BillingSucceeded || stored.ChargedPoints != 19 {
		t.Fatalf("unknown outcome was not durably charged once: %+v", stored)
	}
	if generator.calls != 1 || billing.pointsCalls != 1 || billing.deductCalls != 1 {
		t.Fatalf("unexpected first execution counts: provider=%d quote=%d billing=%d", generator.calls, billing.pointsCalls, billing.deductCalls)
	}

	if err := service.generateImage(&stored, generator, req); err != nil {
		t.Fatalf("terminal unknown replay check: %v", err)
	}
	if generator.calls != 1 || billing.deductCalls != 1 {
		t.Fatalf("terminal unknown task replayed paid work: provider=%d billing=%d", generator.calls, billing.deductCalls)
	}
}

func TestBillingSnapshotFailurePreventsProviderCall(t *testing.T) {
	db, task := setupProviderOutcomeTest(t)
	generator := &providerOutcomeTestGenerator{err: errors.New("must not be called")}
	billing := &fakeImageBillingGateway{pointsErr: errors.New("price unavailable")}
	service := &AiImageService{billingGateway: billing}

	err := service.generateImage(task, generator, &request.CreateAiImageRequest{Model: task.Model})
	if err == nil || !errors.Is(err, billing.pointsErr) {
		t.Fatalf("snapshot failure = %v, want price error", err)
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if generator.calls != 0 || stored.ProviderAttemptedAt != nil {
		t.Fatalf("provider crossed on snapshot failure: calls=%d task=%+v", generator.calls, stored)
	}
	if stored.Status != model.StatusFailed || stored.BillingStatus != model.BillingFailed || stored.ChargedPoints != 0 {
		t.Fatalf("snapshot failure did not close uncharged: %+v", stored)
	}
}

func TestDefiniteProviderFailureDoesNotCharge(t *testing.T) {
	db, task := setupProviderOutcomeTest(t)
	generator := &providerOutcomeTestGenerator{err: errors.New("request rejected before provider work")}
	billing := &fakeImageBillingGateway{points: 19}
	service := &AiImageService{billingGateway: billing}

	if err := service.generateImage(task, generator, &request.CreateAiImageRequest{Model: task.Model}); err == nil {
		t.Fatal("definite provider failure returned nil error")
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.Status != model.StatusFailed || stored.BillingStatus != model.BillingFailed || stored.ChargedPoints != 0 {
		t.Fatalf("definite failure did not close billing as uncharged: %+v", stored)
	}
	if billing.deductCalls != 0 {
		t.Fatalf("definite failure deducted points: calls=%d", billing.deductCalls)
	}
	if err := service.DeleteAiImage(task.ID, *task.CreatedBy); err != nil {
		t.Fatalf("definite provider rejection should be deletable: %v", err)
	}
}
