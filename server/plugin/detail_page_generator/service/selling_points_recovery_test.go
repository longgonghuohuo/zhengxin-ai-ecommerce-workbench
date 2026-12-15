package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/gorm"
)

func sellingPointsRecoveryDB(t *testing.T) (*gorm.DB, uint) {
	t.Helper()
	db := taskTestDB(t)
	if err := db.AutoMigrate(&orgModel.Organizational{}, &orgModel.MemberPoints{}, &orgModel.PointTransaction{}, &orgModel.AIPointsReservation{}); err != nil {
		t.Fatal(err)
	}
	company := orgModel.Organizational{PointsBalance: 1000}
	if err := db.Create(&company).Error; err != nil {
		t.Fatal(err)
	}
	return db, company.ID
}

func assertSellingPointsRecoveryBalance(t *testing.T, db *gorm.DB, orgID uint, balance, used int) {
	t.Helper()
	var company orgModel.Organizational
	if err := db.First(&company, orgID).Error; err != nil {
		t.Fatal(err)
	}
	var member orgModel.MemberPoints
	if err := db.Where("org_node_id = ? AND user_id = ?", orgID, 7).First(&member).Error; err != nil {
		t.Fatal(err)
	}
	if company.PointsBalance != balance || member.PointsUsed != used {
		t.Fatalf("balance/usage=%d/%d, want %d/%d", company.PointsBalance, member.PointsUsed, balance, used)
	}
}

func seedExpiredSellingPoints(t *testing.T, db *gorm.DB, orgID uint, now time.Time, count int) []orgModel.AIPointsReservation {
	t.Helper()
	rows := make([]orgModel.AIPointsReservation, count)
	for i := range rows {
		key := fmt.Sprintf("selling_points:recovery-%03d", i)
		rows[i] = orgModel.AIPointsReservation{
			GVA_MODEL: global.GVA_MODEL{CreatedAt: now.Add(-20 * time.Minute), UpdatedAt: now.Add(-20 * time.Minute)},
			OrgID:     orgID, UserID: 7, AttemptKey: key, ResourceKey: key,
			Points: 1, ModelName: "vision-model", Unit: "token", State: "reserved",
		}
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&orgModel.Organizational{}).Where("id = ?", orgID).Update("points_balance", 1000-count).Error; err != nil {
		t.Fatal(err)
	}
	userID := uint(7)
	if err := db.Create(&orgModel.MemberPoints{OrgNodeId: &orgID, UserId: &userID, PointsUsed: count}).Error; err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestSellingPointsRecoveryReturnsExpiredBalanceAndMemberUsageOnce(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	const key = "selling_points:interrupted-request"
	if err := orgService.ReserveAITextPoints(t.Context(), orgID, 7, key, key, "vision-model", 10); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&orgModel.AIPointsReservation{}).Where("attempt_key = ?", key).Update("created_at", now.Add(-16*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 990, 10)
	reports := 0
	report := func(row orgModel.AIPointsReservation, err error) {
		reports++
		if row.OrgID != orgID || row.AttemptKey != key || err != nil {
			t.Errorf("unexpected recovery report: row=%+v err=%v", row, err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := recoverExpiredSellingPoints(t.Context(), now, orgService.RefundAIPoints, report); err != nil {
			t.Fatal(err)
		}
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 1000, 0)
	var row orgModel.AIPointsReservation
	if err := db.Where("attempt_key = ?", key).First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.State != "refunded" || reports != 1 {
		t.Fatalf("state=%s reports=%d, want refunded and one report", row.State, reports)
	}
	var ledgerCount int64
	if err := db.Model(&orgModel.PointTransaction{}).Where("related_order_id = ?", key).Count(&ledgerCount).Error; err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 2 {
		t.Fatalf("ledger rows=%d, want one reserve and one refund", ledgerCount)
	}
}

func TestSellingPointsRecoverySelectsOnlyExpiredExactTextNamespace(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	cutoff := now.Add(-15 * time.Minute)
	cases := []struct {
		name, attempt, resource, unit, state string
		created                              time.Time
		eligible                             bool
	}{
		{"expired", "selling_points:expired", "selling_points:expired", "token", "reserved", cutoff.Add(-time.Second), true},
		{"fresh", "selling_points:fresh", "selling_points:fresh", "token", "reserved", now, false},
		{"boundary", "selling_points:boundary", "selling_points:boundary", "token", "reserved", cutoff, false},
		{"settled", "selling_points:settled", "selling_points:settled", "token", "settled", cutoff.Add(-time.Hour), false},
		{"refunded", "selling_points:refunded", "selling_points:refunded", "token", "refunded", cutoff.Add(-time.Hour), false},
		{"image", "selling_points:image", "selling_points:image", "image", "reserved", cutoff.Add(-time.Hour), false},
		{"attempt-underscore", "sellingXpoints:attempt", "selling_points:attempt", "token", "reserved", cutoff.Add(-time.Hour), false},
		{"resource-underscore", "selling_points:resource", "sellingXpoints:resource", "token", "reserved", cutoff.Add(-time.Hour), false},
		{"leading-prefix", "other:selling_points:prefix", "selling_points:prefix", "token", "reserved", cutoff.Add(-time.Hour), false},
		{"other-resource", "selling_points:other", "other:request", "token", "reserved", cutoff.Add(-time.Hour), false},
		{"missing-colon", "selling_points-other", "selling_points-other", "token", "reserved", cutoff.Add(-time.Hour), false},
	}
	wanted := make(map[string]bool)
	for _, tc := range cases {
		row := orgModel.AIPointsReservation{
			GVA_MODEL: global.GVA_MODEL{CreatedAt: tc.created},
			OrgID:     orgID, UserID: 7, AttemptKey: tc.attempt, ResourceKey: tc.resource,
			Points: 1, Unit: tc.unit, State: tc.state,
		}
		if err := db.Create(&row).Error; err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if tc.eligible {
			wanted[tc.attempt] = true
		}
	}
	called, reported := make(map[string]int), make(map[string]int)
	err := recoverExpiredSellingPoints(t.Context(), now, func(ctx context.Context, id uint, key string) error {
		called[key]++
		if id != orgID || !wanted[key] {
			t.Errorf("unexpected refund org=%d key=%q", id, key)
		}
		deadline, bounded := ctx.Deadline()
		if !bounded || time.Until(deadline) <= 0 || time.Until(deadline) > 15*time.Second {
			t.Errorf("refund context lacks an active deadline within 15 seconds: %v", deadline)
		}
		return db.WithContext(ctx).Model(&orgModel.AIPointsReservation{}).
			Where("org_id = ? AND attempt_key = ?", id, key).Update("state", "refunded").Error
	}, func(row orgModel.AIPointsReservation, err error) {
		reported[row.AttemptKey]++
		if err != nil {
			t.Errorf("report error: %v", err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(called) != len(wanted) || len(reported) != len(wanted) {
		t.Fatalf("called=%v reported=%v wanted=%v", called, reported, wanted)
	}
	for key := range wanted {
		if called[key] != 1 || reported[key] != 1 {
			t.Errorf("key=%q calls=%d reports=%d", key, called[key], reported[key])
		}
	}
}

func TestSellingPointsRecoveryBatchLimitContinuesByLastAttemptAndID(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	rows := seedExpiredSellingPoints(t, db, orgID, now, 101)
	// The most recently attempted first ID follows older attempts; ties use IDs.
	if err := db.Model(&rows[0]).Update("updated_at", now.Add(-16*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	ids := make([]uint, 0, len(rows))
	report := func(row orgModel.AIPointsReservation, err error) {
		if err != nil {
			t.Errorf("refund %d: %v", row.ID, err)
		}
		ids = append(ids, row.ID)
	}
	if err := recoverExpiredSellingPoints(t.Context(), now, orgService.RefundAIPoints, report); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 100 {
		t.Fatalf("first batch=%d, want 100", len(ids))
	}
	for i, id := range ids {
		if id != rows[i+1].ID {
			t.Fatalf("refund order[%d]=%d, want %d", i, id, rows[i+1].ID)
		}
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 999, 1)
	if err := recoverExpiredSellingPoints(t.Context(), now, orgService.RefundAIPoints, report); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 101 || ids[100] != rows[0].ID {
		t.Fatalf("next batch did not recover remaining reservation: %v", ids)
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 1000, 0)
}

func TestSellingPointsRecoveryPersistentFailuresDoNotStarveLaterRefunds(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	rows := seedExpiredSellingPoints(t, db, orgID, now, 101)
	failure := errors.New("persistent refund failure")
	called := make([]string, 0, 100)
	reports := 0
	refund := func(ctx context.Context, id uint, key string) error {
		called = append(called, key)
		if key != rows[100].AttemptKey {
			return failure
		}
		return orgService.RefundAIPoints(ctx, id, key)
	}
	report := func(row orgModel.AIPointsReservation, err error) {
		reports++
		if row.AttemptKey == rows[100].AttemptKey {
			if err != nil || row.State != "refunded" {
				t.Errorf("later reservation was not refunded: state=%s err=%v", row.State, err)
			}
		} else if !errors.Is(err, failure) {
			t.Errorf("persistent refund failure missing from report: %v", err)
		}
	}
	if err := recoverExpiredSellingPoints(t.Context(), now, refund, report); !errors.Is(err, failure) {
		t.Fatalf("first batch error=%v, want refund failure", err)
	}
	if len(called) != 100 || reports != 100 {
		t.Fatalf("first batch calls/reports=%d/%d, want 100/100", len(called), reports)
	}
	for i, key := range called {
		if key != rows[i].AttemptKey {
			t.Fatalf("first batch call[%d]=%s, want %s", i, key, rows[i].AttemptKey)
		}
	}
	var failedRows []orgModel.AIPointsReservation
	if err := db.Where("id <> ?", rows[100].ID).Find(&failedRows).Error; err != nil {
		t.Fatal(err)
	}
	for _, row := range failedRows {
		if row.State != "reserved" || !row.UpdatedAt.Equal(now) {
			t.Fatalf("failed reservation lost retry state/time: id=%d state=%s updated=%v", row.ID, row.State, row.UpdatedAt)
		}
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 899, 101)
	called, reports = called[:0], 0
	if err := recoverExpiredSellingPoints(t.Context(), now.Add(5*time.Minute), refund, report); !errors.Is(err, failure) {
		t.Fatalf("second batch error=%v, want remaining refund failures", err)
	}
	if len(called) != 100 || reports != 100 || called[0] != rows[100].AttemptKey {
		t.Fatalf("later reservation starved: calls=%v reports=%d", called, reports)
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 900, 100)
}

func TestSellingPointsRecoveryRetainsRefundErrorWhenRetryTimestampFails(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	rows := seedExpiredSellingPoints(t, db, orgID, now, 1)
	refundFailure := errors.New("refund unavailable")
	updateFailure := errors.New("retry timestamp unavailable")
	if err := db.Callback().Update().Before("gorm:update").Register("test:recovery_timestamp_failure", func(tx *gorm.DB) {
		if tx.Statement.Table == (orgModel.AIPointsReservation{}).TableName() {
			tx.AddError(updateFailure)
		}
	}); err != nil {
		t.Fatal(err)
	}
	var reported error
	err := recoverExpiredSellingPoints(t.Context(), now, func(context.Context, uint, string) error {
		return refundFailure
	}, func(_ orgModel.AIPointsReservation, err error) {
		reported = err
	})
	if !errors.Is(err, refundFailure) || !errors.Is(err, updateFailure) ||
		!errors.Is(reported, refundFailure) || !errors.Is(reported, updateFailure) {
		t.Fatalf("refund or retry timestamp error lost: returned=%v reported=%v", err, reported)
	}
	var row orgModel.AIPointsReservation
	if err := db.First(&row, rows[0].ID).Error; err != nil {
		t.Fatal(err)
	}
	if row.State != "reserved" || !row.UpdatedAt.Equal(rows[0].UpdatedAt) {
		t.Fatalf("failed timestamp update changed reservation: %+v", row)
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 999, 1)
}

func TestSellingPointsRecoveryReportsFailureAndContinues(t *testing.T) {
	db, orgID := sellingPointsRecoveryDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	rows := seedExpiredSellingPoints(t, db, orgID, now, 3)
	failure := errors.New("refund ledger unavailable")
	reports := make(map[string]error)
	err := recoverExpiredSellingPoints(t.Context(), now, func(ctx context.Context, id uint, key string) error {
		if key == rows[0].AttemptKey {
			return failure
		}
		return orgService.RefundAIPoints(ctx, id, key)
	}, func(row orgModel.AIPointsReservation, err error) {
		reports[row.AttemptKey] = err
	})
	if !errors.Is(err, failure) || len(reports) != 3 || !errors.Is(reports[rows[0].AttemptKey], failure) {
		t.Fatalf("failure not retained and reported: err=%v reports=%v", err, reports)
	}
	for _, row := range rows[1:] {
		if reports[row.AttemptKey] != nil {
			t.Errorf("later refund failed: %v", reports[row.AttemptKey])
		}
	}
	assertSellingPointsRecoveryBalance(t, db, orgID, 999, 1)
	var remaining []orgModel.AIPointsReservation
	if err := db.Where("state = ?", "reserved").Find(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].ID != rows[0].ID {
		t.Fatalf("failed reservation not retained for a later attempt: %+v", remaining)
	}
}

func TestSellingPointsRecoveryCancellationStopsFurtherRefunds(t *testing.T) {
	for _, cancelBeforeStart := range []bool{true, false} {
		t.Run(fmt.Sprintf("cancel_before_start_%t", cancelBeforeStart), func(t *testing.T) {
			db, orgID := sellingPointsRecoveryDB(t)
			now := time.Now().UTC().Truncate(time.Second)
			seedExpiredSellingPoints(t, db, orgID, now, 3)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if cancelBeforeStart {
				cancel()
			}
			calls, reports := 0, 0
			err := recoverExpiredSellingPoints(ctx, now, func(refundCtx context.Context, id uint, key string) error {
				calls++
				return orgService.RefundAIPoints(refundCtx, id, key)
			}, func(_ orgModel.AIPointsReservation, err error) {
				reports++
				if err != nil {
					t.Errorf("refund completed before cancellation failed: %v", err)
				}
				cancel()
			})
			want := 1
			if cancelBeforeStart {
				want = 0
			}
			if !errors.Is(err, context.Canceled) || calls != want || reports != want {
				t.Fatalf("canceled recovery: err=%v calls=%d reports=%d, want %d", err, calls, reports, want)
			}
			assertSellingPointsRecoveryBalance(t, db, orgID, 997+want, 3-want)
		})
	}
}
