package service

import (
	"context"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/datatypes"
	"testing"
)

func TestRetryFailedAnalysisCanExplicitlyChangeModel(t *testing.T) {
	db := setupTaskTestDB(t)
	if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}); err != nil {
		t.Fatal(err)
	}
	yes := true
	p := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "Test", Type: "muskloveai", BaseUrl: "https://example.com/v1", ApiKey: "test", Status: &yes}
	if err := db.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	m := mm.Model{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "claude-opus-4-8", ProviderId: 1, ModelType: "llm", Status: &yes, Vision: &yes}
	if err := db.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	org, old := uint(10), uint(73)
	task := model.Task{OrgID: &org, SourceOrgID: &org, OwnerID: 1, ProductAssetID: 140, ReferenceAssetID: 141, RulePack: "generic", Status: model.TaskStatusFailed, VisionModelID: &old, VisionModelName: "gpt-5.6-sol", Analysis: datatypes.JSON(`{}`), CopyOptions: datatypes.JSON(`{}`), QueueVersion: 2}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	got, stage, err := prepareTaskRetry(context.Background(), task.ID, Actor{UserID: 1, CompanyID: org, SourceOrgID: org}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.VisionModelID == nil || *got.VisionModelID != 2 || got.VisionModelName != m.Name {
		t.Fatalf("retry still uses failed model: id=%v name=%s", got.VisionModelID, got.VisionModelName)
	}
	if got.QueueVersion != 3 || got.Status != model.TaskStatusAnalysisQueued || stage != AnalyzeTaskType || got.ReferenceAssetID != 141 {
		t.Fatalf("retry lost stage or source: %+v / %s", got, stage)
	}
}

func TestRetryModelChangeGuardsAndPreservesStage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		actor     Actor
		status    string
		selected  uint
		analysis  string
		count     int
		wantErr   bool
		wantStage string
	}{
		{"other company", Actor{UserID: 1, CompanyID: 20, SourceOrgID: 20}, model.TaskStatusFailed, 2, "{}", 0, true, ""},
		{"other owner", Actor{UserID: 2, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusFailed, 2, "{}", 0, true, ""},
		{"not failed", Actor{UserID: 1, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusAnalyzing, 2, "{}", 0, true, ""},
		{"unknown model", Actor{UserID: 1, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusFailed, 999, "{}", 0, true, ""},
		{"invalid model family", Actor{UserID: 1, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusFailed, 2, "{}", 0, true, ""},
		{"retain original", Actor{UserID: 1, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusFailed, 0, "{}", 0, false, AnalyzeTaskType},
		{"retain planning", Actor{UserID: 1, CompanyID: 10, SourceOrgID: 10}, model.TaskStatusFailed, 0, `{"formula":"S1×P1×N1"}`, 3, false, PlanTaskType},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTaskTestDB(t)
			if err := db.AutoMigrate(&mm.Model{}, &mm.ModelProvider{}); err != nil {
				t.Fatal(err)
			}
			yes := true
			provider := mm.ModelProvider{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "test", Type: "muskloveai", BaseUrl: "https://example.com/v1", ApiKey: "test", Status: &yes}
			if err := db.Create(&provider).Error; err != nil {
				t.Fatal(err)
			}
			invalid := mm.Model{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "gpt-image-2.5-sunburst", ProviderId: 1, ModelType: "image", Status: &yes, Vision: &yes}
			if err := db.Create(&invalid).Error; err != nil {
				t.Fatal(err)
			}
			org, old := uint(10), uint(73)
			task := model.Task{OrgID: &org, SourceOrgID: &org, OwnerID: 1, ProductAssetID: 140, ReferenceAssetID: 141, RulePack: "generic", Status: tc.status, VisionModelID: &old, VisionModelName: "gpt-5.6-sol", Analysis: datatypes.JSON(tc.analysis), CopyOptions: datatypes.JSON(`{}`), QueueVersion: 2, PlanCount: tc.count}
			if err := db.Create(&task).Error; err != nil {
				t.Fatal(err)
			}
			got, stage, err := prepareTaskRetry(context.Background(), task.ID, tc.actor, tc.selected)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			var stored model.Task
			if err := db.First(&stored, task.ID).Error; err != nil {
				t.Fatal(err)
			}
			if tc.wantErr {
				if stored.Status != tc.status || stored.QueueVersion != 2 || *stored.VisionModelID != old {
					t.Fatal("rejected retry mutated task")
				}
			} else {
				if stage != tc.wantStage || *got.VisionModelID != old || string(got.Analysis) != tc.analysis {
					t.Fatal("original model or analysis/stage changed")
				}
				if _, _, err := prepareTaskRetry(context.Background(), task.ID, tc.actor, 0); err == nil {
					t.Fatal("duplicate retry accepted")
				}
			}
		})
	}
}
