package service

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func setupImageOrphanTest(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}); err != nil {
		t.Fatalf("migrate ai images: %v", err)
	}
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = previousDB, previousLog })
	return db
}

func loadOrphanTask(t *testing.T, db *gorm.DB, id uint) model.AiImage {
	t.Helper()
	var task model.AiImage
	if err := db.First(&task, id).Error; err != nil {
		t.Fatalf("reload task %d: %v", id, err)
	}
	return task
}

func TestFailOrphanedImagesUsesDurableProviderBoundaryAndChargesOnce(t *testing.T) {
	db := setupImageOrphanTest(t)
	orgID, userID := uint(61), uint(62)
	attemptedAt := time.Now().Add(-25 * time.Minute)
	rows := []model.AiImage{
		{GVA_MODEL: global.GVA_MODEL{ID: 701}, Model: "test", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1, Status: model.StatusPending, BillingStatus: model.BillingPending, ProviderBoundaryTracked: true},
		{GVA_MODEL: global.GVA_MODEL{ID: 702}, Model: "test", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending, ProviderBoundaryTracked: true},
		{GVA_MODEL: global.GVA_MODEL{ID: 703}, Model: "test", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending, BillingQuantity: 1, BillingIntendedPoints: 13, ProviderBoundaryTracked: true, ProviderAttemptedAt: &attemptedAt, OrgID: &orgID, CreatedBy: &userID},
		{GVA_MODEL: global.GVA_MODEL{ID: 704}, Model: "legacy", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending},
		{GVA_MODEL: global.GVA_MODEL{ID: 707}, Model: "snapshot-missing", Action: model.ActionGenerate, AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending, ProviderBoundaryTracked: true, ProviderAttemptedAt: &attemptedAt, OrgID: &orgID, CreatedBy: &userID},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create rows: %v", err)
	}
	old := time.Now().Add(-20 * time.Minute)
	if err := db.Model(&model.AiImage{}).Where("id IN ?", []uint{701, 702, 703, 704, 707}).UpdateColumn("updated_at", old).Error; err != nil {
		t.Fatalf("age rows: %v", err)
	}

	billing := &fakeImageBillingGateway{points: 13}
	service := &AiImageService{billingGateway: billing}
	service.FailOrphanedImagesOnStartup()
	service.FailOrphanedImagesOnStartup()

	pending := loadOrphanTask(t, db, 701)
	preBoundary := loadOrphanTask(t, db, 702)
	postBoundary := loadOrphanTask(t, db, 703)
	legacy := loadOrphanTask(t, db, 704)
	missingSnapshot := loadOrphanTask(t, db, 707)
	if pending.Status != model.StatusFailed || preBoundary.Status != model.StatusFailed {
		t.Fatalf("unattempted work must fail safely: pending=%+v pre=%+v", pending, preBoundary)
	}
	if preBoundary.BillingStatus != model.BillingPending {
		t.Fatalf("pre-provider orphan was charged: %+v", preBoundary)
	}
	if postBoundary.Status != model.StatusUnknown || postBoundary.BillingStatus != model.BillingSucceeded || postBoundary.ChargedPoints != 13 {
		t.Fatalf("post-provider orphan was not settled once: %+v", postBoundary)
	}
	if legacy.Status != model.StatusUnknown || legacy.BillingStatus != model.BillingPending {
		t.Fatalf("legacy orphan was replayable or retroactively charged: %+v", legacy)
	}
	if missingSnapshot.Status != model.StatusUnknown || missingSnapshot.BillingStatus != model.BillingUnknown || missingSnapshot.ChargedPoints != 0 {
		t.Fatalf("post-provider row without frozen price was guessed or made deletable: %+v", missingSnapshot)
	}
	if billing.deductCalls != 1 {
		t.Fatalf("startup recovery deducted %d times, want exactly once", billing.deductCalls)
	}
}

func TestStaleImageSweeperUsesDurableProviderBoundaryAndChargesOnce(t *testing.T) {
	db := setupImageOrphanTest(t)
	orgID, userID := uint(71), uint(72)
	attemptedAt := time.Now().Add(-staleTaskTimeout - time.Minute)
	preBoundary := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 705}, Model: "test", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
		ProviderBoundaryTracked: true,
	}
	postBoundary := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 706}, Model: "test", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusProcessing, BillingStatus: model.BillingPending,
		BillingQuantity: 1, BillingIntendedPoints: 17,
		ProviderBoundaryTracked: true, ProviderAttemptedAt: &attemptedAt, OrgID: &orgID, CreatedBy: &userID,
	}
	if err := db.Create(&[]model.AiImage{preBoundary, postBoundary}).Error; err != nil {
		t.Fatalf("create tasks: %v", err)
	}
	old := time.Now().Add(-staleTaskTimeout - time.Minute)
	if err := db.Model(&model.AiImage{}).Where("id IN ?", []uint{705, 706}).UpdateColumn("updated_at", old).Error; err != nil {
		t.Fatalf("age tasks: %v", err)
	}

	billing := &fakeImageBillingGateway{points: 17}
	service := &AiImageService{billingGateway: billing}
	service.sweepStaleAiImages()
	service.sweepStaleAiImages()

	preBoundary = loadOrphanTask(t, db, 705)
	postBoundary = loadOrphanTask(t, db, 706)
	if preBoundary.Status != model.StatusFailed || preBoundary.BillingStatus != model.BillingPending {
		t.Fatalf("sweeper charged a pre-provider orphan: %+v", preBoundary)
	}
	if postBoundary.Status != model.StatusUnknown || postBoundary.BillingStatus != model.BillingSucceeded || postBoundary.ChargedPoints != 17 {
		t.Fatalf("sweeper did not settle post-provider orphan: %+v", postBoundary)
	}
	if billing.deductCalls != 1 {
		t.Fatalf("sweeper deducted %d times, want exactly once", billing.deductCalls)
	}
}
