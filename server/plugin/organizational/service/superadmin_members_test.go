package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
)

func TestGetOrganizationalMemberAllowsPlatformAdminOutsideLoginTree(t *testing.T) {
	db := setupTenantTestDB(t)
	loginCompany, _ := createTestCompany(t, db, "登录企业", 1000)
	targetCompany, targetDepartment := createTestCompany(t, db, "目标企业", 1100)

	targetUser := system.SysUser{Username: "target.member", NickName: "目标成员", AuthorityId: 9527, OrgId: targetDepartment.ID, Enable: 1}
	targetUser.ID = 1101
	if err := db.Create(&targetUser).Error; err != nil {
		t.Fatal(err)
	}
	authorityID := uint(9527)
	isAdmin := false
	if err := db.Create(&model.OrgOrganizationalUser{
		OrgID: &targetDepartment.ID, UserID: &targetUser.ID, AuthorityId: &authorityID, IsAdmin: &isAdmin,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	total, members, err := Organizational.GetOrganizationalMember(
		targetDepartment.ID, 1, loginCompany.ID, 1, 10, true,
	)
	if err != nil {
		t.Fatalf("platform admin could not view members under company %d: %v", targetCompany.ID, err)
	}
	if total != 1 || len(members) != 1 || members[0].UserID == nil || *members[0].UserID != targetUser.ID {
		t.Fatalf("unexpected members: total=%d members=%v", total, members)
	}
}
