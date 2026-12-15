package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	orgRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type fakeImageBillingGateway struct {
	points                      int
	pointsErr                   error
	deductErr                   error
	ledgerPoints                int
	ledgerFound                 bool
	ledgerErr                   error
	ledgerAvailableBeforeDeduct bool
	pointsCalls                 int
	deductCalls                 int
	lastRequest                 orgRequest.PointsRequest
	beforeDeduct                func(orgRequest.PointsRequest)
}

func (f *fakeImageBillingGateway) ImagePoints(context.Context, uint, string, int) (int, error) {
	f.pointsCalls++
	return f.points, f.pointsErr
}

func (f *fakeImageBillingGateway) Deduct(_ context.Context, req orgRequest.PointsRequest) error {
	f.deductCalls++
	f.lastRequest = req
	if f.beforeDeduct != nil {
		f.beforeDeduct(req)
	}
	return f.deductErr
}

func (f *fakeImageBillingGateway) FindCharge(context.Context, uint, string) (int, bool, error) {
	if f.ledgerFound && !f.ledgerAvailableBeforeDeduct && f.deductCalls == 0 {
		return 0, false, f.ledgerErr
	}
	return f.ledgerPoints, f.ledgerFound, f.ledgerErr
}

func setupImageBillingTest(t *testing.T) (*gorm.DB, *model.AiImage) {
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

	orgID, userID := uint(12), uint(34)
	attemptedAt := time.Now().Add(-time.Minute)
	task := &model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 1},
		Model:     "image-model", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1,
		Status: model.StatusCompleted, BillingStatus: model.BillingProcessing,
		BillingAttemptedAt: &attemptedAt, OrgID: &orgID, CreatedBy: &userID,
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("create ai image: %v", err)
	}
	return db, task
}

func reloadImageBillingTask(t *testing.T, db *gorm.DB, id uint) model.AiImage {
	t.Helper()
	var task model.AiImage
	if err := db.First(&task, id).Error; err != nil {
		t.Fatalf("reload ai image: %v", err)
	}
	return task
}

func TestImageBillingPersistsActualSuccessfulCharge(t *testing.T) {
	db, task := setupImageBillingTest(t)
	gateway := &fakeImageBillingGateway{points: 27}
	if err := settleImageBilling(context.Background(), task, 2, gateway); err != nil {
		t.Fatalf("settle image billing: %v", err)
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingSucceeded || stored.ChargedPoints != 27 || stored.BilledAt == nil {
		t.Fatalf("unexpected successful billing state: %+v", stored)
	}
	if gateway.deductCalls != 1 || gateway.lastRequest.RelatedOrderId != imageBillingOrderID(task.ID) {
		t.Fatalf("deduct calls=%d order=%q", gateway.deductCalls, gateway.lastRequest.RelatedOrderId)
	}
}

func TestImageBillingPersistsSnapshotBeforeDeduct(t *testing.T) {
	db, task := setupImageBillingTest(t)
	gateway := &fakeImageBillingGateway{points: 27}
	gateway.beforeDeduct = func(req orgRequest.PointsRequest) {
		stored := reloadImageBillingTask(t, db, task.ID)
		if stored.BillingQuantity != 2 || stored.BillingIntendedPoints != 27 {
			t.Fatalf("billing snapshot before debit = quantity:%d points:%d, want 2/27", stored.BillingQuantity, stored.BillingIntendedPoints)
		}
		if req.Quantity != 2 || req.Points != 27 {
			t.Fatalf("debit request does not match snapshot: %+v", req)
		}
	}
	if err := settleImageBilling(context.Background(), task, 2, gateway); err != nil {
		t.Fatalf("settle image billing: %v", err)
	}
}

func TestImageBillingReconcilesCommittedChargeAfterAmbiguousError(t *testing.T) {
	db, task := setupImageBillingTest(t)
	gateway := &fakeImageBillingGateway{
		points: 27, deductErr: errors.New("commit response lost"), ledgerPoints: 27, ledgerFound: true,
	}
	if err := settleImageBilling(context.Background(), task, 1, gateway); err != nil {
		t.Fatalf("settle reconciled billing: %v", err)
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingSucceeded || stored.ChargedPoints != 27 {
		t.Fatalf("committed charge was not reconciled: %+v", stored)
	}
	if gateway.deductCalls != 1 {
		t.Fatalf("ambiguous charge was replayed: calls=%d", gateway.deductCalls)
	}
}

func TestImageBillingDoesNotTreatNonDebitLedgerRowAsCommittedCharge(t *testing.T) {
	db, task := setupImageBillingTest(t)
	gateway := &fakeImageBillingGateway{
		points: 27, deductErr: errors.New("commit response lost"), ledgerPoints: 0, ledgerFound: true,
	}
	if err := settleImageBilling(context.Background(), task, 1, gateway); err == nil {
		t.Fatal("non-debit ledger row must not reconcile an ambiguous charge as succeeded")
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingUnknown || stored.ChargedPoints != 0 || stored.BillingErrorCode != imageBillingErrorKeyConflict {
		t.Fatalf("conflicting non-debit ledger row was not held for operator review: %+v", stored)
	}
	if gateway.deductCalls != 1 {
		t.Fatalf("ambiguous charge was replayed: calls=%d", gateway.deductCalls)
	}
}

func TestImageBillingRecordsStableFailureWithoutRawError(t *testing.T) {
	db, task := setupImageBillingTest(t)
	gateway := &fakeImageBillingGateway{points: 27, deductErr: errors.New("secret database detail")}
	if err := settleImageBilling(context.Background(), task, 1, gateway); err == nil {
		t.Fatal("settle billing error=nil, want explicit failed outcome")
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingFailed || stored.ChargedPoints != 0 {
		t.Fatalf("unexpected failed billing state: %+v", stored)
	}
	if stored.BillingErrorCode != imageBillingErrorDeductionFailed || stored.BillingErrorCode == "secret database detail" {
		t.Fatalf("billing error was not reduced to a stable code: %q", stored.BillingErrorCode)
	}
}

func TestImageBillingReconciliationNeverRedeductsUnknownOutcome(t *testing.T) {
	db, task := setupImageBillingTest(t)
	old := time.Now().Add(-imageBillingUnknownAfter - time.Minute)
	if err := db.Model(task).Update("billing_attempted_at", old).Error; err != nil {
		t.Fatalf("age billing attempt: %v", err)
	}
	gateway := &fakeImageBillingGateway{}
	if err := reconcileImageBilling(context.Background(), task.ID, gateway, time.Now()); err != nil {
		t.Fatalf("reconcile image billing: %v", err)
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingUnknown || stored.BillingErrorCode != imageBillingErrorOutcomeUnknown {
		t.Fatalf("unexpected unknown billing state: %+v", stored)
	}
	if gateway.deductCalls != 0 {
		t.Fatalf("read-only reconciliation replayed deduction: calls=%d", gateway.deductCalls)
	}
}

func TestStaleBillingRecoveryEnsuresChargeExactlyOnce(t *testing.T) {
	db, task := setupImageBillingTest(t)
	old := time.Now().Add(-imageBillingUnknownAfter - time.Minute)
	if err := db.Model(task).Updates(map[string]any{
		"billing_status":       model.BillingProcessing,
		"billing_attempted_at": old,
	}).Error; err != nil {
		t.Fatalf("age billing attempt: %v", err)
	}
	gateway := &fakeImageBillingGateway{points: 27}
	service := &AiImageService{billingGateway: gateway}

	service.FailOrphanedImagesOnStartup()
	service.FailOrphanedImagesOnStartup()

	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingSucceeded || stored.ChargedPoints != 27 {
		t.Fatalf("stale billing was not recovered: %+v", stored)
	}
	if gateway.deductCalls != 1 {
		t.Fatalf("stale billing deduction calls=%d, want 1", gateway.deductCalls)
	}
}

func TestGetAiImageDoesNotMutateOrDeductBilling(t *testing.T) {
	db, task := setupImageBillingTest(t)
	old := time.Now().Add(-imageBillingUnknownAfter - time.Minute)
	if err := db.Model(task).Updates(map[string]any{
		"billing_status":       model.BillingProcessing,
		"billing_attempted_at": old,
	}).Error; err != nil {
		t.Fatalf("age billing attempt: %v", err)
	}
	gateway := &fakeImageBillingGateway{points: 27}
	service := &AiImageService{billingGateway: gateway}

	if _, err := service.GetAiImage(task.ID, *task.CreatedBy); err != nil {
		t.Fatalf("get image: %v", err)
	}

	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingProcessing {
		t.Fatalf("GET mutated billing status to %q", stored.BillingStatus)
	}
	if gateway.deductCalls != 0 {
		t.Fatalf("GET issued a debit: calls=%d", gateway.deductCalls)
	}
}
