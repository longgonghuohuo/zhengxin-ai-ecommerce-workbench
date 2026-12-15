package utils

import (
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func newInstallTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&system.SysApi{},
		&adapter.CasbinRule{},
		&system.SysBaseMenu{},
		&system.SysAuthority{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	return db
}

func TestRegisterCasbinForAPIPrefixesIsIdempotent(t *testing.T) {
	db := newInstallTestDB(t)
	apis := []system.SysApi{
		{Path: "/knowledge/list", Method: "GET"},
		{Path: "/knowledge/create", Method: "POST"},
		{Path: "/other/list", Method: "GET"},
	}
	if err := db.Create(&apis).Error; err != nil {
		t.Fatalf("seed APIs: %v", err)
	}

	for range 2 {
		if err := registerCasbinForAPIPrefixes(db, "888", "/knowledge/"); err != nil {
			t.Fatalf("register Casbin rules: %v", err)
		}
	}

	var rules []adapter.CasbinRule
	if err := db.Where("ptype = ? AND v0 = ?", "p", "888").Find(&rules).Error; err != nil {
		t.Fatalf("query Casbin rules: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("expected 2 knowledge rules, got %d", len(rules))
	}
}

func TestRegisterCasbinForAPIPrefixesExceptRemovesSensitiveRules(t *testing.T) {
	db := newInstallTestDB(t)
	apis := []system.SysApi{
		{Path: "/agent/list", Method: "GET"},
		{Path: "/agent/feishu/bot/getFeishuBotList", Method: "GET"},
		{Path: "/agent/promptOptimize/createTemplate", Method: "POST"},
	}
	if err := db.Create(&apis).Error; err != nil {
		t.Fatalf("seed APIs: %v", err)
	}

	if err := registerCasbinForAPIPrefixes(db, "8881", "/agent/"); err != nil {
		t.Fatalf("seed broad Casbin rules: %v", err)
	}
	if err := registerCasbinForAPIPrefixesExcept(
		db,
		"8881",
		[]string{"/agent/"},
		[]string{"/agent/feishu/bot/", "/agent/promptOptimize/createTemplate"},
	); err != nil {
		t.Fatalf("register filtered Casbin rules: %v", err)
	}

	var rules []adapter.CasbinRule
	if err := db.Where("ptype = ? AND v0 = ?", "p", "8881").Find(&rules).Error; err != nil {
		t.Fatalf("query Casbin rules: %v", err)
	}
	if len(rules) != 1 || rules[0].V1 != "/agent/list" {
		t.Fatalf("expected only ordinary agent rule, got %#v", rules)
	}
}

func TestRegisterCasbinForAPIPathsDoesNotGrantSamePrefixRoutes(t *testing.T) {
	db := newInstallTestDB(t)
	apis := []system.SysApi{
		{Path: "/agent/getAgentList", Method: "GET"},
		{Path: "/agent/getAgentCategoryGroups", Method: "GET"},
		{Path: "/agent/getAgentListExport", Method: "POST"},
	}
	if err := db.Create(&apis).Error; err != nil {
		t.Fatalf("seed APIs: %v", err)
	}

	for range 2 {
		if err := registerCasbinForAPIPaths(
			db,
			"1112",
			"/agent/getAgentList",
			"/agent/getAgentCategoryGroups",
		); err != nil {
			t.Fatalf("register exact Casbin rules: %v", err)
		}
	}

	var rules []adapter.CasbinRule
	if err := db.Where("ptype = ? AND v0 = ?", "p", "1112").Order("v1").Find(&rules).Error; err != nil {
		t.Fatalf("query Casbin rules: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("expected 2 exact rules, got %#v", rules)
	}
	for _, rule := range rules {
		if rule.V1 == "/agent/getAgentListExport" {
			t.Fatalf("same-prefix route must not be granted: %#v", rules)
		}
	}
}

func TestRegisterCasbinForAPIMethodsDoesNotGrantAnotherMethodOnSamePath(t *testing.T) {
	db := newInstallTestDB(t)
	apis := []system.SysApi{
		{Path: "/trainingCenter/getCourse", Method: "GET"},
		{Path: "/trainingCenter/getCourse", Method: "POST"},
	}
	if err := db.Create(&apis).Error; err != nil {
		t.Fatalf("seed APIs: %v", err)
	}
	if err := db.Create(&adapter.CasbinRule{
		Ptype: "p",
		V0:    "9527",
		V1:    "/trainingCenter/getCourse",
		V2:    "POST",
	}).Error; err != nil {
		t.Fatalf("seed stale rule: %v", err)
	}

	for range 2 {
		if err := registerCasbinForAPIMethods(db, "9527", system.SysApi{
			Path:   "/trainingCenter/getCourse",
			Method: "GET",
		}); err != nil {
			t.Fatalf("register method-scoped Casbin rule: %v", err)
		}
	}

	var rules []adapter.CasbinRule
	if err := db.Where("ptype = ? AND v0 = ?", "p", "9527").Find(&rules).Error; err != nil {
		t.Fatalf("query Casbin rules: %v", err)
	}
	if len(rules) != 1 || rules[0].V1 != "/trainingCenter/getCourse" || rules[0].V2 != "GET" {
		t.Fatalf("expected only the requested GET grant, got %#v", rules)
	}
}

func TestRegisterMenusForAuthorityUpsertsAndGrantsEveryMenu(t *testing.T) {
	db := newInstallTestDB(t)
	if err := db.Create(&system.SysAuthority{
		AuthorityId:   888,
		AuthorityName: "admin",
	}).Error; err != nil {
		t.Fatalf("seed authority: %v", err)
	}

	menus := []system.SysBaseMenu{
		{GVA_MODEL: global.GVA_MODEL{ID: 101}, Path: "knowledge", Name: "knowledge", Component: "old.tsx", Meta: system.Meta{Title: "知识库"}},
		{GVA_MODEL: global.GVA_MODEL{ID: 102}, Path: "kb/list", Name: "KnowledgeBaseList", Component: "plugins/knowledge/pages/knowledge-base-list.tsx", Meta: system.Meta{Title: "文档知识库"}},
	}
	if err := registerMenusForAuthority(db, 888, menus...); err != nil {
		t.Fatalf("first menu registration: %v", err)
	}

	menus[0].Component = "components/layout/RouterHolder.tsx"
	if err := registerMenusForAuthority(db, 888, menus...); err != nil {
		t.Fatalf("second menu registration: %v", err)
	}

	var stored []system.SysBaseMenu
	if err := db.Order("id").Find(&stored).Error; err != nil {
		t.Fatalf("query menus: %v", err)
	}
	if len(stored) != 2 {
		t.Fatalf("expected 2 menus after repeated registration, got %d", len(stored))
	}
	if stored[0].Component != "components/layout/RouterHolder.tsx" {
		t.Fatalf("expected parent menu update, got component %q", stored[0].Component)
	}
	if stored[1].ParentId != stored[0].ID {
		t.Fatalf("expected child parent id %d, got %d", stored[0].ID, stored[1].ParentId)
	}

	var grants int64
	if err := db.Table("sys_authority_menus").
		Where("sys_authority_authority_id = ?", 888).
		Count(&grants).Error; err != nil {
		t.Fatalf("count menu grants: %v", err)
	}
	if grants != 2 {
		t.Fatalf("expected 2 idempotent menu grants, got %d", grants)
	}
}
