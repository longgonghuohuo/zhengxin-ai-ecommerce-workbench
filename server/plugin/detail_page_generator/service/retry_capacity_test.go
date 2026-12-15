package service

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func seedRetryCapacityTask(t *testing.T, db *gorm.DB, id, company uint, status string) model.Task {
	t.Helper()
	source := company + 2
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: id}, OwnerID: 7, OrgID: &company,
		SourceOrgID: &source, Mode: model.ModeProductSet, ModuleCount: 1,
		Status: status, QueueVersion: 1, SettingsExtra: "{}"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	return task
}

func seedRetryCapacityResult(t *testing.T, db *gorm.DB, id, taskID uint) model.Result {
	t.Helper()
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: id}, TaskID: taskID,
		ModuleCode: "white_background", SlotIndex: 1, Status: model.StatusFailed,
		ErrorMessage: "original failure", Prompt: "test"}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSingleResultRetryHonorsCompanyCapacity(t *testing.T) {
	for _, tc := range []struct {
		name             string
		inFlightCompany  uint
		inFlightCount    int
		wantCapacityDeny bool
	}{
		{"full company", 10, model.MaxInFlightTasks, true},
		{"last available slot", 10, model.MaxInFlightTasks - 1, false},
		{"other company does not count", 20, model.MaxInFlightTasks, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := taskTestDB(t)
			seedRetryCapacityTask(t, db, 7, 10, model.StatusFailed)
			seedRetryCapacityResult(t, db, 9, 7)
			for i := 0; i < tc.inFlightCount; i++ {
				status := model.StatusQueued
				if i%2 != 0 {
					status = model.StatusProcessing
				}
				seedRetryCapacityTask(t, db, uint(20+i), tc.inFlightCompany, status)
			}
			enqueues := 0
			s := TaskService{
				requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil },
				enqueueTaskFn:     func(*model.Task) error { enqueues++; return nil },
			}
			_, err := s.RetryResult(t.Context(), 9, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10})
			var task model.Task
			var result model.Result
			if readErr := db.First(&task, 7).Error; readErr != nil {
				t.Fatal(readErr)
			}
			if readErr := db.First(&result, 9).Error; readErr != nil {
				t.Fatal(readErr)
			}
			if tc.wantCapacityDeny {
				if err == nil || !strings.Contains(err.Error(), "当前企业已有") {
					t.Fatalf("full company retry error=%v, want capacity denial", err)
				}
				if enqueues != 0 || task.Status != model.StatusFailed || task.QueueVersion != 1 ||
					result.Status != model.StatusFailed || result.ErrorMessage != "original failure" {
					t.Fatalf("capacity denial mutated work: task=%+v result=%+v enqueues=%d", task, result, enqueues)
				}
				return
			}
			if err != nil || enqueues != 1 || task.Status != model.StatusQueued || task.QueueVersion != 2 || result.Status != model.StatusQueued {
				t.Fatalf("available capacity retry: err=%v task=%+v result=%+v enqueues=%d", err, task, result, enqueues)
			}
		})
	}
}

func TestConcurrentSingleResultRetriesUseOnlyLastCompanySlot(t *testing.T) {
	db := taskTestDB(t)
	for i := 0; i < model.MaxInFlightTasks-1; i++ {
		seedRetryCapacityTask(t, db, uint(20+i), 10, model.StatusQueued)
	}
	for _, id := range []uint{7, 8} {
		seedRetryCapacityTask(t, db, id, 10, model.StatusFailed)
		seedRetryCapacityResult(t, db, id, id)
	}
	var enqueues atomic.Int32
	s := TaskService{
		requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil },
		enqueueTaskFn:     func(*model.Task) error { enqueues.Add(1); return nil },
	}
	start := make(chan struct{})
	outcomes := make(chan error, 2)
	for _, id := range []uint{7, 8} {
		go func() {
			<-start
			_, err := s.RetryResult(t.Context(), id, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10})
			outcomes <- err
		}()
	}
	close(start)
	allowed, denied := 0, 0
	for range 2 {
		err := <-outcomes
		switch {
		case err == nil:
			allowed++
		case strings.Contains(err.Error(), "当前企业已有"):
			denied++
		default:
			t.Errorf("unexpected retry error: %v", err)
		}
	}
	var inFlight int64
	if err := db.Model(&model.Task{}).Where("org_id = ? AND status IN ?", 10, []string{model.StatusQueued, model.StatusProcessing}).Count(&inFlight).Error; err != nil {
		t.Fatal(err)
	}
	if allowed != 1 || denied != 1 || enqueues.Load() != 1 || inFlight != model.MaxInFlightTasks {
		t.Fatalf("last slot was oversubscribed: allowed=%d denied=%d enqueues=%d inFlight=%d", allowed, denied, enqueues.Load(), inFlight)
	}
}

func TestSingleResultRetryLocksParentBeforeResult(t *testing.T) {
	db := taskTestDB(t)
	task := seedRetryCapacityTask(t, db, 7, 10, model.StatusFailed)
	result := seedRetryCapacityResult(t, db, 9, 7)
	lockedTables := make([]string, 0, 2)
	if err := db.Callback().Query().Before("gorm:query").Register("test:retry_lock_order", func(tx *gorm.DB) {
		if locking, ok := tx.Statement.Clauses["FOR"].Expression.(clause.Locking); ok && locking.Strength == "UPDATE" {
			lockedTables = append(lockedTables, tx.Statement.Table)
		}
	}); err != nil {
		t.Fatal(err)
	}
	s := TaskService{
		requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return nil },
		enqueueTaskFn:     func(*model.Task) error { return nil },
	}
	if _, err := s.RetryResult(t.Context(), 9, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}); err != nil {
		t.Fatal(err)
	}
	if len(lockedTables) != 2 || lockedTables[0] != task.TableName() || lockedTables[1] != result.TableName() {
		t.Fatalf("row lock order=%v, want parent task then result to match whole-task retry", lockedTables)
	}
}
