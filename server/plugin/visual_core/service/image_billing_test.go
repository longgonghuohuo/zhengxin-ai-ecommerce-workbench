package service

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type billedOutput struct {
	ID      uint `gorm:"primaryKey"`
	AssetID uint
}

func imageBillingDB(t *testing.T) (*gorm.DB, *ImageCharge) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = oldDB, oldLog
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&orgModel.Organizational{}, &orgModel.AIPointsReservation{}, &orgModel.PointTransaction{}, &orgModel.MemberPoints{}, &billedOutput{}); err != nil {
		t.Fatal(err)
	}
	org := orgModel.Organizational{PointsBalance: 30}
	if err := db.Create(&org).Error; err != nil {
		t.Fatal(err)
	}
	if err := orgService.ReserveAIPoints(context.Background(), org.ID, 7, "result:1", "result:1:v1", "test", 10); err != nil {
		t.Fatal(err)
	}
	return db, &ImageCharge{orgID: org.ID, attemptKey: "result:1:v1"}
}

func TestImageSuccessSurvivesWorkerDeadlineWithoutRefund(t *testing.T) {
	db, charge := imageBillingDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := charge.SaveSuccess(ctx, func(tx *gorm.DB) error { return tx.Create(&billedOutput{ID: 1, AssetID: 99}).Error }); err != nil {
		t.Fatal(err)
	}
	charge.Release()
	var org orgModel.Organizational
	if err := db.First(&org, charge.orgID).Error; err != nil {
		t.Fatal(err)
	}
	var saved billedOutput
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	var reservation orgModel.AIPointsReservation
	if err := db.First(&reservation).Error; err != nil {
		t.Fatal(err)
	}
	if org.PointsBalance != 20 || saved.AssetID != 99 || reservation.State != "settled" {
		t.Fatalf("org=%+v output=%+v reservation=%+v", org, saved, reservation)
	}
}

func TestImageResultWriteFailureRollsBackSettlementAndRefundsOnce(t *testing.T) {
	db, charge := imageBillingDB(t)
	failure := errors.New("result storage failed")
	if err := charge.SaveSuccess(context.Background(), func(tx *gorm.DB) error {
		if err := tx.Create(&billedOutput{ID: 1, AssetID: 99}).Error; err != nil {
			return err
		}
		return failure
	}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	charge.Release()
	charge.Release()
	var org orgModel.Organizational
	if err := db.First(&org, charge.orgID).Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&billedOutput{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if org.PointsBalance != 30 || count != 0 {
		t.Fatalf("balance=%d results=%d", org.PointsBalance, count)
	}
}
