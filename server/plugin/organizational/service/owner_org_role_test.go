package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

func TestSetOrganizationalMemberAuthorityAllowsOwnerOrgRoleWithoutTransferringOwnership(t *testing.T) {
	db := setupTenantTestDB(t)
	company, _ := createTestCompany(t, db, "所有者角色企业", 900)
	tenant := model.Tenant{Code: "owner-org-role", Name: "所有者角色企业", RootOrgID: company.ID, Status: model.TenantStatusActive}
	tenant.ID = 9000
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}

	const ownerID uint = 91
	oldAuthorityID := uint(8881)
	isAdmin := true
	if err := db.Create(&model.TenantMember{
		TenantID: tenant.ID, UserID: ownerID, PrimaryOrgNodeID: company.ID,
		Role: model.TenantRoleOwner, Status: model.TenantMemberStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.OrgOrganizationalUser{
		OrgID: &company.ID, UserID: uintTestPointer(ownerID), AuthorityId: &oldAuthorityID, IsAdmin: &isAdmin,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	const newAuthorityID uint = 8886
	if err := Organizational.SetOrganizationalMemberAuthority([]uint{ownerID}, company.ID, newAuthorityID); err != nil {
		t.Fatalf("change owner organization role: %v", err)
	}

	var relation model.OrgOrganizationalUser
	if err := db.Where("org_id = ? AND user_id = ?", company.ID, ownerID).First(&relation).Error; err != nil {
		t.Fatal(err)
	}
	if relation.AuthorityId == nil || *relation.AuthorityId != newAuthorityID {
		t.Fatalf("organization authority = %v, want %d", relation.AuthorityId, newAuthorityID)
	}
	var membership model.TenantMember
	if err := db.Where("tenant_id = ? AND user_id = ?", tenant.ID, ownerID).First(&membership).Error; err != nil {
		t.Fatal(err)
	}
	if membership.Role != model.TenantRoleOwner {
		t.Fatalf("tenant ownership changed to %q", membership.Role)
	}
}
