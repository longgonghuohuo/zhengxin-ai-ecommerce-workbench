package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
)

// 分配成员进部门时,关系行角色必须取自「本企业成员身份」,
// 不能沿用 sys_users.authority_id —— 那是账号最后登录节点的角色,可能来自另一个租户,
// 用它建关系行会把 A 企业的管理员权限泄漏进 B 企业。
func TestJoinOrganizationalMemberUsesTenantRoleNotAccountAuthority(t *testing.T) {
	db := setupTenantTestDB(t)
	companyA, departmentA := createTestCompany(t, db, "企业A", 100)
	companyB, _ := createTestCompany(t, db, "企业B", 200)

	tenantA := model.Tenant{Code: "tenant-a", Name: "企业A", RootOrgID: companyA.ID, Status: model.TenantStatusActive}
	tenantA.ID = 1000
	tenantB := model.Tenant{Code: "tenant-b", Name: "企业B", RootOrgID: companyB.ID, Status: model.TenantStatusActive}
	tenantB.ID = 2000
	if err := db.Create(&tenantA).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&tenantB).Error; err != nil {
		t.Fatal(err)
	}

	// 该账号是企业B的团队负责人(8881),当前登录在企业B,故 sys_users.authority_id=8881;
	// 但它在企业A只是普通成员。
	user := system.SysUser{Username: "cross", AuthorityId: tenantOwnerAuthorityID, OrgId: companyB.ID, TenantId: tenantB.ID}
	user.ID = 77
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.TenantMember{
		TenantID: tenantA.ID, UserID: user.ID, PrimaryOrgNodeID: companyA.ID,
		Role: model.TenantRoleMember, Status: model.TenantMemberStatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}

	// 权限缓存在生产由启动流程 Init;测试里必须显式初始化,否则写缓存会 panic
	if err := db.AutoMigrate(&model.OrgAuthorityPermission{}); err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	if err := Organizational.JoinOrganizationalMember([]uint{user.ID}, departmentA.ID); err != nil {
		t.Fatalf("join member: %v", err)
	}

	var relation model.OrgOrganizationalUser
	if err := db.Where("org_id = ? AND user_id = ?", departmentA.ID, user.ID).First(&relation).Error; err != nil {
		t.Fatalf("relation not created: %v", err)
	}
	if relation.AuthorityId == nil {
		t.Fatal("关系行角色为空会把成员锁在企业门外")
	}
	if *relation.AuthorityId != tenantMemberAuthorityID {
		t.Fatalf("角色应取自企业A的成员身份(%d),实际 %d —— 泄漏了企业B的角色",
			tenantMemberAuthorityID, *relation.AuthorityId)
	}
	if relation.IsAdmin != nil && *relation.IsAdmin {
		t.Fatal("普通成员被分进部门不应获得节点管理员")
	}
}

// 组织树结构性拦截:子节点升根、根降子、挂到自己后代下会破坏租户边界或形成环。
func TestUpdateOrganizationalRejectsTenantBreakingMoves(t *testing.T) {
	db := setupTenantTestDB(t)
	company, department := createTestCompany(t, db, "企业A", 300)
	tenant := model.Tenant{Code: "tenant-a", Name: "企业A", RootOrgID: company.ID, Status: model.TenantStatusActive}
	tenant.ID = 3000
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}
	subDeptName := "二级部门"
	departmentType, status := 2, 1
	subDept := model.Organizational{Name: &subDeptName, Type: &departmentType, ParentID: department.ID, Status: &status}
	subDept.ID = 320
	if err := db.Create(&subDept).Error; err != nil {
		t.Fatal(err)
	}

	rootParent, deptParent := uint(0), department.ID
	name := "改名"

	cases := []struct {
		name    string
		req     ReqModel.Organizational
		wantErr string
	}{
		{"子节点升为根节点", ReqModel.Organizational{ID: &department.ID, Name: &name, ParentID: &rootParent}, "企业根节点"},
		{"根节点挂到子节点下", ReqModel.Organizational{ID: &company.ID, Name: &name, ParentID: &deptParent}, "不能移动到其它节点下"},
		{"挂到自己的后代下", ReqModel.Organizational{ID: &department.ID, Name: &name, ParentID: &subDept.ID}, "自己的下级节点"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			err := Organizational.UpdateOrganizational(&req)
			if err == nil {
				t.Fatalf("%s 应被拒绝,却成功了", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("错误信息应包含 %q,实际 %q", tc.wantErr, err.Error())
			}
		})
	}
}

func TestUpdateOrganizationalAllowsDepartmentToBecomeSubsidiary(t *testing.T) {
	db := setupTenantTestDB(t)
	company, department := createTestCompany(t, db, "企业A", 600)
	tenant := model.Tenant{Code: "tenant-subsidiary", Name: "企业A", RootOrgID: company.ID, Status: model.TenantStatusActive}
	tenant.ID = 6000
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}
	companyType := 1
	name := "企业A子公司"
	if err := Organizational.UpdateOrganizational(&ReqModel.Organizational{
		ID: &department.ID, Name: &name, ParentID: &company.ID, Type: &companyType,
	}); err != nil {
		t.Fatalf("department should be allowed to become subsidiary: %v", err)
	}

	resolvedTenantID, err := Service.Tenant.ResolveTenantID(db, department.ID)
	if err != nil {
		t.Fatalf("resolve subsidiary tenant: %v", err)
	}
	if resolvedTenantID != tenant.ID {
		t.Fatalf("subsidiary tenant = %d, want %d", resolvedTenantID, tenant.ID)
	}
}
