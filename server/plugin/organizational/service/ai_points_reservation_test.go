package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

func reservationDB(t *testing.T, balance int) (*gorm.DB, uint) {
	t.Helper()
	db := setupTenantTestDB(t)
	if err := db.AutoMigrate(&model.AIPointsReservation{}, &model.PointTransaction{}, &model.MemberPoints{}); err != nil {
		t.Fatal(err)
	}
	company, _ := createTestCompany(t, db, "预留回归", 880)
	if err := db.Model(&company).Update("points_balance", balance).Error; err != nil {
		t.Fatal(err)
	}
	return db, company.ID
}

func assertReservationBalance(t *testing.T, db *gorm.DB, orgID uint, want int) {
	t.Helper()
	var org model.Organizational
	if err := db.First(&org, orgID).Error; err != nil {
		t.Fatal(err)
	}
	if org.PointsBalance != want {
		t.Fatalf("balance=%d want=%d", org.PointsBalance, want)
	}
}

func TestAIReservationInsufficientPositiveBalanceNeverStartsCall(t *testing.T) {
	db, org := reservationDB(t, 1)
	calls := 0
	for i := 0; i < 3; i++ {
		if err := ReserveAIPoints(context.Background(), org, 7, "result:1", "result:1:v1", "image", 10); err == nil {
			calls++
		}
	}
	if calls != 0 {
		t.Fatalf("provider starts=%d", calls)
	}
	assertReservationBalance(t, db, org, 1)
	var n int64
	if err := db.Model(&model.PointTransaction{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("unexpected ledger rows %d", n)
	}
}

func TestAIReservationSettledExactlyOnceAndBlocksCrashReplay(t *testing.T) {
	db, org := reservationDB(t, 30)
	ctx := context.Background()
	if err := ReserveAIPoints(ctx, org, 7, "result:1", "result:1:v1", "image", 10); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"result:1:v1", "result:1:v2"} {
		if err := ReserveAIPoints(ctx, org, 7, "result:1", key, "image", 10); err == nil {
			t.Fatal("pending attempt was replayed")
		}
	}
	assertReservationBalance(t, db, org, 20)
	if err := db.Transaction(func(tx *gorm.DB) error { return SettleAIPoints(tx, org, "result:1:v1") }); err != nil {
		t.Fatal(err)
	}
	if err := RefundAIPoints(ctx, org, "result:1:v1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error { return SettleAIPoints(tx, org, "result:1:v1") }); err == nil {
		t.Fatal("settled twice")
	}
	if err := ReserveAIPoints(ctx, org, 7, "result:1", "result:1:v3", "image", 10); err == nil {
		t.Fatal("successful slot billed twice")
	}
	assertReservationBalance(t, db, org, 20)
	var n int64
	if err := db.Model(&model.PointTransaction{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("ledger rows=%d", n)
	}
}

func TestAIReservationRollbackRefundAndRetry(t *testing.T) {
	db, org := reservationDB(t, 30)
	ctx := context.Background()
	if err := ReserveAIPoints(ctx, org, 7, "result:1", "result:1:v1", "image", 10); err != nil {
		t.Fatal(err)
	}
	writeFailure := errors.New("result write failed")
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := SettleAIPoints(tx, org, "result:1:v1"); err != nil {
			return err
		}
		return writeFailure
	})
	if !errors.Is(err, writeFailure) {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := RefundAIPoints(ctx, org, "result:1:v1"); err != nil {
			t.Fatal(err)
		}
	}
	assertReservationBalance(t, db, org, 30)
	var member model.MemberPoints
	if err := db.Where("org_node_id = ? AND user_id = ?", org, 7).First(&member).Error; err != nil {
		t.Fatal(err)
	}
	if member.PointsUsed != 0 {
		t.Fatalf("usage=%d", member.PointsUsed)
	}
	if err := ReserveAIPoints(ctx, org, 7, "result:1", "result:1:v1", "image", 10); err == nil {
		t.Fatal("old queue message replayed after refund")
	}
	if err := ReserveAIPoints(ctx, org, 7, "result:1", "result:1:v2", "image", 10); err != nil {
		t.Fatal(err)
	}
	assertReservationBalance(t, db, org, 20)
}

func TestAIReservationLedgerFailureRollsBackBalance(t *testing.T) {
	db, org := reservationDB(t, 30)
	if err := db.Migrator().DropTable(&model.PointTransaction{}); err != nil {
		t.Fatal(err)
	}
	if err := ReserveAIPoints(context.Background(), org, 7, "result:1", "result:1:v1", "image", 10); err == nil {
		t.Fatal("missing ledger accepted")
	}
	assertReservationBalance(t, db, org, 30)
	var n int64
	if err := db.Model(&model.AIPointsReservation{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("reservation rows=%d", n)
	}
}

func TestAIReservationRespectsMemberQuotaAndCompanyIsolation(t *testing.T) {
	db, org := reservationDB(t, 100)
	user := uint(7)
	if err := db.Create(&model.MemberPoints{OrgNodeId: &org, UserId: &user, PointsLimit: 15}).Error; err != nil {
		t.Fatal(err)
	}
	if err := ReserveAIPoints(context.Background(), org, user, "result:1", "result:1:v1", "image", 10); err != nil {
		t.Fatal(err)
	}
	if err := ReserveAIPoints(context.Background(), org, user, "result:2", "result:2:v1", "image", 10); err == nil {
		t.Fatal("quota exceeded")
	}
	other, _ := createTestCompany(t, db, "另一公司", 990)
	if err := db.Model(&other).Update("points_balance", 100).Error; err != nil {
		t.Fatal(err)
	}
	if err := ReserveAIPoints(context.Background(), other.ID, user, "result:1", "result:1:v1", "image", 10); err != nil {
		t.Fatal(err)
	}
	assertReservationBalance(t, db, org, 90)
	assertReservationBalance(t, db, other.ID, 90)
}

func TestAITextReservationSettlesActualAmountAndTokenUsage(t *testing.T) {
	for _, actual := range []int{0, 4, 10} {
		t.Run(fmt.Sprintf("actual_%d", actual), func(t *testing.T) {
			db, org := reservationDB(t, 30)
			const key = "draft:1:v1"
			if err := ReserveAITextPoints(t.Context(), org, 7, "draft:1", key, "vision-model", 10); err != nil {
				t.Fatal(err)
			}
			if err := db.Transaction(func(tx *gorm.DB) error { return SettleAIPointsAmount(tx, org, key, actual, 123, 45) }); err != nil {
				t.Fatal(err)
			}
			assertReservationBalance(t, db, org, 30-actual)
			var reservation model.AIPointsReservation
			if err := db.Where("org_id = ? AND attempt_key = ?", org, key).First(&reservation).Error; err != nil {
				t.Fatal(err)
			}
			if reservation.State != "settled" || reservation.Points != actual || reservation.Unit != "token" {
				t.Fatalf("unexpected actual settlement: %+v", reservation)
			}
			var member model.MemberPoints
			if err := db.Where("org_node_id = ? AND user_id = ?", org, 7).First(&member).Error; err != nil {
				t.Fatal(err)
			}
			if member.PointsUsed != actual {
				t.Fatalf("member usage=%d, want actual=%d", member.PointsUsed, actual)
			}
			transactions := make([]model.PointTransaction, 0)
			if err := db.Where("related_order_id = ?", key).Order("id").Find(&transactions).Error; err != nil {
				t.Fatal(err)
			}
			if len(transactions) != 2 {
				t.Fatalf("ledger rows=%d, want reserve and actual settlement", len(transactions))
			}
			reserve, settle := transactions[0], transactions[1]
			if reserve.Unit == nil || *reserve.Unit != "token" || reserve.Quantity == nil || *reserve.Quantity != 0 {
				t.Fatalf("text reserve incorrectly records image or invented token quantity: %+v", reserve)
			}
			if settle.PointsChanged == nil || *settle.PointsChanged != 10-actual ||
				settle.Unit == nil || *settle.Unit != "token" || settle.Quantity == nil || *settle.Quantity != 168 ||
				settle.InputTokens == nil || *settle.InputTokens != 123 || settle.OutputTokens == nil || *settle.OutputTokens != 45 ||
				settle.ModelName == nil || *settle.ModelName != "vision-model" {
				t.Fatalf("actual cost/token ledger mismatch: %+v", settle)
			}
			if err := db.Transaction(func(tx *gorm.DB) error { return SettleAIPointsAmount(tx, org, key, actual, 123, 45) }); err == nil {
				t.Fatal("duplicate actual settlement accepted")
			}
			if err := RefundAIPoints(t.Context(), org, key); err != nil {
				t.Fatal(err)
			}
			assertReservationBalance(t, db, org, 30-actual)
			var count int64
			if err := db.Model(&model.PointTransaction{}).Count(&count).Error; err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("duplicate settlement/refund added ledger rows: %d", count)
			}
		})
	}
}

func TestAITextSettlementRejectsInvalidUsageWithoutMutation(t *testing.T) {
	db, org := reservationDB(t, 30)
	const key = "draft:1:v1"
	if err := ReserveAITextPoints(t.Context(), org, 7, "draft:1", key, "vision-model", 10); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][3]int{{11, 1, 1}, {-1, 1, 1}, {4, -1, 1}, {4, 1, -1}} {
		if err := db.Transaction(func(tx *gorm.DB) error {
			return SettleAIPointsAmount(tx, org, key, invalid[0], invalid[1], invalid[2])
		}); err == nil {
			t.Fatalf("invalid settlement accepted: %v", invalid)
		}
	}
	assertReservationBalance(t, db, org, 20)
	var reservation model.AIPointsReservation
	if err := db.Where("attempt_key = ?", key).First(&reservation).Error; err != nil {
		t.Fatal(err)
	}
	if reservation.State != "reserved" || reservation.Points != 10 {
		t.Fatalf("invalid settlement changed reservation: %+v", reservation)
	}
	var count int64
	if err := db.Model(&model.PointTransaction{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("invalid settlement added ledger rows: %d", count)
	}
}

func TestAITextSettlementFailureRollsBackRefundUsageAndState(t *testing.T) {
	for _, failure := range []string{"ledger", "reservation"} {
		t.Run(failure, func(t *testing.T) {
			db, org := reservationDB(t, 30)
			const key = "draft:1:v1"
			if err := ReserveAITextPoints(t.Context(), org, 7, "draft:1", key, "vision-model", 10); err != nil {
				t.Fatal(err)
			}
			injected := errors.New("actual settlement write failed")
			if failure == "ledger" {
				if err := db.Callback().Create().Before("gorm:create").Register("test:settlement_ledger", func(tx *gorm.DB) {
					if tx.Statement.Table == (model.PointTransaction{}).TableName() {
						tx.AddError(injected)
					}
				}); err != nil {
					t.Fatal(err)
				}
			} else if err := db.Callback().Update().Before("gorm:update").Register("test:settlement_state", func(tx *gorm.DB) {
				if tx.Statement.Table == (model.AIPointsReservation{}).TableName() {
					tx.AddError(injected)
				}
			}); err != nil {
				t.Fatal(err)
			}
			err := db.Transaction(func(tx *gorm.DB) error { return SettleAIPointsAmount(tx, org, key, 4, 123, 45) })
			if !errors.Is(err, injected) {
				t.Fatalf("settlement error=%v, want injected failure", err)
			}
			assertReservationBalance(t, db, org, 20)
			var member model.MemberPoints
			if err := db.Where("org_node_id = ? AND user_id = ?", org, 7).First(&member).Error; err != nil {
				t.Fatal(err)
			}
			if member.PointsUsed != 10 {
				t.Fatalf("failed settlement refunded member usage: %d", member.PointsUsed)
			}
			var reservation model.AIPointsReservation
			if err := db.Where("attempt_key = ?", key).First(&reservation).Error; err != nil {
				t.Fatal(err)
			}
			if reservation.State != "reserved" || reservation.Points != 10 {
				t.Fatalf("failed settlement mutated reservation: %+v", reservation)
			}
			var count int64
			if err := db.Model(&model.PointTransaction{}).Count(&count).Error; err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("failed settlement retained extra ledger rows: %d", count)
			}
		})
	}
}
