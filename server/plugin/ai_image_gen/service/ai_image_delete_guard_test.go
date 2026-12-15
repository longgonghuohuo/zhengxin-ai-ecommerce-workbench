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

func setupAiImageDeleteGuardTest(t *testing.T) *gorm.DB {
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

func aiImageDeleteGuardRow(id, userID uint, status, billing string, attempted bool) model.AiImage {
	row := model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: id}, Model: "delete-test", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: status, BillingStatus: billing, CreatedBy: &userID,
	}
	if attempted {
		now := time.Now()
		row.ProviderBoundaryTracked = true
		row.ProviderAttemptedAt = &now
	}
	return row
}

func TestDeleteAiImageRejectsGenerationAndBillingNonterminalStates(t *testing.T) {
	db := setupAiImageDeleteGuardTest(t)
	const userID uint = 51
	rows := []model.AiImage{
		aiImageDeleteGuardRow(1, userID, model.StatusPending, model.BillingPending, false),
		aiImageDeleteGuardRow(2, userID, model.StatusProcessing, model.BillingPending, true),
		aiImageDeleteGuardRow(3, userID, model.StatusCompleted, model.BillingProcessing, true),
		aiImageDeleteGuardRow(4, userID, model.StatusUnknown, model.BillingUnknown, true),
		aiImageDeleteGuardRow(5, userID, model.StatusFailed, model.BillingPending, true),
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create rows: %v", err)
	}
	service := &AiImageService{}
	for _, row := range rows {
		if err := service.DeleteAiImage(row.ID, userID); err == nil {
			t.Fatalf("DeleteAiImage(%d) accepted status=%s billing=%s attempted=%t", row.ID, row.Status, row.BillingStatus, row.ProviderAttemptedAt != nil)
		}
	}
	var remaining int64
	if err := db.Model(&model.AiImage{}).Where("id IN ?", []uint{1, 2, 3, 4, 5}).Count(&remaining).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if remaining != int64(len(rows)) {
		t.Fatalf("remaining rows=%d, want %d", remaining, len(rows))
	}
}

func TestBatchDeleteAiImagesIsAtomicWhenAnyTaskIsNotDeletable(t *testing.T) {
	db := setupAiImageDeleteGuardTest(t)
	const userID uint = 52
	rows := []model.AiImage{
		aiImageDeleteGuardRow(11, userID, model.StatusCompleted, model.BillingSucceeded, true),
		aiImageDeleteGuardRow(12, userID, model.StatusCompleted, model.BillingUnknown, true),
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("create rows: %v", err)
	}
	if _, err := (&AiImageService{}).BatchDeleteAiImages([]uint{11, 12}, userID); err == nil {
		t.Fatal("batch delete accepted a billing-unknown task")
	}
	var remaining int64
	if err := db.Model(&model.AiImage{}).Where("id IN ?", []uint{11, 12}).Count(&remaining).Error; err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if remaining != 2 {
		t.Fatalf("batch delete was partial: remaining=%d, want 2", remaining)
	}
}

func TestDeleteAiImageAllowsDefinitePreProviderFailure(t *testing.T) {
	db := setupAiImageDeleteGuardTest(t)
	const userID uint = 53
	row := aiImageDeleteGuardRow(21, userID, model.StatusFailed, model.BillingPending, false)
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("create row: %v", err)
	}
	if err := (&AiImageService{}).DeleteAiImage(row.ID, userID); err != nil {
		t.Fatalf("delete definite pre-provider failure: %v", err)
	}
}
