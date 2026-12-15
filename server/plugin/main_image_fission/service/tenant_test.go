package service

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/request"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func TestGetTaskListIsCompanyScoped(t *testing.T) {
	db := setupTaskTestDB(t)
	for _, orgID := range []uint{10, 20} {
		sourceOrgID := orgID
		task := model.Task{
			OrgID: &orgID, SourceOrgID: &sourceOrgID, OwnerID: 1, ProductAssetID: orgID, ReferenceAssetID: orgID + 100, RulePack: "generic",
			Status: model.TaskStatusAnalysisReady, Analysis: datatypes.JSON([]byte(`{}`)),
			CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1,
		}
		if err := db.Create(&task).Error; err != nil {
			t.Fatal(err)
		}
	}
	list, total, err := Service.Task.GetTaskList(context.Background(), modelRequest.TaskSearch{}, Actor{UserID: 1, SourceOrgID: 10, CompanyID: 10})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].OrgID == nil || *list[0].OrgID != 10 {
		t.Fatalf("tenant leak: total=%d list=%#v", total, list)
	}
}

func TestUpdatePlanBriefRecompilesPromptAndPreservesTenantBoundary(t *testing.T) {
	db := setupTaskTestDB(t)
	orgID := uint(10)
	analysis := datatypes.JSON([]byte(validAnalysisJSON()))
	task := model.Task{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 7, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusPlansReady, Analysis: analysis, CopyOptions: datatypes.JSON(`{}`), PromptVersion: model.PromptVersion, QueueVersion: 1}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.Plan{OrgID: &orgID, TaskID: task.ID, Position: 1, NewFormula: "S1×P1×N1", Title: "old", ImagePrompt: "old", TextBlocks: datatypes.JSON(`[]`), Validation: datatypes.JSON(`[]`), PromptEditVersion: 2, Status: model.PlanStatusSucceeded, QueueVersion: 1}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	req := modelRequest.UpdatePlanBriefRequest{PlanID: plan.ID, SceneDesc: "绿色石材台面。", SubjectDesc: "双支商品前后错落。", Composition: "1:1方图，视线落在包装。", Atmosphere: "柔和侧光。", TextBlocks: []modelRequest.PlanTextBlock{{Role: "title", Content: "清爽洁面", Zone: "顶部"}}}
	updated, err := Service.Task.UpdatePlanBrief(context.Background(), req, Actor{UserID: 7, CompanyID: orgID, SourceOrgID: orgID})
	if err != nil {
		t.Fatal(err)
	}
	if updated.PromptEditVersion != 3 || !updated.PromptDirty || updated.TextOverlay != "标题：清爽洁面" || !strings.Contains(updated.ImagePrompt, "【画面】绿色石材台面") {
		t.Fatalf("updated plan=%+v", updated)
	}
	if _, err := Service.Task.UpdatePlanBrief(context.Background(), req, Actor{UserID: 7, CompanyID: 20, SourceOrgID: 20}); err == nil {
		t.Fatal("cross-tenant brief update succeeded")
	}
}

func TestClaimTaskStageIgnoresStaleQueueVersion(t *testing.T) {
	db := setupTaskTestDB(t)
	orgID := uint(10)
	task := model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: 101},
		OrgID:     &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic",
		Status: model.TaskStatusAnalysisQueued, Analysis: datatypes.JSON([]byte(`{}`)),
		CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 2,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	_, done, err := claimTaskStage(context.Background(), task.ID, 1, model.TaskStatusAnalysisQueued, model.TaskStatusAnalyzing)
	if err != nil || !done {
		t.Fatalf("stale task was not ignored: done=%v err=%v", done, err)
	}
	var stored model.Task
	if err := db.First(&stored, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Status != model.TaskStatusAnalysisQueued {
		t.Fatalf("stale task changed status to %s", stored.Status)
	}
}

func TestClaimPlanningTaskPreventsConcurrentSecondClaim(t *testing.T) {
	db := setupTaskTestDB(t)
	orgID := uint(10)
	now := time.Now()
	task := model.Task{
		GVA_MODEL: global.GVA_MODEL{ID: 102},
		OrgID:     &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic",
		Status: model.TaskStatusPlanning, Analysis: datatypes.JSON([]byte(`{}`)), StartedAt: &now,
		CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 3,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	_, done, err := claimTaskStage(context.Background(), task.ID, 3, model.TaskStatusPlanning, model.TaskStatusPlanning)
	if err != nil || !done {
		t.Fatalf("concurrent planning claim was not ignored: done=%v err=%v", done, err)
	}
}

func TestStartupMarksClaimedExternalModelTasksAmbiguous(t *testing.T) {
	db := setupTaskTestDB(t)
	orgID := uint(10)
	now := time.Now()
	stale := now.Add(-externalRecoveryStaleAfter - time.Minute)
	tasks := []model.Task{
		{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusAnalyzing, StartedAt: &stale, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1},
		{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusPlanning, StartedAt: &stale, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1},
		{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusAnalysisQueued, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1},
		{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusPlanning, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1},
		{OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusAnalyzing, StartedAt: &now, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1},
	}
	if err := db.Create(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	if err := markInterruptedExternalModelTasks(now); err != nil {
		t.Fatal(err)
	}
	var stored []model.Task
	if err := db.Order("id ASC").Find(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored[0].Status != model.TaskStatusFailed || stored[1].Status != model.TaskStatusFailed {
		t.Fatalf("claimed tasks not failed: %s %s", stored[0].Status, stored[1].Status)
	}
	if stored[2].Status != model.TaskStatusAnalysisQueued || stored[3].Status != model.TaskStatusPlanning || stored[3].StartedAt != nil {
		t.Fatalf("unclaimed tasks changed: %s %s", stored[2].Status, stored[3].Status)
	}
	if stored[4].Status != model.TaskStatusAnalyzing {
		t.Fatalf("fresh task from another instance changed: %s", stored[4].Status)
	}
}

func TestStartupReconcilesEveryGeneratingParent(t *testing.T) {
	db := setupTaskTestDB(t)
	orgID := uint(10)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: 201}, OrgID: &orgID, SourceOrgID: &orgID, OwnerID: 1, ProductAssetID: 1, ReferenceAssetID: 2, RulePack: "generic", Status: model.TaskStatusGenerating, Analysis: datatypes.JSON([]byte(`{}`)), CopyOptions: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	plan := model.Plan{GVA_MODEL: global.GVA_MODEL{ID: 301}, OrgID: &orgID, TaskID: task.ID, Position: 1, NewFormula: "x", Title: "x", ImagePrompt: "x", Validation: datatypes.JSON([]byte(`[]`)), Status: model.PlanStatusFailed, QueueVersion: 1}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatal(err)
	}
	if err := reconcileGeneratingTasks(); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&task, task.ID).Error; err != nil {
		t.Fatal(err)
	}
	if task.Status != model.TaskStatusPlansReady {
		t.Fatalf("generating parent status=%s, want %s", task.Status, model.TaskStatusPlansReady)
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
	if err := db.AutoMigrate(&model.Task{}, &model.Plan{}); err != nil {
		t.Fatal(err)
	}
	return db
}
