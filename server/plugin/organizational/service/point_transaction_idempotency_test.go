package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"gorm.io/gorm"
)

func setupPointIdempotencyTest(t *testing.T) (*gorm.DB, *model.Organizational, request.PointsRequest) {
	t.Helper()
	db := setupTenantTestDB(t)
	if err := db.AutoMigrate(&model.PointTransaction{}, &model.MemberPoints{}); err != nil {
		t.Fatalf("migrate points models: %v", err)
	}
	company, _ := createTestCompany(t, db, "幂等扣费企业", 9100)
	if err := db.Model(&model.Organizational{}).Where("id = ?", company.ID).
		Update("points_balance", 100).Error; err != nil {
		t.Fatalf("fund company: %v", err)
	}
	req := request.PointsRequest{
		OrgNodeId:       company.ID,
		Points:          10,
		TransactionType: "AI图片生成",
		Remarks:         "生成1张图片",
		OperatorID:      77,
		OperatorType:    "user",
		Source:          "ai_image_gen",
		RelatedOrderId:  "ai-image:123",
		ModelName:       "image-model",
		Quantity:        1,
		Unit:            "image",
	}
	return db, &company, req
}

func TestDeductPointsSameBusinessKeyIsIdempotent(t *testing.T) {
	db, company, req := setupPointIdempotencyTest(t)
	ctx := context.Background()
	if err := PointTransactionService.DeductPoints(ctx, req); err != nil {
		t.Fatalf("first deduction: %v", err)
	}
	if err := PointTransactionService.DeductPoints(ctx, req); err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}

	var stored model.Organizational
	if err := db.First(&stored, company.ID).Error; err != nil {
		t.Fatalf("reload organization: %v", err)
	}
	if stored.PointsBalance != 90 {
		t.Fatalf("balance=%d, want 90 after an idempotent replay", stored.PointsBalance)
	}
	var ledgerCount int64
	if err := db.Model(&model.PointTransaction{}).
		Where("org_node_id = ? AND source = ? AND related_order_id = ?", req.OrgNodeId, req.Source, req.RelatedOrderId).
		Count(&ledgerCount).Error; err != nil {
		t.Fatalf("count ledger: %v", err)
	}
	if ledgerCount != 1 {
		t.Fatalf("ledger rows=%d, want 1", ledgerCount)
	}
	var usage model.MemberPoints
	if err := db.Where("org_node_id = ? AND user_id = ?", req.OrgNodeId, req.OperatorID).
		First(&usage).Error; err != nil {
		t.Fatalf("load member usage: %v", err)
	}
	if usage.PointsUsed != req.Points {
		t.Fatalf("member points used=%d, want %d", usage.PointsUsed, req.Points)
	}
}

func TestDeductPointsRejectsConflictingBusinessKey(t *testing.T) {
	db, company, req := setupPointIdempotencyTest(t)
	ctx := context.Background()
	if err := PointTransactionService.DeductPoints(ctx, req); err != nil {
		t.Fatalf("first deduction: %v", err)
	}
	conflict := req
	conflict.Points = req.Points + 1
	if err := PointTransactionService.DeductPoints(ctx, conflict); err == nil {
		t.Fatal("conflicting replay returned nil error")
	}

	var stored model.Organizational
	if err := db.First(&stored, company.ID).Error; err != nil {
		t.Fatalf("reload organization: %v", err)
	}
	if stored.PointsBalance != 90 {
		t.Fatalf("conflicting replay changed balance to %d, want 90", stored.PointsBalance)
	}
	var ledgerCount int64
	if err := db.Model(&model.PointTransaction{}).
		Where("org_node_id = ? AND source = ? AND related_order_id = ?", req.OrgNodeId, req.Source, req.RelatedOrderId).
		Count(&ledgerCount).Error; err != nil {
		t.Fatalf("count ledger: %v", err)
	}
	if ledgerCount != 1 {
		t.Fatalf("ledger rows=%d, want 1 after conflicting replay", ledgerCount)
	}
}
