package service

import (
	"context"
	"fmt"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func businessUintPointer(v uint) *uint { return &v }
func newBusinessAccessDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}
func businessAccessFixture(t *testing.T) *gorm.DB {
	t.Helper()
	db := newBusinessAccessDB(t)
	migrateBusinessIdentityTables(t, db)
	if err := db.AutoMigrate(&adapter.CasbinRule{}); err != nil {
		t.Fatal(err)
	}
	previous, previousLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previous, previousLog
	})
	for _, role := range []uint{888, 8881, 9527} {
		createBusinessIdentity(t, db, &system.SysAuthority{AuthorityId: role, AuthorityName: fmt.Sprint(role)})
	}
	for _, id := range []uint{100, 200} {
		name, kind, status := fmt.Sprintf("公司%d", id), 1, 1
		company := orgModel.Organizational{Name: &name, Type: &kind, Status: &status}
		company.ID = id
		createBusinessIdentity(t, db, &company)
		departmentName, departmentType := name+"部门", 2
		department := orgModel.Organizational{Name: &departmentName, Type: &departmentType, Status: &status, ParentID: id}
		department.ID = id + 1
		createBusinessIdentity(t, db, &department)
		tenant := orgModel.Tenant{Code: fmt.Sprint("tenant-", id), Name: name, RootOrgID: id, Status: orgModel.TenantStatusActive}
		tenant.ID = id + 1000
		createBusinessIdentity(t, db, &tenant)
	}
	admin := system.SysUser{Username: "admin", Enable: 1, AuthorityId: 888}
	admin.ID = 1
	createBusinessIdentity(t, db, &admin)
	user := system.SysUser{Username: "member", Enable: 1, AuthorityId: 9527}
	user.ID = 2
	createBusinessIdentity(t, db, &user)
	for _, id := range []uint{100, 200} {
		createBusinessIdentity(t, db, &orgModel.TenantMember{TenantID: id + 1000, UserID: 2, PrimaryOrgNodeID: id + 1, Role: orgModel.TenantRoleMember, Status: orgModel.TenantMemberStatusActive})
		createBusinessIdentity(t, db, &orgModel.OrgOrganizationalUser{UserID: businessUintPointer(2), OrgID: businessUintPointer(id + 1), AuthorityId: businessUintPointer(9527)})
	}
	for _, path := range []string{"/apparelVisual/createApparelTask", "/detailPageGenerator/createTask"} {
		createBusinessIdentity(t, db, &adapter.CasbinRule{Ptype: "p", V0: "9527", V1: path, V2: "POST"})
	}
	return db
}

func TestBusinessAccessNeedsRoleButNoFeatureGrantTable(t *testing.T) {
	db := businessAccessFixture(t)
	for _, path := range []string{"/apparelVisual/createApparelTask", "/detailPageGenerator/createTask"} {
		if err := RequireCompanyAPI(context.Background(), 2, 101, 100, path); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec("DELETE FROM casbin_rule").Error; err != nil {
		t.Fatal(err)
	}
	if err := RequireCompanyAPI(context.Background(), 2, 101, 100, "/apparelVisual/createApparelTask"); !IsBusinessAccessDenied(err) {
		t.Fatalf("revoked role allowed: %v", err)
	}
}
func TestBusinessAccessRetainsIdentityIsolation(t *testing.T) {
	cases := []struct {
		name, sql             string
		user, source, company uint
	}{
		{"wrong company", "", 2, 101, 200},
		{"zero company", "", 2, 101, 0},
		{"admin without membership", "", 1, 101, 100},
		{"disabled user", "UPDATE sys_users SET enable=0 WHERE id=2", 2, 101, 100},
		{"inactive tenant", "UPDATE org_tenants SET status='disabled' WHERE id=1100", 2, 101, 100},
		{"inactive member", "UPDATE org_tenant_members SET status='inactive' WHERE tenant_id=1100", 2, 101, 100},
		{"removed org membership", "DELETE FROM org_organizational_user WHERE org_id=101", 2, 101, 100},
		{"deleted role", "DELETE FROM sys_authorities WHERE authority_id=9527", 2, 101, 100},
		{"disabled parent", "UPDATE org_org SET status=0 WHERE id=100", 2, 101, 100},
		{"moved department", "UPDATE org_org SET parent_id=200 WHERE id=101", 2, 101, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := businessAccessFixture(t)
			if tc.sql != "" {
				if err := db.Exec(tc.sql).Error; err != nil {
					t.Fatal(err)
				}
			}
			if err := RequireCompanyAPI(context.Background(), tc.user, tc.source, tc.company, "/apparelVisual/createApparelTask"); !IsBusinessAccessDenied(err) {
				t.Fatalf("expected denial: %v", err)
			}
		})
	}
}

func TestBusinessAccessCustomRoleIsNotImplicitlyGranted(t *testing.T) {
	db := businessAccessFixture(t)
	createBusinessIdentity(t, db, &system.SysAuthority{AuthorityId: 7001, AuthorityName: "custom"})
	if err := db.Exec("UPDATE org_organizational_user SET authority_id=7001 WHERE org_id=101").Error; err != nil {
		t.Fatal(err)
	}
	path := "/apparelVisual/createApparelTask"
	if err := RequireCompanyAPI(context.Background(), 2, 101, 100, path); !IsBusinessAccessDenied(err) {
		t.Fatalf("ungranted custom role allowed: %v", err)
	}
	createBusinessIdentity(t, db, &adapter.CasbinRule{Ptype: "p", V0: "7001", V1: path, V2: "POST"})
	if err := RequireCompanyAPI(context.Background(), 2, 101, 100, path); err != nil {
		t.Fatal(err)
	}
	if err := RequireCompanyAPI(context.Background(), 2, 101, 100, "/detailPageGenerator/createTask"); !IsBusinessAccessDenied(err) {
		t.Fatalf("unrelated API granted: %v", err)
	}
}
