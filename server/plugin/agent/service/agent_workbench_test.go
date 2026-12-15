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
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/gorm"
)

func setupAgentWorkbenchTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AgentCategory{}, &model.AgentSkill{}); err != nil {
		t.Fatalf("migrate agent category / skill: %v", err)
	}
	statements := []string{
		`CREATE TABLE agents (
			id integer primary key autoincrement,
			created_at datetime,
			updated_at datetime,
			deleted_at datetime,
			uuid text not null unique,
			name text,
			description text,
			avatar text,
			category_id integer null,
			featured boolean default false,
			display_order integer default 0,
			show_in_workbench boolean default true,
			status integer,
			llm_id integer null,
			image_gen_llm_id integer null,
			org_id integer null,
			visibility_scope text,
			managed_by text,
			created_by integer,
			usage_count integer default 0
		)`,
		`CREATE TABLE agent_tag_relation (agent_id integer, tag_id integer, deleted_at datetime)`,
		`CREATE TABLE agent_knowledge (agent_id integer, knowledge_id integer, deleted_at datetime)`,
		`CREATE TABLE agent_mcp_server (agent_id integer, mcp_server_id integer, deleted_at datetime)`,
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("prepare workbench schema: %v", err)
		}
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func TestAttachShelfSkillsKeepsToolOnlyCategory(t *testing.T) {
	categories := []model.AgentCategory{{GVA_MODEL: global.GVA_MODEL{ID: 1}, Key: "video-content", Name: "短视频与直播", Status: 1}}
	groups := attachShelfSkills(nil, categories, nil, 12)
	if len(groups) != 1 || groups[0].Category.Key != "video-content" {
		t.Fatalf("tool-only category missing: %#v", groups)
	}
	if groups[0].Agents == nil || groups[0].Skills == nil || groups[0].Total != 0 || groups[0].SkillTotal != 0 {
		t.Fatalf("empty category must have arrays and zero counts: %#v", groups[0])
	}
}

func insertWorkbenchAgent(
	t *testing.T,
	db *gorm.DB,
	name string,
	createdBy uint,
	visibilityScope string,
	categoryID uint,
	showInWorkbench bool,
	orgID *uint,
) uuid.UUID {
	t.Helper()
	agentUUID := uuid.New()
	if err := db.Exec(
		`INSERT INTO agents
			(uuid, name, category_id, show_in_workbench, status, visibility_scope, created_by, org_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		agentUUID.String(), name, categoryID, showInWorkbench, 1, visibilityScope, createdBy, orgID,
	).Error; err != nil {
		t.Fatalf("insert workbench agent %q: %v", name, err)
	}
	return agentUUID
}

func TestGetWorkbenchSeparatesPrivateAgentsFromCategorizedSharedAgents(t *testing.T) {
	db := setupAgentWorkbenchTestDB(t)
	category := model.AgentCategory{
		GVA_MODEL: global.GVA_MODEL{ID: 10},
		Key:       "xiaohongshu",
		Name:      "小红书",
		Icon:      "📕",
		Tone:      model.AgentCategoryToneRose,
		Status:    1,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}

	const currentUserID uint = 7
	privateUUID := insertWorkbenchAgent(t, db, "我的私有助手", currentUserID, orgService.ResourceVisibilityPrivate, category.ID, true, nil)
	insertWorkbenchAgent(t, db, "已从工作台隐藏的私有助手", currentUserID, orgService.ResourceVisibilityPrivate, category.ID, false, nil)
	foreignOrgID := uint(99)
	insertWorkbenchAgent(t, db, "另一公司的私有助手", currentUserID, orgService.ResourceVisibilityPrivate, category.ID, true, &foreignOrgID)
	ownedPlatformUUID := insertWorkbenchAgent(t, db, "我创建的平台助手", currentUserID, orgService.ResourceVisibilityPlatform, category.ID, true, nil)
	otherPlatformUUID := insertWorkbenchAgent(t, db, "他人创建的平台助手", 8, orgService.ResourceVisibilityPlatform, category.ID, true, nil)

	context, _ := gin.CreateTestContext(nil)
	context.Set("claims", &systemRequest.CustomClaims{BaseClaims: systemRequest.BaseClaims{
		ID: currentUserID, AuthorityId: 9527,
	}})

	workbench, err := Agent.GetWorkbench(context)
	if err != nil {
		t.Fatalf("GetWorkbench() error = %v", err)
	}
	if len(workbench.MyAgents) != 1 || workbench.MyAgents[0].UUID != privateUUID {
		t.Fatalf("myAgents = %+v, want only private agent %s", workbench.MyAgents, privateUUID)
	}
	if len(workbench.Groups) != 1 {
		t.Fatalf("groups count = %d, want 1", len(workbench.Groups))
	}
	group := workbench.Groups[0]
	if group.Category == nil || group.Category.ID != category.ID {
		t.Fatalf("group category = %+v, want category %d", group.Category, category.ID)
	}
	if group.Total != 2 || len(group.Agents) != 2 {
		t.Fatalf("shared group total/list = %d/%d, want 2/2", group.Total, len(group.Agents))
	}
	gotUUIDs := map[uuid.UUID]bool{}
	for _, agent := range group.Agents {
		gotUUIDs[agent.UUID] = true
	}
	if !gotUUIDs[ownedPlatformUUID] || !gotUUIDs[otherPlatformUUID] || gotUUIDs[privateUUID] {
		t.Fatalf("shared group UUIDs = %v, want owned=%s other=%s and no private=%s", gotUUIDs, ownedPlatformUUID, otherPlatformUUID, privateUUID)
	}
}

// 技能与智能体共用分类：团队共享技能进对应分类的货架分组，个人技能进「我的」，
// 停用的技能与他人的个人技能一个都不许出现在落地页。
func TestGetWorkbenchPlacesSharedSkillsInCategoryGroups(t *testing.T) {
	db := setupAgentWorkbenchTestDB(t)
	category := model.AgentCategory{
		GVA_MODEL: global.GVA_MODEL{ID: 10},
		Key:       "xiaohongshu",
		Name:      "小红书",
		Tone:      model.AgentCategoryToneRose,
		Status:    1,
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}

	const currentUserID uint = 7
	insertWorkbenchAgent(t, db, "他人创建的平台助手", 8, orgService.ResourceVisibilityPlatform, category.ID, true, nil)

	categoryID := category.ID
	skills := []model.AgentSkill{
		{GVA_MODEL: global.GVA_MODEL{ID: 1}, Name: "团队共享技能", Content: "x", Status: 1,
			VisibilityScope: "organization", CategoryID: &categoryID, CreatedBy: 8},
		{GVA_MODEL: global.GVA_MODEL{ID: 2}, Name: "我的个人技能", Content: "x", Status: 1,
			VisibilityScope: "private", CreatedBy: currentUserID},
		{GVA_MODEL: global.GVA_MODEL{ID: 3}, Name: "已停用的共享技能", Content: "x", Status: 0,
			VisibilityScope: "organization", CategoryID: &categoryID, CreatedBy: 8},
		{GVA_MODEL: global.GVA_MODEL{ID: 4}, Name: "他人的个人技能", Content: "x", Status: 1,
			VisibilityScope: "private", CreatedBy: 8},
	}
	for i := range skills {
		if err := db.Create(&skills[i]).Error; err != nil {
			t.Fatalf("create skill %q: %v", skills[i].Name, err)
		}
	}
	// status 列有 default:1，GORM 建行时会跳过零值 —— 停用态必须显式落一次，否则这条断言是假的。
	if err := db.Model(&model.AgentSkill{}).Where("id = ?", 3).Update("status", 0).Error; err != nil {
		t.Fatalf("disable skill: %v", err)
	}

	context, _ := gin.CreateTestContext(nil)
	context.Set("claims", &systemRequest.CustomClaims{BaseClaims: systemRequest.BaseClaims{
		ID: currentUserID, AuthorityId: 9527,
	}})

	workbench, err := Agent.GetWorkbench(context)
	if err != nil {
		t.Fatalf("GetWorkbench() error = %v", err)
	}

	if len(workbench.Groups) != 1 {
		t.Fatalf("groups count = %d, want 1", len(workbench.Groups))
	}
	group := workbench.Groups[0]
	if group.SkillTotal != 1 || len(group.Skills) != 1 {
		t.Fatalf("group skills = %d/%d, want 1/1（停用的不该进货架）", len(group.Skills), group.SkillTotal)
	}
	if group.Skills[0].Name != "团队共享技能" {
		t.Fatalf("group skill = %q, want 团队共享技能", group.Skills[0].Name)
	}
	if group.Skills[0].Content != "" {
		t.Fatal("货架只下发技能名片，正文不许出现在落地页响应里")
	}

	if len(workbench.MySkills) != 1 || workbench.MySkills[0].Name != "我的个人技能" {
		t.Fatalf("mySkills = %+v, want 只有本人的个人技能", workbench.MySkills)
	}
}
