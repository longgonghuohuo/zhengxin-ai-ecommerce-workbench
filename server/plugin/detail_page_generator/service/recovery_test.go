package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func taskTestDB(t *testing.T) *gorm.DB {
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
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() { global.GVA_DB, global.GVA_LOG = oldDB, oldLog })
	if err := db.AutoMigrate(&model.Task{}, &model.Result{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestSingleResultRetryDoesNotRearmOtherFailedSlots(t *testing.T) {
	db := taskTestDB(t)
	company, source, asset := uint(10), uint(12), uint(55)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: 7}, OwnerID: 7, OrgID: &company, SourceOrgID: &source, Mode: model.ModeProductSet, ModuleCount: 3, Status: model.StatusFailed, QueueVersion: 1, SettingsExtra: "{}"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.Result{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, TaskID: 7, ModuleCode: "white_background", SlotIndex: 1, Status: model.StatusSucceeded, GeneratedAssetID: &asset, Prompt: "a"},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, TaskID: 7, ModuleCode: "white_background", SlotIndex: 2, Status: model.StatusFailed, ErrorMessage: "old failure", Prompt: "b"},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, TaskID: 7, ModuleCode: "usage_scene", SlotIndex: 1, Status: model.StatusFailed, ErrorMessage: "selected failure", Prompt: "c"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	enqueues := 0
	s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil }, enqueueTaskFn: func(task *model.Task) error {
		enqueues++
		if task.QueueVersion != 2 {
			t.Fatalf("queue version=%d", task.QueueVersion)
		}
		return nil
	}}
	if _, err := s.RetryResult(context.Background(), 3, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}); err != nil {
		t.Fatal(err)
	}
	var selected, other model.Result
	if err := db.First(&selected, 3).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&other, 2).Error; err != nil {
		t.Fatal(err)
	}
	if selected.Status != model.StatusQueued || other.Status != model.StatusFailed || other.ErrorMessage != "old failure" || enqueues != 1 {
		t.Fatalf("retry affected unrelated failed slots: selected=%+v other=%+v enqueue=%d", selected, other, enqueues)
	}
	if err := settleStructuredFailure(context.Background(), 7, errors.New("selected retry failed again")); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&other, 2).Error; err != nil {
		t.Fatal(err)
	}
	if other.Status != model.StatusFailed || other.ErrorMessage != "old failure" {
		t.Fatalf("settlement rearmed other failure: %+v", other)
	}
	var success model.Result
	if err := db.First(&success, 1).Error; err != nil {
		t.Fatal(err)
	}
	if success.Status != model.StatusSucceeded || success.GeneratedAssetID == nil || *success.GeneratedAssetID != 55 {
		t.Fatalf("successful asset changed: %+v", success)
	}
}

func TestEveryModeClaimRejectsStaleAndDuplicateMessages(t *testing.T) {
	db := taskTestDB(t)
	for index, mode := range []string{model.ModeModule, model.ModeProductSet, model.ModeReference} {
		id := uint(index + 1)
		item := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, Mode: mode, QueueVersion: 2, Status: model.StatusQueued, OrgID: &id, SourceOrgID: &id, SettingsExtra: "{}"}
		if err := db.Create(&item).Error; err != nil {
			t.Fatal(err)
		}
		if _, done, err := claimTask(context.Background(), id, 1); err != nil || !done {
			t.Fatalf("stale message accepted: done=%v err=%v", done, err)
		}
		if _, done, err := claimTask(context.Background(), id, 2); err != nil || done {
			t.Fatalf("current message rejected: done=%v err=%v", done, err)
		}
		if _, done, err := claimTask(context.Background(), id, 2); err != nil || !done {
			t.Fatalf("duplicate processing message accepted: done=%v err=%v", done, err)
		}
		if got := generationMaxRetries(mode); got != 0 {
			t.Fatalf("structured mode %s retries=%d", mode, got)
		}
	}
}

func TestLegacyReferencePayloadRequiresCurrentAsynqTaskID(t *testing.T) {
	company := uint(10)
	task := &model.Task{GVA_MODEL: global.GVA_MODEL{ID: 7}, OrgID: &company, Mode: model.ModeReference, QueueVersion: 2}
	for _, tc := range []struct {
		queueID string
		allowed bool
	}{
		{"detail-page-generator:generate:10:7:2", true},
		{"detail-page-generator:generate:10:7:1", false},
		{"detail-page-generator:generate:11:7:2", false},
		{"detail-page-generator:generate:10:8:2", false},
		{"", false},
	} {
		if got := matchesQueueVersion(task, 0, tc.queueID); got != tc.allowed {
			t.Fatalf("legacy task %q allowed=%v, want %v", tc.queueID, got, tc.allowed)
		}
	}
}

func TestParentAggregationFailurePreservesSucceededImage(t *testing.T) {
	db := taskTestDB(t)
	id, asset := uint(7), uint(55)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &id, SourceOrgID: &id, Mode: model.ModeModule, Status: model.StatusProcessing, ModuleCount: 1, SettingsExtra: "{}"}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 9}, TaskID: 7, ModuleCode: "hero", Status: model.StatusSucceeded, GeneratedAssetID: &asset, Prompt: "test"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	injected := errors.New("parent count database write failed")
	if err := db.Callback().Update().Before("gorm:update").Register("test:parent_failure", func(tx *gorm.DB) {
		if tx.Statement.Table == task.TableName() {
			tx.AddError(injected)
		}
	}); err != nil {
		t.Fatal(err)
	}
	cause := db.Model(&task).Update("result_count", gorm.Expr("result_count + 1")).Error
	if !errors.Is(cause, injected) {
		t.Fatalf("expected injected parent counter failure, got %v", cause)
	}
	if err := recordResultFailure(9, cause); err != nil {
		t.Fatal(err)
	}
	var got model.Result
	if err := db.First(&got, 9).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != model.StatusSucceeded || got.GeneratedAssetID == nil || *got.GeneratedAssetID != 55 {
		t.Fatalf("successful generation downgraded after parent failure: %+v", got)
	}
}

func TestAllSucceededRecoveryAfterCanceledWorkerKeepsSuccessAndBilling(t *testing.T) {
	db := taskTestDB(t)
	if err := db.AutoMigrate(&orgModel.AIPointsReservation{}, &orgModel.PointTransaction{}); err != nil {
		t.Fatal(err)
	}
	id, asset, debit := uint(7), uint(55), -10
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &id, SourceOrgID: &id, Mode: model.ModeModule,
		Status: model.StatusProcessing, ModuleCount: 1, SettingsExtra: "{}", QueueVersion: 4, ErrorMessage: "stale failure"}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 9}, TaskID: id, ModuleCode: "hero", Status: model.StatusSucceeded, GeneratedAssetID: &asset, Prompt: "test"}
	reservation := orgModel.AIPointsReservation{OrgID: id, UserID: id, ResourceKey: "result:9", AttemptKey: "result:9:v4", Points: 10, Unit: "image", State: "settled"}
	ledger := orgModel.PointTransaction{OrgNodeId: &id, PointsChanged: &debit}
	for _, row := range []any{&task, &result, &reservation, &ledger} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	cancelWorker()
	cause := db.WithContext(workerCtx).Model(&task).Update("result_count", 1).Error
	if !errors.Is(cause, context.Canceled) {
		t.Fatalf("expected canceled parent bookkeeping, got %v", cause)
	}
	recoveryCtx, cancelRecovery := context.WithTimeout(context.WithoutCancel(workerCtx), time.Second)
	defer cancelRecovery()
	if err := settleStructuredFailure(recoveryCtx, task.ID, cause); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&task, id).Error; err != nil {
		t.Fatal(err)
	}
	if task.Status != model.StatusSucceeded || task.ResultCount != 1 || task.ErrorMessage != "" || task.FinishedAt == nil || task.QueueVersion != 4 {
		t.Fatalf("all-success task was downgraded/requeued after worker cancellation: %+v", task)
	}
	if err := db.First(&result, 9).Error; err != nil {
		t.Fatal(err)
	}
	if result.Status != model.StatusSucceeded || result.GeneratedAssetID == nil || *result.GeneratedAssetID != asset {
		t.Fatalf("recovery changed successful image: %+v", result)
	}
	if err := db.First(&reservation, reservation.ID).Error; err != nil {
		t.Fatal(err)
	}
	var rows []orgModel.PointTransaction
	if err := db.Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if reservation.State != "settled" || reservation.Points != 10 || len(rows) != 1 || rows[0].PointsChanged == nil || *rows[0].PointsChanged != -10 {
		t.Fatalf("recovery changed settled billing: reservation=%+v ledger=%+v", reservation, rows)
	}
}

func TestIncompleteRecoveryRemainsFailedWithoutRequeue(t *testing.T) {
	for _, tc := range []struct {
		name     string
		expected int
		statuses []string
	}{
		{"unfinished slot", 2, []string{model.StatusSucceeded, model.StatusProcessing}},
		{"missing slot", 2, []string{model.StatusSucceeded}},
		{"unexpected extra slot", 1, []string{model.StatusSucceeded, model.StatusSucceeded}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := taskTestDB(t)
			id := uint(7)
			task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: &id, SourceOrgID: &id, Mode: model.ModeProductSet,
				Status: model.StatusProcessing, ModuleCount: tc.expected, SettingsExtra: "{}", QueueVersion: 4}
			if err := db.Create(&task).Error; err != nil {
				t.Fatal(err)
			}
			for index, status := range tc.statuses {
				row := model.Result{TaskID: id, ModuleCode: "white_background", SlotIndex: index + 1, Status: status, Prompt: "test"}
				if err := db.Create(&row).Error; err != nil {
					t.Fatal(err)
				}
			}
			if err := settleStructuredFailure(context.Background(), id, context.Canceled); err != nil {
				t.Fatal(err)
			}
			if err := db.First(&task, id).Error; err != nil {
				t.Fatal(err)
			}
			if task.Status != model.StatusFailed || task.QueueVersion != 4 || task.ErrorMessage == "" {
				t.Fatalf("incomplete task was declared successful or requeued: %+v", task)
			}
			var unfinished int64
			if err := db.Model(&model.Result{}).Where("task_id = ? AND status IN ?", id, []string{model.StatusQueued, model.StatusProcessing}).Count(&unfinished).Error; err != nil {
				t.Fatal(err)
			}
			if unfinished != 0 {
				t.Fatalf("recovery left %d queued/processing slots", unfinished)
			}
		})
	}
}
