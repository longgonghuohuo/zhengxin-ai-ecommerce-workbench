package service

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// This test only reads an explicit test DSN. All tables live in a new schema,
// and pgx sets the search path on every pooled connection (not only one session).
func reservationPostgresDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("NUWA_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("NUWA_TEST_POSTGRES_DSN is not configured")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse PostgreSQL test DSN failed (%T)", err)
	}
	bootstrap := stdlib.OpenDB(*config)
	t.Cleanup(func() {
		if err := bootstrap.Close(); err != nil {
			t.Error(err)
		}
	})
	schema := fmt.Sprintf("nuwa_reservation_test_%d", time.Now().UnixNano())
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := bootstrap.ExecContext(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		t.Fatalf("create isolated PostgreSQL test schema failed (%T)", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		if _, err := bootstrap.ExecContext(cleanupCtx, `DROP SCHEMA "`+schema+`" CASCADE`); err != nil {
			t.Errorf("drop test schema %s failed: %v", schema, err)
		}
	})
	config.RuntimeParams["search_path"] = schema
	pool := stdlib.OpenDB(*config)
	pool.SetMaxOpenConns(6)
	pool.SetMaxIdleConns(6)
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open isolated PostgreSQL test database failed (%T)", err)
	}
	if err := db.WithContext(ctx).AutoMigrate(&model.Organizational{}, &model.MemberPoints{}, &model.PointTransaction{}, &model.AIPointsReservation{}); err != nil {
		t.Fatal(err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	return db
}

func runConcurrentReservations(t *testing.T, calls ...func() error) []error {
	t.Helper()
	start := make(chan struct{})
	var ready, finished sync.WaitGroup
	ready.Add(len(calls))
	finished.Add(len(calls))
	errors := make([]error, len(calls))
	for index, call := range calls {
		go func(index int, call func() error) {
			defer finished.Done()
			ready.Done()
			<-start
			errors[index] = call()
		}(index, call)
	}
	ready.Wait()
	close(start)
	finished.Wait()
	return errors
}

func TestAIReservationPostgresConcurrentBalanceAndRefund(t *testing.T) {
	db := reservationPostgresDB(t)
	typeCode := 1
	company := model.Organizational{Type: &typeCode, PointsBalance: 15}
	if err := db.Create(&company).Error; err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	results := runConcurrentReservations(t,
		func() error { return ReserveAIPoints(ctx, company.ID, 7, "result:1", "result:1:v1", "test-image", 10) },
		func() error { return ReserveAIPoints(ctx, company.ID, 7, "result:2", "result:2:v1", "test-image", 10) },
	)
	succeeded := 0
	for _, err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("two concurrent 10-point calls against 15 points: succeeded=%d errors=%v", succeeded, results)
	}
	assertReservationBalance(t, db, company.ID, 5)
	var reservation model.AIPointsReservation
	if err := db.Where("org_id = ?", company.ID).First(&reservation).Error; err != nil {
		t.Fatal(err)
	}
	var member model.MemberPoints
	if err := db.Where("org_node_id = ? AND user_id = ?", company.ID, 7).First(&member).Error; err != nil {
		t.Fatal(err)
	}
	if member.PointsUsed != 10 {
		t.Fatalf("reserved member usage=%d, want 10", member.PointsUsed)
	}
	for _, err := range runConcurrentReservations(t,
		func() error { return RefundAIPoints(ctx, company.ID, reservation.AttemptKey) },
		func() error { return RefundAIPoints(ctx, company.ID, reservation.AttemptKey) },
	) {
		if err != nil {
			t.Fatal(err)
		}
	}
	assertReservationBalance(t, db, company.ID, 15)
	if err := db.Where("org_node_id = ? AND user_id = ?", company.ID, 7).First(&member).Error; err != nil {
		t.Fatal(err)
	}
	if member.PointsUsed != 0 {
		t.Fatalf("refunded member usage=%d, want 0", member.PointsUsed)
	}
	var ledgerCount int64
	if err := db.Model(&model.PointTransaction{}).Where("org_node_id = ?", company.ID).Count(&ledgerCount).Error; err != nil {
		t.Fatal(err)
	}
	if ledgerCount != 2 {
		t.Fatalf("expected exactly one debit and one refund, got %d rows", ledgerCount)
	}
}

func TestAIReservationPostgresSameResourceHasSingleWinner(t *testing.T) {
	db := reservationPostgresDB(t)
	typeCode := 1
	company := model.Organizational{Type: &typeCode, PointsBalance: 100}
	if err := db.Create(&company).Error; err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	results := runConcurrentReservations(t,
		func() error { return ReserveAIPoints(ctx, company.ID, 7, "result:1", "result:1:v1", "test-image", 10) },
		func() error { return ReserveAIPoints(ctx, company.ID, 7, "result:1", "result:1:v2", "test-image", 10) },
	)
	succeeded := 0
	for _, err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("same-resource concurrent provider starts=%d errors=%v", succeeded, results)
	}
	assertReservationBalance(t, db, company.ID, 90)
	var count int64
	if err := db.Model(&model.PointTransaction{}).Where("org_node_id = ?", company.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("same-resource ledger rows=%d, want 1", count)
	}
}
