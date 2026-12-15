package initialize

import (
	"context"
	"fmt"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func newAuthorizationScopeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sqlite connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.SysBaseMenu{}, &model.SysAuthority{}, &adapter.CasbinRule{}); err != nil {
		t.Fatalf("migrate authorization tables: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = previous
		_ = sqlDB.Close()
	})
	return db
}

func seedAuthorities(t *testing.T, db *gorm.DB) (model.SysAuthority, model.SysAuthority) {
	t.Helper()
	admin := model.SysAuthority{AuthorityId: superAdminAuthorityID, AuthorityName: "super-admin"}
	client := model.SysAuthority{AuthorityId: 9527, AuthorityName: "client"}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("seed super admin: %v", err)
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatalf("seed client authority: %v", err)
	}
	return admin, client
}

func TestDisableRevokesCustomerIntelligenceWithoutDeletingOtherAccess(t *testing.T) {
	db := newAuthorizationScopeTestDB(t)
	admin, client := seedAuthorities(t, db)
	if err := registerMenuTree(testCustomerIntelligenceMenus()); err != nil {
		t.Fatalf("register customer-intelligence menus: %v", err)
	}
	legacyMenu := model.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 1099},
		Name:      "CustomerIntelligenceLegacy",
		Path:      "legacy",
	}
	if err := db.Create(&legacyMenu).Error; err != nil {
		t.Fatalf("seed legacy menu: %v", err)
	}
	var menus []model.SysBaseMenu
	if err := db.Where("name LIKE ?", "CustomerIntelligence%").Find(&menus).Error; err != nil {
		t.Fatalf("load customer-intelligence menus: %v", err)
	}
	if err := db.Model(&admin).Association("SysBaseMenus").Append(menus); err != nil {
		t.Fatalf("grant menus to super admin: %v", err)
	}
	if err := db.Model(&client).Association("SysBaseMenus").Append(menus); err != nil {
		t.Fatalf("grant menus to client: %v", err)
	}

	rules := []adapter.CasbinRule{
		{Ptype: "p", V0: "888", V1: apiPermissions[0].Path, V2: apiPermissions[0].Method},
		{Ptype: "p", V0: "9527", V1: apiPermissions[0].Path, V2: apiPermissions[0].Method},
		{Ptype: "p", V0: "9527", V1: "/customerIntelligence/legacyExport", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/unrelated/list", V2: "GET"},
	}
	if err := db.Create(&rules).Error; err != nil {
		t.Fatalf("seed casbin rules: %v", err)
	}

	result, err := Disable(context.Background())
	if err != nil {
		t.Fatalf("disable customer intelligence: %v", err)
	}
	if result.MenuGrantsRemoved != int64(len(menus)*2) {
		t.Fatalf("removed menu grants = %d, want %d", result.MenuGrantsRemoved, len(menus)*2)
	}
	if result.MenusHidden != int64(len(menus)) {
		t.Fatalf("hidden menus = %d, want %d", result.MenusHidden, len(menus))
	}
	if result.CasbinRulesRemoved != 3 {
		t.Fatalf("removed casbin rules = %d, want 3", result.CasbinRulesRemoved)
	}

	var remainingCustomerRules int64
	if err := db.Model(&adapter.CasbinRule{}).
		Where("v1 LIKE ?", "/customerIntelligence/%").
		Count(&remainingCustomerRules).Error; err != nil {
		t.Fatalf("count remaining customer-intelligence rules: %v", err)
	}
	if remainingCustomerRules != 0 {
		t.Fatalf("customer-intelligence rules remain: %d", remainingCustomerRules)
	}
	var unrelatedRules int64
	if err := db.Model(&adapter.CasbinRule{}).
		Where("v1 = ?", "/unrelated/list").Count(&unrelatedRules).Error; err != nil {
		t.Fatalf("count unrelated rules: %v", err)
	}
	if unrelatedRules != 1 {
		t.Fatalf("unrelated access was changed: %d rules remain", unrelatedRules)
	}
	var visibleMenus int64
	if err := db.Model(&model.SysBaseMenu{}).
		Where("name LIKE ? AND hidden = ?", "CustomerIntelligence%", false).
		Count(&visibleMenus).Error; err != nil {
		t.Fatalf("count visible customer-intelligence menus: %v", err)
	}
	if visibleMenus != 0 {
		t.Fatalf("customer-intelligence menus remain visible: %d", visibleMenus)
	}
	var menuGrants int64
	if err := db.Table("sys_authority_menus").
		Where("sys_base_menu_id IN ?", menuIDs(menus)).Count(&menuGrants).Error; err != nil {
		t.Fatalf("count remaining menu grants: %v", err)
	}
	if menuGrants != 0 {
		t.Fatalf("customer-intelligence menu grants remain: %d", menuGrants)
	}

	second, err := Disable(context.Background())
	if err != nil {
		t.Fatalf("disable customer intelligence a second time: %v", err)
	}
	if second.MenuGrantsRemoved != 0 || second.CasbinRulesRemoved != 0 {
		t.Fatalf("second disable removed new access artifacts: %+v", second)
	}
}

func testCustomerIntelligenceMenus() []menuNode {
	nextID := uint(1000)
	var clone func(menuNode) menuNode
	clone = func(source menuNode) menuNode {
		nextID++
		target := source
		target.Menu.ID = nextID
		target.Children = make([]menuNode, len(source.Children))
		for index, child := range source.Children {
			target.Children[index] = clone(child)
		}
		return target
	}
	trees := make([]menuNode, len(customerIntelligenceMenus))
	for index, tree := range customerIntelligenceMenus {
		trees[index] = clone(tree)
	}
	return trees
}

func menuIDs(menus []model.SysBaseMenu) []uint {
	ids := make([]uint, 0, len(menus))
	for _, menu := range menus {
		ids = append(ids, menu.ID)
	}
	return ids
}
