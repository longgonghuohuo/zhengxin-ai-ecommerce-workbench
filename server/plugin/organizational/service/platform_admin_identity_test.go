package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

func TestResolveLoginAuthorityPreservesPlatformAdmin(t *testing.T) {
	if got := resolveLoginAuthority(8881, true); got != 888 {
		t.Fatalf("platform admin authority = %d, want 888", got)
	}
	if got := resolveLoginAuthority(9527, false); got != 9527 {
		t.Fatalf("regular member authority = %d, want 9527", got)
	}
}

func TestSetOrganizationalMemberAuthorityRejectsPlatformAdminDowngrade(t *testing.T) {
	db := setupTenantTestDB(t)
	company, _ := createTestCompany(t, db, "平台管理员保护企业", 1200)
	platformAdmin := system.SysUser{Username: "platform.admin", NickName: "平台管理员", AuthorityId: 888, OrgId: company.ID, Enable: 1}
	platformAdmin.ID = 1201
	if err := db.Create(&platformAdmin).Error; err != nil {
		t.Fatal(err)
	}
	platformAuthorityID := uint(888)
	isAdmin := true
	if err := db.Create(&model.OrgOrganizationalUser{
		OrgID: &company.ID, UserID: &platformAdmin.ID, AuthorityId: &platformAuthorityID, IsAdmin: &isAdmin,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	if err := Organizational.SetOrganizationalMemberAuthority([]uint{platformAdmin.ID}, company.ID, 8881); err == nil {
		t.Fatal("platform administrator was downgraded to an organization role")
	}
	var relation model.OrgOrganizationalUser
	if err := db.Where("org_id = ? AND user_id = ?", company.ID, platformAdmin.ID).First(&relation).Error; err != nil {
		t.Fatal(err)
	}
	if relation.AuthorityId == nil || *relation.AuthorityId != 888 {
		t.Fatalf("platform administrator relation changed to %v", relation.AuthorityId)
	}
}
