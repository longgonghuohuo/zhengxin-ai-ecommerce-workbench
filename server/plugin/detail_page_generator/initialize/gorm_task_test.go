package initialize

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
)

func TestTaskSettingsRemainValidJSONOnCreate(t *testing.T) {
	db := migrationTestDB(t)
	if err := migrateTables(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	company, source := uint(10), uint(12)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: 71}, OrgID: &company, SourceOrgID: &source, OwnerID: 7, Mode: model.ModeProductSet, ProductCount: 1, ModuleCount: 3, Status: model.StatusQueued, QueueVersion: 1}
	if err := db.Create(&task).Error; err != nil {
		t.Fatalf("create task with default settings: %v", err)
	}
	var got model.Task
	if err := db.First(&got, 71).Error; err != nil {
		t.Fatal(err)
	}
	if !json.Valid([]byte(got.SettingsExtra)) {
		t.Fatalf("settingsExtra is invalid JSON: %q", got.SettingsExtra)
	}
}
