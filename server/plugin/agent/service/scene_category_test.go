package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/catalog"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"gorm.io/gorm"
)

func setupSceneCategoryTestDB(t *testing.T) (*gorm.DB, map[string]uint) {
	t.Helper()
	db := setupAgentWorkbenchTestDB(t)
	if err := db.AutoMigrate(&model.CategoryMigration{}); err != nil {
		t.Fatal(err)
	}
	manifest, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]uint)
	for _, def := range manifest.Categories {
		category := model.AgentCategory{Key: def.Key, Name: def.Name, Status: 1}
		if err := db.Create(&category).Error; err != nil {
			t.Fatal(err)
		}
		ids[def.Key] = category.ID
	}
	for key, name := range map[string]string{"ecommerce": "电商经营", "custom": "客户专属分类"} {
		category := model.AgentCategory{Key: key, Name: name, Status: 1}
		if err := db.Create(&category).Error; err != nil {
			t.Fatal(err)
		}
		ids[key] = category.ID
	}
	return db, ids
}

func TestSceneMigrationPreservesPrivateCustomAndManualEdits(t *testing.T) {
	db, ids := setupSceneCategoryTestDB(t)
	for _, item := range []struct{ name, scope, key string }{
		{"售后争议证据智能体", "organization", "ecommerce"},
		{"跨平台采购优化智能体", "private", "ecommerce"},
		{"多平台订单对账智能体", "organization", "custom"},
		{"尚未识别的新业务助手", "organization", "ecommerce"},
	} {
		insertWorkbenchAgent(t, db, item.name, 1, item.scope, ids[item.key], true, nil)
	}
	legacyID := ids["ecommerce"]
	skill := model.AgentSkill{Name: "小红书视频 Skill", Content: "private-content-canary", VisibilityScope: "organization", CategoryID: &legacyID, Status: 1}
	if err := db.Create(&skill).Error; err != nil {
		t.Fatal(err)
	}
	if err := MigrateSceneCategories(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]uint{
		"售后争议证据智能体":  ids["sales-service"],
		"跨平台采购优化智能体": legacyID,
		"多平台订单对账智能体": ids["custom"],
		"尚未识别的新业务助手": 0,
	} {
		var row struct {
			CategoryID      *uint
			VisibilityScope string
		}
		if err := db.Table("agents").Where("name = ?", name).First(&row).Error; err != nil {
			t.Fatal(err)
		}
		if want == 0 && row.CategoryID != nil || want != 0 && (row.CategoryID == nil || *row.CategoryID != want) {
			t.Errorf("%s category = %v, want %d", name, row.CategoryID, want)
		}
		if name == "跨平台采购优化智能体" && row.VisibilityScope != "private" {
			t.Fatal("private scope changed")
		}
	}
	var saved model.AgentSkill
	if err := db.First(&saved, skill.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.CategoryID == nil || *saved.CategoryID != ids["video-content"] || saved.Content != skill.Content {
		t.Fatalf("skill category/content mismatch: %v", saved.CategoryID)
	}
	var marker model.CategoryMigration
	if err := db.First(&marker).Error; err != nil {
		t.Fatal(err)
	}
	var snapshot sceneCategorySnapshot
	if err := json.Unmarshal([]byte(marker.Snapshot), &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Changes) != 3 || snapshot.Pending != 1 || strings.Contains(marker.Snapshot, "private-content-canary") {
		t.Fatalf("unexpected audit: changes=%d pending=%d", len(snapshot.Changes), snapshot.Pending)
	}
	// A later human edit must survive another application start.
	if err := db.Model(&saved).Update("category_id", ids["custom"]).Error; err != nil {
		t.Fatal(err)
	}
	if err := MigrateSceneCategories(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&saved, skill.ID).Error; err != nil {
		t.Fatal(err)
	}
	if *saved.CategoryID != ids["custom"] {
		t.Fatal("restart overwrote manual classification")
	}
	var legacy model.AgentCategory
	if err := db.First(&legacy, legacyID).Error; err != nil {
		t.Fatal(err)
	}
	if legacy.Status != 1 {
		t.Fatal("legacy category referenced by private entry was disabled")
	}
}

func TestSceneMigrationRenamesAndRetiresOnlyEmptyLegacyCategories(t *testing.T) {
	db, ids := setupSceneCategoryTestDB(t)
	if err := db.Model(&model.AgentCategory{}).Where("id = ?", ids["image-design"]).Update("name", "作图设计").Error; err != nil {
		t.Fatal(err)
	}
	if err := MigrateSceneCategories(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]struct {
		name   string
		status int
	}{
		"image-design": {"图片与视觉设计", 1},
		"ecommerce":    {"电商经营", 0},
		"custom":       {"客户专属分类", 1},
	} {
		var category model.AgentCategory
		if err := db.First(&category, ids[key]).Error; err != nil {
			t.Fatal(err)
		}
		if category.Name != want.name || category.Status != want.status {
			t.Errorf("%s = %s/%d, want %s/%d", key, category.Name, category.Status, want.name, want.status)
		}
	}
}

func TestSceneMigrationRollsBackOnReadFailure(t *testing.T) {
	db, ids := setupSceneCategoryTestDB(t)
	insertWorkbenchAgent(t, db, "售后争议证据智能体", 1, "organization", ids["ecommerce"], true, nil)
	if err := db.Migrator().DropTable(&model.AgentSkill{}); err != nil {
		t.Fatal(err)
	}
	if err := MigrateSceneCategories(context.Background(), db); err == nil {
		t.Fatal("missing skill table should fail migration")
	}
	var row struct{ CategoryID uint }
	if err := db.Table("agents").First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.CategoryID != ids["ecommerce"] {
		t.Fatal("agent mutation was not rolled back")
	}
	var count int64
	if err := db.Model(&model.CategoryMigration{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("failed migration must not leave a success marker")
	}
}

func TestResolveSceneCategoryUsesEnabledReviewedCategory(t *testing.T) {
	db, ids := setupSceneCategoryTestDB(t)
	id, err := ResolveSceneCategory(context.Background(), "小红书视频 Skill")
	if err != nil || id == nil || *id != ids["video-content"] {
		t.Fatalf("resolve = %v, %v", id, err)
	}
	if err := db.Model(&model.AgentCategory{}).Where("id = ?", *id).Update("status", 0).Error; err != nil {
		t.Fatal(err)
	}
	id, err = ResolveSceneCategory(context.Background(), "小红书视频 Skill")
	if err != nil || id != nil {
		t.Fatalf("disabled category should not be assigned: %v, %v", id, err)
	}
	id, err = ResolveSceneCategory(context.Background(), "未知内容")
	if err != nil || id != nil {
		t.Fatalf("unknown name should stay unassigned: %v, %v", id, err)
	}
}

func TestAutomaticCategoryDoesNotGrantManualCategoryPermission(t *testing.T) {
	_, ids := setupSceneCategoryTestDB(t)
	requested := ids["custom"]
	id, err := resolveAgentCreateCategory(context.Background(), "售后争议证据智能体", "organization", &requested, false)
	if err != nil || id == nil || *id != ids["sales-service"] {
		t.Fatalf("system default = %v, %v", id, err)
	}
	id, err = resolveAgentCreateCategory(context.Background(), "未知内容", "organization", &requested, false)
	if err != nil || id != nil {
		t.Fatal("untrusted category bypassed permission")
	}
	id, err = resolveAgentCreateCategory(context.Background(), "售后争议证据智能体", "private", nil, false)
	if err != nil || id != nil {
		t.Fatal("private create acquired a shared default")
	}
	id, err = resolveAgentCreateCategory(context.Background(), "售后争议证据智能体", "organization", &requested, true)
	if err != nil || id == nil || *id != requested {
		t.Fatal("explicit admin choice was overwritten")
	}
}
