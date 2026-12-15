package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
)

func TestCreateMemberCreatesAccountTenantMembershipAndOrgRelation(t *testing.T) {
	db := setupTenantTestDB(t)
	if err := db.AutoMigrate(&system.SysAuthority{}); err != nil {
		t.Fatalf("migrate authority: %v", err)
	}

	company, department := createTestCompany(t, db, "新增员工企业", 800)
	tenant := model.Tenant{
		Code: "create-member", Name: "新增员工企业", RootOrgID: company.ID,
		Status: model.TenantStatusActive, MemberLimit: 10,
	}
	tenant.ID = 8000
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}
	authority := system.SysAuthority{AuthorityId: 9527, AuthorityName: "员工"}
	if err := db.Create(&authority).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	err := InviteService.CreateMember(context.Background(), request.CreateOrgMemberRequest{
		OrgNodeId: department.ID, AuthorityId: authority.AuthorityId,
		Username: "new.employee", Password: "secret123", NickName: "新员工",
		Phone: "13800000000", Email: "employee@example.com",
	}, 99)
	if err != nil {
		t.Fatalf("create member: %v", err)
	}

	var user system.SysUser
	if err := db.Where("username = ?", "new.employee").First(&user).Error; err != nil {
		t.Fatalf("employee account missing: %v", err)
	}
	if user.OrgId != department.ID || user.TenantId != tenant.ID || user.AuthorityId != authority.AuthorityId {
		t.Fatalf("unexpected login context: org=%d tenant=%d authority=%d", user.OrgId, user.TenantId, user.AuthorityId)
	}
	var memberCount, relationCount int64
	db.Model(&model.TenantMember{}).Where("tenant_id = ? AND user_id = ?", tenant.ID, user.ID).Count(&memberCount)
	db.Model(&model.OrgOrganizationalUser{}).Where("org_id = ? AND user_id = ?", department.ID, user.ID).Count(&relationCount)
	if memberCount != 1 || relationCount != 1 {
		t.Fatalf("incomplete onboarding: tenant_members=%d org_relations=%d", memberCount, relationCount)
	}
}
