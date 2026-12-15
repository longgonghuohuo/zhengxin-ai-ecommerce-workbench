package service

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"gorm.io/gorm"
)

func setupTenantTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Organizational{}, &model.Tenant{}, &model.TenantMember{}, &model.OrgOrganizationalUser{},
		&model.OrgAuthorityPermission{},
		&system.SysUser{},
	); err != nil {
		t.Fatalf("migrate tenant models: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func createTestCompany(t *testing.T, db *gorm.DB, name string, baseID uint) (model.Organizational, model.Organizational) {
	t.Helper()
	companyType, departmentType, status := 1, 2, 1
	company := model.Organizational{Name: &name, Type: &companyType, Status: &status}
	company.ID = baseID
	if err := db.Create(&company).Error; err != nil {
		t.Fatalf("create company: %v", err)
	}
	departmentName := name + "研发部"
	department := model.Organizational{Name: &departmentName, Type: &departmentType, ParentID: company.ID, Status: &status}
	department.ID = baseID + 1
	if err := db.Create(&department).Error; err != nil {
		t.Fatalf("create department: %v", err)
	}
	return company, department
}

func TestTenantAccessRejectsCrossTenantAndStaleRoles(t *testing.T) {
	db := setupTenantTestDB(t)
	companyA, departmentA := createTestCompany(t, db, "企业A", 100)
	companyB, departmentB := createTestCompany(t, db, "企业B", 200)
	tenantA := model.Tenant{Code: "tenant-a", Name: "企业A", RootOrgID: companyA.ID, Status: model.TenantStatusActive}
	tenantB := model.Tenant{Code: "tenant-b", Name: "企业B", RootOrgID: companyB.ID, Status: model.TenantStatusActive}
	tenantA.ID = 1000
	tenantB.ID = 2000
	if err := db.Create(&tenantA).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&tenantB).Error; err != nil {
		t.Fatal(err)
	}

	const userID uint = 77
	member := model.TenantMember{
		TenantID: tenantA.ID, UserID: userID, PrimaryOrgNodeID: departmentA.ID,
		Role: model.TenantRoleMember, Status: model.TenantMemberStatusActive,
	}
	authorityID := uint(9527)
	relation := model.OrgOrganizationalUser{OrgID: &departmentA.ID, UserID: uintTestPointer(userID), AuthorityId: &authorityID}
	if err := db.Create(&member).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&relation).Error; err != nil {
		t.Fatal(err)
	}

	if err := Service.Tenant.ValidateAccess(userID, authorityID, tenantA.ID, departmentA.ID); err != nil {
		t.Fatalf("valid tenant context rejected: %v", err)
	}
	if err := Service.Tenant.ValidateAccess(userID, authorityID, tenantA.ID, departmentB.ID); err == nil {
		t.Fatal("cross-tenant organization context was accepted")
	}
	if err := Service.Tenant.ValidateAccess(userID, 888, tenantA.ID, departmentB.ID); err == nil {
		t.Fatal("platform administrator bypassed tenant-to-organization match")
	}

	if err := db.Model(&model.TenantMember{}).Where("tenant_id = ? AND user_id = ?", tenantA.ID, userID).
		Update("status", model.TenantMemberStatusSuspended).Error; err != nil {
		t.Fatal(err)
	}
	if err := Service.Tenant.ValidateAccess(userID, authorityID, tenantA.ID, departmentA.ID); err == nil {
		t.Fatal("suspended membership retained access")
	}
	if err := db.Model(&model.TenantMember{}).Where("tenant_id = ? AND user_id = ?", tenantA.ID, userID).
		Update("status", model.TenantMemberStatusActive).Error; err != nil {
		t.Fatal(err)
	}
	if err := Service.Tenant.ValidateAccess(userID, 8881, tenantA.ID, departmentA.ID); err == nil {
		t.Fatal("stale authority in token was accepted")
	}
}

func TestUpdateMemberMovesCurrentContextAndInvalidatesOldOrganization(t *testing.T) {
	db := setupTenantTestDB(t)
	companyA, departmentA := createTestCompany(t, db, "企业A", 300)
	companyB, departmentB := createTestCompany(t, db, "企业B", 400)
	departmentType, status := 2, 1
	secondName := "企业A市场部"
	departmentA2 := model.Organizational{Name: &secondName, Type: &departmentType, ParentID: companyA.ID, Status: &status}
	departmentA2.ID = 302
	if err := db.Create(&departmentA2).Error; err != nil {
		t.Fatal(err)
	}
	tenantA := model.Tenant{Code: "tenant-move-a", Name: "企业A", RootOrgID: companyA.ID, Status: model.TenantStatusActive}
	tenantB := model.Tenant{Code: "tenant-move-b", Name: "企业B", RootOrgID: companyB.ID, Status: model.TenantStatusActive}
	tenantA.ID, tenantB.ID = 3000, 4000
	if err := db.Create(&tenantA).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&tenantB).Error; err != nil {
		t.Fatal(err)
	}

	const userID uint = 88
	user := system.SysUser{Username: "tenant-user", NickName: "Tenant User", AuthorityId: 9527, OrgId: departmentA.ID, TenantId: tenantA.ID, Enable: 1}
	user.ID = userID
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	members := []model.TenantMember{
		{TenantID: tenantA.ID, UserID: userID, PrimaryOrgNodeID: departmentA.ID, Role: model.TenantRoleMember, Status: model.TenantMemberStatusActive},
		{TenantID: tenantB.ID, UserID: userID, PrimaryOrgNodeID: departmentB.ID, Role: model.TenantRoleMember, Status: model.TenantMemberStatusActive},
	}
	members[0].ID, members[1].ID = 1, 2
	if err := db.Create(&members).Error; err != nil {
		t.Fatal(err)
	}
	authorityID := uint(9527)
	for _, orgID := range []uint{departmentA.ID, departmentB.ID} {
		relation := model.OrgOrganizationalUser{OrgID: uintTestPointer(orgID), UserID: uintTestPointer(userID), AuthorityId: &authorityID}
		if err := db.Create(&relation).Error; err != nil {
			t.Fatal(err)
		}
	}

	if err := Service.Tenant.UpdateMember(t.Context(), orgRequest.UpdateTenantMemberRequest{
		TenantID: tenantA.ID, UserID: userID, PrimaryOrgNodeID: departmentA.ID,
		Role: model.TenantRoleMember, Status: model.TenantMemberStatusSuspended,
	}, 1, true); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&user, userID).Error; err != nil {
		t.Fatal(err)
	}
	if user.TenantId != tenantB.ID || user.OrgId != departmentB.ID {
		t.Fatalf("suspended current tenant did not switch to active fallback: tenant=%d org=%d", user.TenantId, user.OrgId)
	}

	if err := db.Model(&system.SysUser{}).Where("id = ?", userID).Updates(map[string]any{
		"tenant_id": tenantA.ID, "org_id": departmentA.ID, "authority_id": authorityID,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := Service.Tenant.UpdateMember(t.Context(), orgRequest.UpdateTenantMemberRequest{
		TenantID: tenantA.ID, UserID: userID, PrimaryOrgNodeID: departmentA2.ID,
		Role: model.TenantRoleMember, Status: model.TenantMemberStatusActive,
	}, 1, true); err != nil {
		t.Fatal(err)
	}
	var oldRelationCount int64
	if err := db.Model(&model.OrgOrganizationalUser{}).
		Where("user_id = ? AND org_id = ?", userID, departmentA.ID).Count(&oldRelationCount).Error; err != nil {
		t.Fatal(err)
	}
	if oldRelationCount != 0 {
		t.Fatal("old primary organization relation remained after department move")
	}
	if err := db.First(&user, userID).Error; err != nil {
		t.Fatal(err)
	}
	if user.TenantId != tenantA.ID || user.OrgId != departmentA2.ID {
		t.Fatalf("active member context was not moved: tenant=%d org=%d", user.TenantId, user.OrgId)
	}
}

func uintTestPointer(value uint) *uint { return &value }

func TestResolveTenantIDUsesTopLevelCompanyForSubsidiary(t *testing.T) {
	db := setupTenantTestDB(t)
	root, _ := createTestCompany(t, db, "集团", 500)
	companyType, departmentType, status := 1, 2, 1
	subsidiaryName := "子公司"
	subsidiary := model.Organizational{Name: &subsidiaryName, Type: &companyType, ParentID: root.ID, Status: &status}
	subsidiary.ID = 510
	if err := db.Create(&subsidiary).Error; err != nil {
		t.Fatal(err)
	}
	departmentName := "子公司研发部"
	department := model.Organizational{Name: &departmentName, Type: &departmentType, ParentID: subsidiary.ID, Status: &status}
	department.ID = 511
	if err := db.Create(&department).Error; err != nil {
		t.Fatal(err)
	}
	tenant := model.Tenant{Code: "group", Name: "集团", RootOrgID: root.ID, Status: model.TenantStatusActive}
	tenant.ID = 5000
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}

	for _, orgID := range []uint{subsidiary.ID, department.ID} {
		got, err := Service.Tenant.ResolveTenantID(db, orgID)
		if err != nil {
			t.Fatalf("ResolveTenantID(%d): %v", orgID, err)
		}
		if got != tenant.ID {
			t.Fatalf("ResolveTenantID(%d) = %d, want root tenant %d", orgID, got, tenant.ID)
		}
	}
}
