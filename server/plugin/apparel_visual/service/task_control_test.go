package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func controlTestDB(t *testing.T) *gorm.DB {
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
	previousDB, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLog
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&model.Task{}, &model.Result{}, &model.TaskAsset{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func seedControlTask(t *testing.T, db *gorm.DB, id, owner uint, status, resultStatus string) {
	t.Helper()
	company, source := uint(10), uint(12)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OwnerID: owner, OrgID: &company, SourceOrgID: &source,
		Operation: model.OperationGarmentExtract, Status: status, OutputCount: 1, QueueVersion: 1}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: id}, TaskID: id, Slot: 1, Status: resultStatus, QueueVersion: 1}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
}

func TestApparelTaskManagementRequiresOwnerOrAdmin(t *testing.T) {
	for _, tc := range []struct {
		name    string
		actor   Actor
		allowed bool
	}{
		{"owner", Actor{UserID: 7}, true},
		{"coworker", Actor{UserID: 8}, false},
		{"company admin", Actor{UserID: 8, CompanyAdmin: true}, true},
		{"platform admin", Actor{UserID: 8, SuperAdmin: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := controlTestDB(t)
			seedControlTask(t, db, 1, 7, model.TaskStatusQueued, model.ResultStatusQueued)
			seedControlTask(t, db, 2, 7, model.TaskStatusFailed, model.ResultStatusFailed)
			actor := tc.actor
			actor.CompanyID, actor.SourceOrgID = 10, 12
			enqueued := 0
			s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil },
				enqueueResultFn: func(*model.Result, uint) error { enqueued++; return nil }}
			cancelErr := s.CancelTask(context.Background(), 1, actor)
			retryErr := s.RetryResult(context.Background(), 2, actor)
			if (cancelErr == nil) != tc.allowed || (retryErr == nil) != tc.allowed {
				t.Fatalf("allowed=%v cancel=%v retry=%v", tc.allowed, cancelErr, retryErr)
			}
			var canceled, retried model.Result
			if err := db.First(&canceled, 1).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.First(&retried, 2).Error; err != nil {
				t.Fatal(err)
			}
			if tc.allowed {
				if canceled.Status != model.ResultStatusCanceled || retried.Status != model.ResultStatusQueued || enqueued != 1 {
					t.Fatalf("owner/admin action not applied: canceled=%s retried=%s enqueued=%d", canceled.Status, retried.Status, enqueued)
				}
			} else if canceled.Status != model.ResultStatusQueued || retried.Status != model.ResultStatusFailed || enqueued != 0 {
				t.Fatal("denied coworker request changed task state or enqueued generation")
			}
			list, _, err := s.GetTaskList(context.Background(), modelRequest.ApparelTaskSearch{}, actor)
			if err != nil || len(list) != 2 {
				t.Fatalf("list task management flags: items=%d err=%v", len(list), err)
			}
			for _, item := range list {
				if item.CanManage != tc.allowed {
					t.Fatalf("list canManage=%v, want %v", item.CanManage, tc.allowed)
				}
			}
			detail, err := s.FindTask(context.Background(), 1, actor)
			if err != nil || detail.CanManage != tc.allowed {
				t.Fatalf("detail canManage=%v, want %v; err=%v", detail.CanManage, tc.allowed, err)
			}
		})
	}
}

func TestApparelRetryCannotExceedCompanyCapacity(t *testing.T) {
	db := controlTestDB(t)
	for id := uint(1); id <= model.MaxInFlightTasks; id++ {
		seedControlTask(t, db, id, 7, model.TaskStatusGenerating, model.ResultStatusProcessing)
	}
	seedControlTask(t, db, 9, 7, model.TaskStatusFailed, model.ResultStatusFailed)
	s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil },
		enqueueResultFn: func(*model.Result, uint) error { t.Fatal("capacity rejection reached queue"); return nil }}
	if err := s.RetryResult(context.Background(), 9, Actor{UserID: 7, CompanyID: 10, SourceOrgID: 12}); err == nil || !strings.Contains(err.Error(), "处理中") {
		t.Fatalf("expected company capacity rejection, got %v", err)
	}
	var result model.Result
	if err := db.First(&result, 9).Error; err != nil {
		t.Fatal(err)
	}
	if result.Status != model.ResultStatusFailed || result.QueueVersion != 1 {
		t.Fatalf("capacity rejection changed retry state: %+v", result)
	}
}

func TestWorkerDoesNotClaimBeforeGenerationCapacity(t *testing.T) {
	db := controlTestDB(t)
	seedControlTask(t, db, 1, 7, model.TaskStatusQueued, model.ResultStatusQueued)
	previousSlots := generationSlots
	generationSlots = make(chan struct{}, 1)
	generationSlots <- struct{}{}
	t.Cleanup(func() { generationSlots = previousSlots })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := db.Callback().Update().Before("gorm:update").Register("test:no_premature_claim", func(tx *gorm.DB) {
		updates, ok := tx.Statement.Dest.(map[string]any)
		if ok && tx.Statement.Table == (model.Result{}).TableName() && updates["status"] == model.ResultStatusProcessing && ctx.Err() == nil {
			t.Error("worker claimed a queued image while all generation slots were occupied")
		}
	}); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(asyncPayload{ID: 1, Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	s := TaskService{markResultFailureFn: func(resultID, taskID uint, cause error) {
		if err := recordResultFailure(resultID, cause); err != nil {
			t.Fatal(err)
		}
	}}
	if err := s.HandleResultTask(ctx, asynq.NewTask(GenerateTaskType, payload)); err == nil {
		t.Fatal("expected a generation-capacity timeout")
	}
}

func TestCanceledQueuedMessageCannotReachGeneration(t *testing.T) {
	db := controlTestDB(t)
	seedControlTask(t, db, 1, 7, model.TaskStatusQueued, model.ResultStatusQueued)
	s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error {
		t.Fatal("canceled message reached generation authorization")
		return nil
	}}
	if err := s.CancelTask(context.Background(), 1, Actor{UserID: 7, CompanyID: 10, SourceOrgID: 12}); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(asyncPayload{ID: 1, Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.HandleResultTask(context.Background(), asynq.NewTask(GenerateTaskType, payload)); err != nil {
		t.Fatalf("canceled queued message was not safely discarded: %v", err)
	}
}

func TestCanceledContextWithAvailableSlotDoesNotStrandQueuedResult(t *testing.T) {
	db := controlTestDB(t)
	s := TaskService{markResultFailureFn: func(uint, uint, error) {}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for id := uint(1); id <= 20; id++ {
		seedControlTask(t, db, id, 7, model.TaskStatusQueued, model.ResultStatusQueued)
		payload, err := json.Marshal(asyncPayload{ID: id, Version: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.HandleResultTask(ctx, asynq.NewTask(GenerateTaskType, payload)); err == nil {
			t.Fatal("expected canceled worker attempt to report failure")
		}
		var result model.Result
		if err := db.First(&result, id).Error; err != nil {
			t.Fatal(err)
		}
		if result.Status != model.ResultStatusFailed {
			t.Fatalf("canceled worker left result %d in %s", id, result.Status)
		}
	}
}
