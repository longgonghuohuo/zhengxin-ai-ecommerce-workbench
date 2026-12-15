package service

import (
	"context"
	"errors"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestParentAggregationFailurePreservesSucceededImage(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	if err := db.AutoMigrate(&model.Task{}, &model.Result{}); err != nil {
		t.Fatal(err)
	}
	id, asset := uint(7), uint(55)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &id, SourceOrgID: &id, Operation: model.OperationGarmentSwap, Status: model.TaskStatusGenerating, OutputCount: 1}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 9}, TaskID: 7, Slot: 1, Status: model.ResultStatusSucceeded, GeneratedAssetID: &asset}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	injected := errors.New("parent aggregate database write failed")
	if err := db.Callback().Update().Before("gorm:update").Register("test:parent_failure", func(tx *gorm.DB) {
		if tx.Statement.Table == task.TableName() {
			tx.AddError(injected)
		}
	}); err != nil {
		t.Fatal(err)
	}
	cause := refreshTaskState(context.Background(), 7)
	if !errors.Is(cause, injected) {
		t.Fatalf("expected injected parent aggregation failure, got %v", cause)
	}
	if err := recordResultFailure(9, cause); err != nil {
		t.Fatal(err)
	}
	var got model.Result
	if err := db.First(&got, 9).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != model.ResultStatusSucceeded || got.GeneratedAssetID == nil || *got.GeneratedAssetID != 55 {
		t.Fatalf("successful generation downgraded after parent failure: %+v", got)
	}
}
