package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type fixedProductionImageBillingGateway struct {
	productionImageBillingGateway
	points int
}

func (g fixedProductionImageBillingGateway) ImagePoints(context.Context, uint, string, int) (int, error) {
	return g.points, nil
}

func setupImageBillingLedgerIntegration(t *testing.T) (*gorm.DB, *model.AiImage, uint) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AiImage{}, &orgModel.Organizational{}, &orgModel.PointTransaction{}, &orgModel.MemberPoints{}); err != nil {
		t.Fatalf("migrate billing models: %v", err)
	}
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = previousDB, previousLog })

	name, orgType, status := "图片计费企业", 1, 1
	org := orgModel.Organizational{Name: &name, Type: &orgType, Status: &status, PointsBalance: 100}
	org.ID = 8801
	if err := db.Create(&org).Error; err != nil {
		t.Fatalf("create billing organization: %v", err)
	}
	userID := uint(8802)
	old := time.Now().Add(-imageBillingUnknownAfter - time.Minute)
	task := &model.AiImage{
		GVA_MODEL: global.GVA_MODEL{ID: 8803}, Model: "image-model", Action: model.ActionGenerate,
		AspectRatio: model.AspectRatio1_1, Status: model.StatusCompleted,
		OrgID: &org.ID, CreatedBy: &userID,
		BillingStatus: model.BillingProcessing, BillingQuantity: 1, BillingIntendedPoints: 10,
		BillingAttemptedAt: &old,
	}
	if err := db.Create(task).Error; err != nil {
		t.Fatalf("create billing task: %v", err)
	}
	return db, task, org.ID
}

func TestRecoverImageBillingCreatesOneRealDebitLedger(t *testing.T) {
	db, task, orgID := setupImageBillingLedgerIntegration(t)
	gateway := fixedProductionImageBillingGateway{points: 10}
	now := time.Now()
	if err := recoverImageBilling(context.Background(), task.ID, gateway, now); err != nil {
		t.Fatalf("first billing recovery: %v", err)
	}
	if err := recoverImageBilling(context.Background(), task.ID, gateway, now.Add(imageBillingUnknownAfter)); err != nil {
		t.Fatalf("second billing recovery: %v", err)
	}

	var org orgModel.Organizational
	if err := db.First(&org, orgID).Error; err != nil {
		t.Fatalf("reload organization: %v", err)
	}
	if org.PointsBalance != 90 {
		t.Fatalf("organization balance=%d, want 90", org.PointsBalance)
	}
	var ledgerCount int64
	if err := db.Model(&orgModel.PointTransaction{}).
		Where("org_node_id = ? AND source = ? AND related_order_id = ?", orgID, PointSourceImage, imageBillingOrderID(task.ID)).
		Count(&ledgerCount).Error; err != nil {
		t.Fatalf("count debit ledger: %v", err)
	}
	if ledgerCount != 1 {
		t.Fatalf("debit ledger rows=%d, want 1", ledgerCount)
	}
	stored := reloadImageBillingTask(t, db, task.ID)
	if stored.BillingStatus != model.BillingSucceeded || stored.ChargedPoints != 10 {
		t.Fatalf("billing task not confirmed: %+v", stored)
	}
}
