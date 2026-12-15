package initialize

import (
	request "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"path/filepath"
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	casbinModel "github.com/casbin/casbin/v2/model"
	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

// Run the real startup registration against an existing database. New-install
// seed data cannot repair a client role that already exists without these APIs.
func TestClientSessionAPIsAreRepairedWithoutManagementGrants(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "casbin.db")), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		t.Fatalf("open isolated database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get isolated database connection: %v", err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = previousDB
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close isolated database: %v", err)
		}
	})
	if err := db.AutoMigrate(&adapter.CasbinRule{}, &system.SysBaseMenu{}, &system.SysAuthority{}); err != nil {
		t.Fatalf("migrate isolated tables: %v", err)
	}
	deleted := time.Now()
	for _, role := range []system.SysAuthority{{AuthorityId: 12345}, {AuthorityId: 12346, DeletedAt: &deleted}} {
		if err := db.Create(&role).Error; err != nil {
			t.Fatal(err)
		}
	}
	// Existing custom business grants must survive the repair unchanged.
	existing := adapter.CasbinRule{Ptype: "p", V0: "9527", V1: "/existingBusiness/read", V2: "GET"}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatalf("seed existing client grant: %v", err)
	}
	Casbin(t.Context())
	Casbin(t.Context())

	var customRules []adapter.CasbinRule
	if err := db.Where("v0 IN ?", []string{"12345", "12346"}).Find(&customRules).Error; err != nil {
		t.Fatal(err)
	}
	if len(customRules) != 1 || customRules[0].V0 != "12345" || customRules[0].V1 != "/org/getUserLoginList" || customRules[0].V2 != "GET" {
		t.Errorf("active custom role must receive exactly self organization read, deleted role none: %+v", customRules)
	}
	foundDefault := false
	for _, rule := range request.DefaultCasbin() {
		if rule.Path == "/org/getUserLoginList" && rule.Method == "GET" {
			foundDefault = true
		}
	}
	if !foundDefault {
		t.Error("new roles and permission saves omit self organization read")
	}
	wantSession := map[string]bool{
		"POST /menu/getMenu":        true,
		"GET /user/getUserInfo":     true,
		"POST /jwt/jsonInBlacklist": true,
	}
	var coreRules []adapter.CasbinRule
	if err := db.Where("v0 = ? AND v1 NOT LIKE ? AND v1 <> ?", "9527", "/org/%", existing.V1).
		Find(&coreRules).Error; err != nil {
		t.Fatalf("read client core grants: %v", err)
	}
	if len(coreRules) != len(wantSession) {
		t.Errorf("client core grants after two startups = %d, want exactly %d self APIs", len(coreRules), len(wantSession))
	}
	seen := make(map[string]bool)
	for _, rule := range coreRules {
		key := rule.V2 + " " + rule.V1
		if rule.Ptype != "p" || !wantSession[key] || seen[key] {
			t.Errorf("unexpected or duplicate client core grant: %+v", rule)
		}
		seen[key] = true
	}
	for key := range wantSession {
		if !seen[key] {
			t.Errorf("missing client self API after startup: %s", key)
		}
	}

	// Use the runtime matcher from utils/casbin_util.go with the persisted rules,
	// rather than treating the mere presence of a rule definition as permission.
	policyModel, err := casbinModel.NewModelFromString(`
[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[role_definition]
g = _, _
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
`)
	if err != nil {
		t.Fatalf("create runtime policy model: %v", err)
	}
	policyAdapter, err := adapter.NewAdapterByDB(db)
	if err != nil {
		t.Fatalf("create database policy adapter: %v", err)
	}
	enforcer, err := casbin.NewEnforcer(policyModel, policyAdapter)
	if err != nil {
		t.Fatalf("load persisted startup policies: %v", err)
	}
	for _, check := range []struct {
		path, method string
		allowed      bool
	}{
		{"/org/getUserLoginList", "GET", true},
		{"/org/getUserLoginList", "POST", false},
		{"/org/getUserLoginList/other", "GET", false},
		{"/org/getUser", "GET", false},
		{"/org/changeLoginOrg", "PUT", false},
		{"/visualAccess/setCompanyModuleGrants", "POST", false},
	} {
		allowed, err := enforcer.Enforce("12345", check.path, check.method)
		if err != nil {
			t.Fatal(err)
		}
		if allowed != check.allowed {
			t.Errorf("custom role %s %s allowed=%t, want %t", check.method, check.path, allowed, check.allowed)
		}
	}
	for _, check := range []struct {
		path, method string
		allowed      bool
	}{
		{"/menu/getMenu", "POST", true},
		{"/user/getUserInfo", "GET", true},
		{"/jwt/jsonInBlacklist", "POST", true},
		{existing.V1, existing.V2, true},
		{"/menu/getMenu", "GET", false},
		{"/user/getUserInfo", "POST", false},
		{"/jwt/jsonInBlacklist", "DELETE", false},
		{"/menu/getMenu/other", "POST", false},
		{"/menu/addBaseMenu", "POST", false},
		{"/user/getUserList", "POST", false},
		{"/authority/updateAuthority", "PUT", false},
		{"/org/systemAddPoints", "POST", false},
		{"/visualAccess/setCompanyModuleGrants", "POST", false},
	} {
		allowed, err := enforcer.Enforce("9527", check.path, check.method)
		if err != nil {
			t.Errorf("enforce %s %s: %v", check.method, check.path, err)
		} else if allowed != check.allowed {
			t.Errorf("9527 %s %s allowed=%t, want %t", check.method, check.path, allowed, check.allowed)
		}
	}
}
