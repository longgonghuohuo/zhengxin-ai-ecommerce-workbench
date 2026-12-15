package service

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func TestTaskReadIsCompanyScopedAndDeleteIsOwnerScoped(t *testing.T) {
	previousDB := global.GVA_DB
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		t.Fatal(err)
	}
	companyID, sourceOrgID := uint(10), uint(11)
	task := model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: 1},
		OrgID:     &companyID, SourceOrgID: &sourceOrgID, OwnerID: 1,
		Name: "tenant test", Status: model.TaskStatusAwaitingConfirmation,
		ReplacementType: model.ReplacementScene, SourceVideoURL: "https://example.com/source.mp4",
		SourceDuration: 10, SourceWidth: 720, SourceHeight: 1280,
		ReferenceImageURLs: datatypes.JSON([]byte(`["https://example.com/ref.png"]`)),
		Model:              "seedance-2", Resolution: "720p", Plan: datatypes.JSON([]byte(`{}`)),
		PlanVersion: model.PlanVersion, QA: datatypes.JSON([]byte(`{}`)), QueueVersion: 1,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}

	service := &TaskService{}
	if _, err := service.GetTaskDetail(context.Background(), task.ID, Actor{UserID: 2, SourceOrgID: 20, CompanyID: 20}); err == nil {
		t.Fatal("other company unexpectedly read task")
	}
	if _, err := service.GetTaskDetail(context.Background(), task.ID, Actor{UserID: 2, SourceOrgID: 12, CompanyID: 10}); err != nil {
		t.Fatalf("same company member should read task: %v", err)
	}
	if err := service.DeleteTask(context.Background(), task.ID, Actor{UserID: 2, SourceOrgID: 12, CompanyID: 10}); err == nil {
		t.Fatal("non-owner unexpectedly deleted task")
	}
	if err := service.DeleteTask(context.Background(), task.ID, Actor{UserID: 1, SourceOrgID: 11, CompanyID: 10}); err != nil {
		t.Fatalf("owner failed to delete terminal task: %v", err)
	}
}

func TestRetryTaskWithGeneratedVideoDoesNotCreateAnotherPaidGeneration(t *testing.T) {
	previousEnqueue := enqueueFinalizeForRetry
	enqueueFinalizeForRetry = func(*model.Task) error { return nil }
	t.Cleanup(func() { enqueueFinalizeForRetry = previousEnqueue })
	previousDB := global.GVA_DB
	db, err := gorm.Open(sqlite.Open("file:viral-video-finalize-retry?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		t.Fatal(err)
	}
	companyID, sourceOrgID := uint(10), uint(11)
	task := model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: 2},
		OrgID:     &companyID, SourceOrgID: &sourceOrgID, OwnerID: 1,
		Name: "finalization failed", Status: model.TaskStatusFailed,
		ReplacementType: model.ReplacementScene, SourceVideoURL: "https://example.com/source.mp4",
		SourceDuration: 8, SourceWidth: 720, SourceHeight: 1280,
		ReferenceImageURLs:  datatypes.JSON([]byte(`["https://example.com/ref.png"]`)),
		StoryboardFrameURLs: datatypes.JSON([]byte(`[]`)),
		Model:               "seedance-2", GenerationMode: model.GenerationModeReferenceVideo,
		ModelCapability: datatypes.JSON([]byte(`{}`)), TargetDuration: 8, Resolution: "720p",
		Plan: datatypes.JSON([]byte(`{"stages":[]}`)), PlanVersion: model.PlanVersion,
		QA: datatypes.JSON([]byte(`{}`)), QueueVersion: 1,
		GeneratedVideoURL: "https://example.com/generated.mp4",
		ErrorMessage:      "ffmpeg failed",
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}

	retried, err := (&TaskService{}).RetryTask(context.Background(), task.ID, Actor{
		UserID: 1, SourceOrgID: sourceOrgID, CompanyID: companyID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if retried.Status != model.TaskStatusFinalizing {
		t.Fatalf("RetryTask() status = %q, want %q so the existing paid output is reused", retried.Status, model.TaskStatusFinalizing)
	}
	if retried.GeneratedVideoURL != task.GeneratedVideoURL {
		t.Fatalf("RetryTask() cleared generated video URL %q", retried.GeneratedVideoURL)
	}
}

func TestRetryTaskWithExistingChildResumesMonitoringInsteadOfCreatingAnotherPaidGeneration(t *testing.T) {
	previousEnqueue := enqueueMonitorForRetry
	enqueueMonitorForRetry = func(*model.Task, int, time.Duration) error { return nil }
	t.Cleanup(func() { enqueueMonitorForRetry = previousEnqueue })
	previousDB := global.GVA_DB
	db, err := gorm.Open(sqlite.Open("file:viral-video-monitor-retry?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		t.Fatal(err)
	}
	companyID, sourceOrgID, childID := uint(20), uint(21), uint(99)
	task := model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: 3},
		OrgID:     &companyID, SourceOrgID: &sourceOrgID, OwnerID: 2,
		Name: "monitor enqueue failed", Status: model.TaskStatusFailed,
		ReplacementType: model.ReplacementScene, SourceVideoURL: "https://example.com/source.mp4",
		SourceDuration: 8, SourceWidth: 720, SourceHeight: 1280,
		ReferenceImageURLs:  datatypes.JSON([]byte(`["https://example.com/ref.png"]`)),
		StoryboardFrameURLs: datatypes.JSON([]byte(`[]`)),
		Model:               "seedance-2", GenerationMode: model.GenerationModeReferenceVideo,
		ModelCapability: datatypes.JSON([]byte(`{}`)), TargetDuration: 8, Resolution: "720p",
		Plan: datatypes.JSON([]byte(`{"stages":[{"key":"generation","status":"failed"}]}`)), PlanVersion: model.PlanVersion,
		QA: datatypes.JSON([]byte(`{}`)), QueueVersion: 1, AiVideoID: &childID,
		ErrorMessage: "视频任务监控入队失败: redis unavailable",
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}

	retried, err := (&TaskService{}).RetryTask(context.Background(), task.ID, Actor{
		UserID: 2, SourceOrgID: sourceOrgID, CompanyID: companyID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if retried.Status != model.TaskStatusGenerating {
		t.Fatalf("RetryTask() status = %q, want %q", retried.Status, model.TaskStatusGenerating)
	}
	if retried.AiVideoID == nil || *retried.AiVideoID != childID {
		t.Fatalf("RetryTask() did not preserve paid child id: %#v", retried.AiVideoID)
	}
}
