package service

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func TestEnsureVideoTaskCapacityIsCompanyScopedAndAppliedAtConfirmation(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:viral-video-capacity?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		t.Fatal(err)
	}
	companyA, companyB, sourceOrg := uint(30), uint(40), uint(31)
	for index := 0; index < model.MaxInFlightTasks; index++ {
		task := minimalCapacityTask(uint(index+1), &companyA, &sourceOrg, model.TaskStatusGenerating)
		if err := db.Create(&task).Error; err != nil {
			t.Fatal(err)
		}
	}
	other := minimalCapacityTask(99, &companyB, &sourceOrg, model.TaskStatusGenerating)
	if err := db.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	if err := ensureVideoTaskCapacity(db, companyA); err == nil {
		t.Fatal("company at the in-flight limit was allowed to confirm another paid task")
	}
	if err := ensureVideoTaskCapacity(db, companyB); err != nil {
		t.Fatalf("another company was incorrectly blocked: %v", err)
	}
}

func minimalCapacityTask(id uint, companyID, sourceOrgID *uint, status string) model.Task {
	return model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: id}, OrgID: companyID, SourceOrgID: sourceOrgID, OwnerID: 1,
		Name: "capacity", Status: status, ReplacementType: model.ReplacementScene,
		SourceVideoURL: "https://example.com/source.mp4", SourceDuration: 8, SourceWidth: 720, SourceHeight: 1280,
		ReferenceImageURLs: datatypes.JSON([]byte(`[]`)), StoryboardFrameURLs: datatypes.JSON([]byte(`[]`)), Model: "test",
		GenerationMode: model.GenerationModeReferenceVideo, ModelCapability: datatypes.JSON([]byte(`{}`)), TargetDuration: 8,
		Resolution: "720p", Plan: datatypes.JSON([]byte(`{}`)), PlanVersion: model.PlanVersion, QA: datatypes.JSON([]byte(`{}`)), QueueVersion: 1,
	}
}
