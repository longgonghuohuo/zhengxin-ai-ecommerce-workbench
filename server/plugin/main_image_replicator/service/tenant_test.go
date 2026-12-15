package service

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model/request"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func TestGetTaskListIsCompanyAndOwnerScoped(t *testing.T) {
	db := setupTaskTestDB(t)
	for index, item := range []struct {
		orgID   uint
		ownerID uint
	}{{10, 1}, {20, 1}, {10, 2}} {
		sourceOrgID := item.orgID
		task := testTask(item.orgID, sourceOrgID, item.ownerID, model.TaskStatusSucceeded, 1)
		task.ID = uint(index + 1)
		if err := db.Create(&task).Error; err != nil {
			t.Fatal(err)
		}
	}
	list, total, err := Service.Task.GetTaskList(context.Background(), modelRequest.TaskSearch{}, Actor{UserID: 1, SourceOrgID: 11, CompanyID: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].OrgID == nil || *list[0].OrgID != 10 || list[0].OwnerID != 1 {
		t.Fatalf("tenant or owner leak: total=%d list=%#v", total, list)
	}
}

func TestClaimPlanTaskIgnoresStaleAndDuplicateClaims(t *testing.T) {
	db := setupTaskTestDB(t)
	task := testTask(10, 11, 1, model.TaskStatusQueued, 2)
	task.ID = 101
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	mode, _, err := claimPlanTask(context.Background(), task.ID, 1)
	if err != nil || mode != "done" {
		t.Fatalf("stale planning task was not ignored: mode=%s err=%v", mode, err)
	}
	if err := db.First(&task, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if task.Status != model.TaskStatusQueued {
		t.Fatalf("stale planning task changed status to %s", task.Status)
	}
	mode, taskAfterClaim, err := claimPlanTask(context.Background(), task.ID, 2)
	if err != nil || mode != "plan" || taskAfterClaim.StartedAt == nil {
		t.Fatalf("valid planning task was not claimed: mode=%s err=%v task=%#v", mode, err, taskAfterClaim)
	}
	mode, _, err = claimPlanTask(context.Background(), task.ID, 2)
	if err != nil || mode != "done" {
		t.Fatalf("duplicate planning claim was not ignored: mode=%s err=%v", mode, err)
	}
}

func TestClaimResultTaskIgnoresStaleAndProcessingClaims(t *testing.T) {
	db := setupTaskTestDB(t)
	task := testTask(10, 11, 1, model.TaskStatusGenerating, 1)
	task.ID = 201
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 301}, TaskID: task.ID, Slot: 1, ReferenceAssetID: 9, Status: model.ResultStatusQueued, QueueVersion: 2}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	_, _, done, err := claimResultTask(context.Background(), result.ID, 1)
	if err != nil || !done {
		t.Fatalf("stale generation task was not ignored: done=%v err=%v", done, err)
	}
	claimed, _, done, err := claimResultTask(context.Background(), result.ID, 2)
	if err != nil || done || claimed.StartedAt == nil {
		t.Fatalf("valid generation task was not claimed: done=%v err=%v result=%#v", done, err, claimed)
	}
	_, _, done, err = claimResultTask(context.Background(), result.ID, 2)
	if err != nil || !done {
		t.Fatalf("processing generation task was not ignored: done=%v err=%v", done, err)
	}
}

func TestStartupMarksInterruptedExternalCallsWithoutReplay(t *testing.T) {
	db := setupTaskTestDB(t)
	now := time.Now()
	stalePlan := now.Add(-externalRecoveryStaleAfter - time.Minute)
	planningTask := testTask(10, 11, 1, model.TaskStatusPlanning, 1)
	planningTask.ID = 401
	planningTask.StartedAt = &stalePlan
	if err := db.Create(&planningTask).Error; err != nil {
		t.Fatal(err)
	}
	planningResult := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 501}, TaskID: planningTask.ID, Slot: 1, ReferenceAssetID: 9, Status: model.ResultStatusQueued, QueueVersion: 1}
	if err := db.Create(&planningResult).Error; err != nil {
		t.Fatal(err)
	}
	staleGeneration := now.Add(-generationRecoveryStaleAfter - time.Minute)
	generatingTask := testTask(10, 11, 1, model.TaskStatusGenerating, 1)
	generatingTask.ID = 402
	if err := db.Create(&generatingTask).Error; err != nil {
		t.Fatal(err)
	}
	generatingResult := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 502}, TaskID: generatingTask.ID, Slot: 1, ReferenceAssetID: 9, Status: model.ResultStatusProcessing, QueueVersion: 1, StartedAt: &staleGeneration}
	if err := db.Create(&generatingResult).Error; err != nil {
		t.Fatal(err)
	}
	if err := markInterruptedPlanTasks(now); err != nil {
		t.Fatal(err)
	}
	taskIDs, err := markInterruptedResultTasks(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(taskIDs) != 1 || taskIDs[0] != generatingTask.ID {
		t.Fatalf("unexpected interrupted task IDs: %v", taskIDs)
	}
	if err := db.First(&planningTask, planningTask.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&planningResult, planningResult.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&generatingResult, generatingResult.ID).Error; err != nil {
		t.Fatal(err)
	}
	if planningTask.Status != model.TaskStatusFailed || planningResult.Status != model.ResultStatusFailed || generatingResult.Status != model.ResultStatusFailed {
		t.Fatalf("interrupted work was not failed: task=%s planResult=%s generated=%s", planningTask.Status, planningResult.Status, generatingResult.Status)
	}
}

func TestCapacityAndSourceAssetLimits(t *testing.T) {
	db := setupTaskTestDB(t)
	for index := 0; index < model.MaxInFlightTasks; index++ {
		task := testTask(10, 11, uint(index+1), model.TaskStatusQueued, 1)
		task.ID = uint(601 + index)
		if err := db.Create(&task).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := ensureTaskCapacity(db, 10, 0); err == nil {
		t.Fatal("expected company task capacity rejection")
	}
	asset := &mediaModel.MediaAsset{MIMEType: "image/png", FileSize: maxSourceImageBytes, ProcessingStatus: mediaModel.ProcessingStatusReady}
	if err := validateSourceAsset(asset); err != nil {
		t.Fatalf("valid source asset rejected: %v", err)
	}
	asset.FileSize++
	if err := validateSourceAsset(asset); err == nil {
		t.Fatal("oversized source asset accepted")
	}
	if err := validateTaskInputBytes(maxTaskInputBytes + 1); err == nil {
		t.Fatal("oversized total task input accepted")
	}
}

func TestAsyncPayloadRequiresQueueVersion(t *testing.T) {
	raw, err := json.Marshal(asyncPayload{ID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeAsyncPayload(asynq.NewTask(PlanTaskType, raw)); err == nil {
		t.Fatal("payload without queue version was accepted")
	}
}

func setupTaskTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	previous := global.GVA_DB
	t.Cleanup(func() { global.GVA_DB = previous })
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	if err := db.AutoMigrate(&model.Task{}, &model.Result{}, &model.TaskAsset{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func testTask(companyID, sourceOrgID, ownerID uint, status string, queueVersion int) model.Task {
	return model.Task{
		OrgID: &companyID, SourceOrgID: &sourceOrgID, OwnerID: ownerID, Status: status,
		ProductCount: 1, ReferenceCount: 1, OutputCount: model.OutputCount,
		Plan: datatypes.JSON([]byte(`{}`)), PlanVersion: model.PlanVersion, QueueVersion: queueVersion,
	}
}
