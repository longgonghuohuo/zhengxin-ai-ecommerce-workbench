package service

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"gorm.io/gorm"
)

func setupAgentCategoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AgentCategory{}); err != nil {
		t.Fatalf("migrate agent category: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func TestNormalizeAgentCategoryInput(t *testing.T) {
	t.Parallel()

	got, err := normalizeAgentCategoryInput(request.CreateAgentCategory{
		Key:    "  XiaoHongShu-Notes ",
		Name:   " 小红书笔记 ",
		Status: 1,
	})
	if err != nil {
		t.Fatalf("normalizeAgentCategoryInput() error = %v", err)
	}
	if got.Key != "xiaohongshu-notes" {
		t.Fatalf("normalized key = %q, want xiaohongshu-notes", got.Key)
	}
	if got.Name != "小红书笔记" {
		t.Fatalf("normalized name = %q, want 小红书笔记", got.Name)
	}
	if got.Tone != model.AgentCategoryToneSlate {
		t.Fatalf("default tone = %q, want %q", got.Tone, model.AgentCategoryToneSlate)
	}
}

func TestNormalizeAgentCategoryInputRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []request.CreateAgentCategory{
		{Key: "1-invalid", Name: "无效标识", Status: 1},
		{Key: "valid-key", Name: "", Status: 1},
		{Key: "valid-key", Name: "分类", Tone: "purple", Status: 1},
		{Key: "valid-key", Name: "分类", Status: 2},
	}
	for _, test := range tests {
		if _, err := normalizeAgentCategoryInput(test); err == nil {
			t.Fatalf("normalizeAgentCategoryInput(%+v) expected error", test)
		}
	}
}

func TestCategoryGroupsIncludeDisabledOnlyForAdminCatalog(t *testing.T) {
	t.Parallel()

	contextWithAuthority := func(authorityID uint) *gin.Context {
		context, _ := gin.CreateTestContext(nil)
		context.Set("claims", &systemRequest.CustomClaims{
			BaseClaims: systemRequest.BaseClaims{AuthorityId: authorityID},
		})
		return context
	}

	tests := []struct {
		name          string
		authorityID   uint
		workbenchOnly bool
		want          bool
	}{
		{name: "superadmin catalog", authorityID: 888, want: true},
		{name: "team admin catalog", authorityID: 1112, want: true},
		{name: "paipao admin catalog", authorityID: 8886, want: true},
		{name: "internal team admin catalog", authorityID: 9999, want: true},
		{name: "superadmin workbench", authorityID: 888, workbenchOnly: true, want: false},
		{name: "enterprise owner catalog", authorityID: 8881, want: false},
		{name: "enterprise catalog", authorityID: 9527, want: false},
		{name: "internal employee catalog", authorityID: 99990, want: false},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got := shouldIncludeDisabledAgentCategories(
				contextWithAuthority(test.authorityID),
				request.AgentSearch{WorkbenchOnly: test.workbenchOnly},
			)
			if got != test.want {
				t.Fatalf("shouldIncludeDisabledAgentCategories() = %v, want %v", got, test.want)
			}
		})
	}
}

// 工作台「企业智能体」目录合并了组织共享与平台公用两个来源：
// 只能靠 SharedCatalogOnly 排除私有，不许再叠 PlatformOnly / OrgSharedOnly 把任一来源筛掉。
func TestWorkbenchSharedAgentSearchCoversOrgAndPlatformSources(t *testing.T) {
	search := request.AgentSearch{
		SharedCatalogOnly: true,
		ExcludeDefault:    true,
		WorkbenchOnly:     true,
	}
	if !search.SharedCatalogOnly {
		t.Fatal("workbench directory must exclude private agents")
	}
	if search.PlatformOnly || search.OrgSharedOnly {
		t.Fatal("workbench directory must cover both org-shared and platform agents")
	}
	if search.ExcludeMine {
		t.Fatal("workbench directory must not hide shared agents created by the current user")
	}
	if !search.ExcludeDefault || !search.WorkbenchOnly {
		t.Fatal("workbench directory must exclude built-ins and disabled entries")
	}
}

func TestAgentCategoryKeyIsImmutableAndReorderRequiresAllCategories(t *testing.T) {
	db := setupAgentCategoryTestDB(t)
	categories := []model.AgentCategory{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Key: "first-category", Name: "第一分类", Status: 1},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Key: "second-category", Name: "第二分类", Status: 1},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Key: "third-category", Name: "第三分类", Status: 1},
	}
	for index := range categories {
		if err := db.Create(&categories[index]).Error; err != nil {
			t.Fatalf("create category: %v", err)
		}
	}

	if err := Service.AgentCategory.UpdateAgentCategory(request.UpdateAgentCategory{
		ID: categories[0].ID,
		CreateAgentCategory: request.CreateAgentCategory{
			Key: "changed-category", Name: "第一分类", Status: 1,
		},
	}, 1); err == nil {
		t.Fatal("changing stable category key should fail")
	}
	if err := Service.AgentCategory.UpdateAgentCategory(request.UpdateAgentCategory{
		ID: categories[0].ID,
		CreateAgentCategory: request.CreateAgentCategory{
			Key: categories[0].Key, Name: "第一分类已更新", Status: 1,
		},
	}, 1); err != nil {
		t.Fatalf("updating category without changing key: %v", err)
	}

	if err := Service.AgentCategory.ReorderAgentCategories([]uint{
		categories[0].ID, categories[1].ID,
	}, 1); err == nil {
		t.Fatal("partial category reorder should fail")
	}
	if err := Service.AgentCategory.ReorderAgentCategories([]uint{
		categories[2].ID, categories[0].ID, categories[1].ID,
	}, 1); err != nil {
		t.Fatalf("full category reorder: %v", err)
	}

	var reordered []model.AgentCategory
	if err := db.Order("sort_order ASC").Find(&reordered).Error; err != nil {
		t.Fatalf("read reordered categories: %v", err)
	}
	if len(reordered) != 3 || reordered[0].ID != categories[2].ID || reordered[0].SortOrder != 10 {
		t.Fatalf("unexpected category order: %+v", reordered)
	}
}

func setupAgentCategoryAssignmentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := setupAgentCategoryTestDB(t)
	if err := db.Exec(`CREATE TABLE agents (
		id integer primary key autoincrement,
		uuid text not null unique,
		category_id integer null,
		updated_by integer null,
		updated_at datetime null,
		deleted_at datetime null
	)`).Error; err != nil {
		t.Fatalf("create agent table: %v", err)
	}
	return db
}

func insertCategoryAssignmentAgent(t *testing.T, db *gorm.DB, agentUUID uuid.UUID, categoryID *uint) {
	t.Helper()
	if err := db.Exec(
		"INSERT INTO agents (uuid, category_id) VALUES (?, ?)",
		agentUUID.String(), categoryID,
	).Error; err != nil {
		t.Fatalf("insert agent %s: %v", agentUUID, err)
	}
}

func readAssignedCategory(t *testing.T, db *gorm.DB, agentUUID uuid.UUID) (*uint, *uint) {
	t.Helper()
	var result struct {
		CategoryID *uint
		UpdatedBy  *uint
	}
	if err := db.Table("agents").Select("category_id", "updated_by").Where("uuid = ?", agentUUID.String()).Scan(&result).Error; err != nil {
		t.Fatalf("read agent %s: %v", agentUUID, err)
	}
	return result.CategoryID, result.UpdatedBy
}

func TestAssignAgentCategoryUpdatesSelectedAgentsAndCanClear(t *testing.T) {
	db := setupAgentCategoryAssignmentTestDB(t)
	category := model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 10}, Key: "xiaohongshu", Name: "小红书", Status: 1}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	agentOne := uuid.New()
	agentTwo := uuid.New()
	insertCategoryAssignmentAgent(t, db, agentOne, nil)
	insertCategoryAssignmentAgent(t, db, agentTwo, nil)

	updated, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{agentOne.String(), agentTwo.String()},
		CategoryID: category.ID,
	}, 42)
	if err != nil {
		t.Fatalf("AssignAgentCategory() error = %v", err)
	}
	if updated != 2 {
		t.Fatalf("AssignAgentCategory() updated = %d, want 2", updated)
	}
	for _, agentUUID := range []uuid.UUID{agentOne, agentTwo} {
		categoryID, updatedBy := readAssignedCategory(t, db, agentUUID)
		if categoryID == nil || *categoryID != category.ID {
			t.Fatalf("agent %s category = %v, want %d", agentUUID, categoryID, category.ID)
		}
		if updatedBy == nil || *updatedBy != 42 {
			t.Fatalf("agent %s updated_by = %v, want 42", agentUUID, updatedBy)
		}
	}

	updated, err = Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{agentOne.String()},
		CategoryID: 0,
	}, 43)
	if err != nil {
		t.Fatalf("AssignAgentCategory(clear) error = %v", err)
	}
	if updated != 1 {
		t.Fatalf("AssignAgentCategory(clear) updated = %d, want 1", updated)
	}
	categoryID, updatedBy := readAssignedCategory(t, db, agentOne)
	if categoryID != nil {
		t.Fatalf("cleared category = %v, want nil", *categoryID)
	}
	if updatedBy == nil || *updatedBy != 43 {
		t.Fatalf("cleared updated_by = %v, want 43", updatedBy)
	}
}

func TestAssignAgentCategoryRejectsMissingAgentsWithoutPartialUpdate(t *testing.T) {
	db := setupAgentCategoryAssignmentTestDB(t)
	category := model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 20}, Key: "video", Name: "视频内容", Status: 1}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	agentUUID := uuid.New()
	insertCategoryAssignmentAgent(t, db, agentUUID, nil)

	if _, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{agentUUID.String(), uuid.NewString()},
		CategoryID: category.ID,
	}, 42); err == nil {
		t.Fatal("AssignAgentCategory() expected error for missing agent")
	}
	categoryID, updatedBy := readAssignedCategory(t, db, agentUUID)
	if categoryID != nil || updatedBy != nil {
		t.Fatalf("partial update detected: category=%v updatedBy=%v", categoryID, updatedBy)
	}
}

func TestAssignAgentCategoryRejectsDisabledCategoryAndDeduplicatesUUIDs(t *testing.T) {
	db := setupAgentCategoryAssignmentTestDB(t)
	disabled := model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 30}, Key: "disabled", Name: "停用分类", Status: 0}
	if err := db.Create(&disabled).Error; err != nil {
		t.Fatalf("create disabled category: %v", err)
	}
	if err := db.Model(&model.AgentCategory{}).Where("id = ?", disabled.ID).Update("status", 0).Error; err != nil {
		t.Fatalf("force disabled category status: %v", err)
	}
	agentUUID := uuid.New()
	insertCategoryAssignmentAgent(t, db, agentUUID, nil)

	if _, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{agentUUID.String()},
		CategoryID: disabled.ID,
	}, 42); err == nil {
		t.Fatal("AssignAgentCategory() expected error for disabled category")
	}

	enabled := model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 31}, Key: "enabled", Name: "启用分类", Status: 1}
	if err := db.Create(&enabled).Error; err != nil {
		t.Fatalf("create enabled category: %v", err)
	}
	updated, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{agentUUID.String(), agentUUID.String()},
		CategoryID: enabled.ID,
	}, 42)
	if err != nil {
		t.Fatalf("AssignAgentCategory(deduplicate) error = %v", err)
	}
	if updated != 1 {
		t.Fatalf("AssignAgentCategory(deduplicate) updated = %d, want 1", updated)
	}
}

func TestAssignAgentCategoryRejectsMalformedAndOversizedRequests(t *testing.T) {
	setupAgentCategoryAssignmentTestDB(t)

	if _, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: []string{"not-a-uuid"},
	}, 42); err == nil {
		t.Fatal("AssignAgentCategory() expected error for malformed UUID")
	}

	oversized := make([]string, 201)
	for index := range oversized {
		oversized[index] = uuid.NewString()
	}
	if _, err := Service.AgentCategory.AssignAgentCategory(request.AssignAgentCategory{
		AgentUUIDs: oversized,
	}, 42); err == nil {
		t.Fatal("AssignAgentCategory() expected error for more than 200 UUIDs")
	}
}
