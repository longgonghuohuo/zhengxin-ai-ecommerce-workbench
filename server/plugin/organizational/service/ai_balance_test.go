package service

import (
	"context"
	"errors"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

func TestRequirePositiveAIBalanceUsesCompanyRoot(t *testing.T) {
	db := setupTenantTestDB(t)
	company, department := createTestCompany(t, db, "余额企业", 500)
	if err := db.Model(&model.Organizational{}).Where("id = ?", company.ID).
		Update("points_balance", 12).Error; err != nil {
		t.Fatal(err)
	}

	billingOrgID, err := PointTransactionService.RequirePositiveAIBalance(context.Background(), department.ID)
	if err != nil {
		t.Fatalf("department should use funded company root: %v", err)
	}
	if billingOrgID != company.ID {
		t.Fatalf("billing org = %d, want company root %d", billingOrgID, company.ID)
	}
}

func TestRequirePositiveAIBalanceRejectsDepletedCompany(t *testing.T) {
	db := setupTenantTestDB(t)
	company, department := createTestCompany(t, db, "零余额企业", 600)

	for _, balance := range []int{0, -1} {
		if err := db.Model(&model.Organizational{}).Where("id = ?", company.ID).
			Update("points_balance", balance).Error; err != nil {
			t.Fatal(err)
		}
		_, err := PointTransactionService.RequirePositiveAIBalance(context.Background(), department.ID)
		if !errors.Is(err, ErrOrgPointsDepleted) {
			t.Fatalf("balance %d error = %v, want ErrOrgPointsDepleted", balance, err)
		}
	}
}

func TestRequirePositiveAIBalanceFailsClosed(t *testing.T) {
	setupTenantTestDB(t)
	if _, err := PointTransactionService.RequirePositiveAIBalance(context.Background(), 999999); err == nil {
		t.Fatal("missing organization must fail closed")
	}
}
