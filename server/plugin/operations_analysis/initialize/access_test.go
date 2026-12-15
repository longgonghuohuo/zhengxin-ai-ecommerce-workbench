package initialize

import (
	"context"
	"fmt"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestOperationsAnalysisAccessFollowsAgentChatAuthorities(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&systemModel.SysApi{},
		&adapter.CasbinRule{},
		&systemModel.SysBaseMenu{},
		&systemModel.SysAuthority{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	oldDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = oldDB })

	authorities := []systemModel.SysAuthority{
		{AuthorityId: 888, AuthorityName: "super-admin"},
		{AuthorityId: 9999, AuthorityName: "team-leader"},
		{AuthorityId: 9528, AuthorityName: "without-chat"},
	}
	if err := db.Create(&authorities).Error; err != nil {
		t.Fatalf("seed authorities: %v", err)
	}
	menus := []systemModel.SysBaseMenu{
		{Path: "agent/conversations", Name: "AgentChat", Component: "plugins/agent/pages/chat-page.tsx"},
		{Path: "unrelated", Name: "Unrelated", Component: "plugins/example/page.tsx"},
	}
	if err := db.Create(&menus).Error; err != nil {
		t.Fatalf("seed menus: %v", err)
	}
	grants := []systemModel.SysAuthorityMenu{
		{MenuId: uintString(menus[0].ID), AuthorityId: "888"},
		{MenuId: uintString(menus[0].ID), AuthorityId: "9999"},
		{MenuId: uintString(menus[1].ID), AuthorityId: "9528"},
	}
	if err := db.Create(&grants).Error; err != nil {
		t.Fatalf("seed menu grants: %v", err)
	}

	ctx := context.Background()
	if err := Api(ctx); err != nil {
		t.Fatalf("register APIs: %v", err)
	}
	for range 2 {
		if err := Casbin(ctx); err != nil {
			t.Fatalf("register Casbin: %v", err)
		}
		if err := Menu(ctx); err != nil {
			t.Fatalf("register menu: %v", err)
		}
	}

	var operationsMenu systemModel.SysBaseMenu
	if err := db.Where("name = ?", "OperationsAnalysis").First(&operationsMenu).Error; err != nil {
		t.Fatalf("query operations menu: %v", err)
	}
	var shareMenu systemModel.SysBaseMenu
	if err := db.Where("name = ?", "OperationsAnalysisShare").First(&shareMenu).Error; err != nil {
		t.Fatalf("query operations share menu: %v", err)
	}
	if !shareMenu.Hidden {
		t.Fatal("operations share menu must stay hidden from navigation")
	}
	if shareMenu.ParentId != operationsMenu.ID {
		t.Fatalf("operations share menu parent = %d, want %d", shareMenu.ParentId, operationsMenu.ID)
	}
	if shareMenu.Path != "share" {
		t.Fatalf("operations share child path = %q, want %q", shareMenu.Path, "share")
	}
	for _, authorityID := range []string{"888", "9999"} {
		for _, menuID := range []uint{operationsMenu.ID, shareMenu.ID} {
			var menuGrantCount int64
			if err := db.Model(&systemModel.SysAuthorityMenu{}).
				Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menuID, authorityID).
				Count(&menuGrantCount).Error; err != nil {
				t.Fatalf("count menu grants for %s: %v", authorityID, err)
			}
			if menuGrantCount != 1 {
				t.Fatalf("authority %s should receive one grant for menu %d, got %d", authorityID, menuID, menuGrantCount)
			}
		}

		var apiGrantCount int64
		if err := db.Model(&adapter.CasbinRule{}).
			Where("ptype = ? AND v0 = ? AND v1 LIKE ?", "p", authorityID, "/operationsAnalysis/%").
			Count(&apiGrantCount).Error; err != nil {
			t.Fatalf("count API grants for %s: %v", authorityID, err)
		}
		if apiGrantCount != int64(len(apiContracts)) {
			t.Fatalf("authority %s should receive %d operations API grants, got %d", authorityID, len(apiContracts), apiGrantCount)
		}
	}

	var excludedMenuGrants int64
	if err := db.Model(&systemModel.SysAuthorityMenu{}).
		Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", operationsMenu.ID, "9528").
		Count(&excludedMenuGrants).Error; err != nil {
		t.Fatalf("count excluded menu grants: %v", err)
	}
	if excludedMenuGrants != 0 {
		t.Fatalf("authority without AgentChat must not receive operations menu")
	}
	var excludedAPIRules int64
	if err := db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v0 = ? AND v1 LIKE ?", "p", "9528", "/operationsAnalysis/%").
		Count(&excludedAPIRules).Error; err != nil {
		t.Fatalf("count excluded API rules: %v", err)
	}
	if excludedAPIRules != 0 {
		t.Fatalf("authority without AgentChat must not receive operations APIs")
	}
}

func uintString(value uint) string {
	return fmt.Sprintf("%d", value)
}
