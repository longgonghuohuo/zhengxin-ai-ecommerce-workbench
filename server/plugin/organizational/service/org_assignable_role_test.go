package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
)

// 可分配角色范围必须与 CanManageOrgNode 同口径沿组织树继承,并对 is_admin 锚点
// 应用「部门及子部门」保底等级——两条都是生产实际瘫过的链路:
// - 只认节点自身的行:老板给自己建的子部门发邀请/建员工,可分配范围恒为空(PR#27 修复)
// - 不做保底:角色数据等级没配置(缓存兜底 SELF)时,老板连一个邀请都发不出(2026-08-06 生产事故)
func TestGetNodeAdminAuthorityListInheritsAndFloorsLevel(t *testing.T) {
	db := setupTenantTestDB(t)
	company, department := createTestCompany(t, db, "企业A", 100)
	// 三级链:根公司 → 研发部 → 前端组,验证跨多级继承
	subName := "前端组"
	deptType, status := 2, 1
	subDept := model.Organizational{Name: &subName, Type: &deptType, ParentID: department.ID, Status: &status}
	subDept.ID = 102
	if err := db.Create(&subDept).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(&model.OrgAuthorityPermission{}, &system.SysAuthority{}); err != nil {
		t.Fatal(err)
	}
	// 角色数据等级:8881=部门及子部门(4) 9527=仅自己(6) 777=本公司(2,比锚点等级宽,不应可分配)
	levels := map[uint]int{8881: int(permission.DEPARTMENT), 9527: int(permission.SELF), 777: int(permission.COMPANY)}
	for id, lvl := range levels {
		aid, l := id, lvl
		if err := db.Create(&model.OrgAuthorityPermission{AuthorityId: &aid, Level: &l}).Error; err != nil {
			t.Fatal(err)
		}
	}

	// 老板:is_admin 行只挂在根公司;部门管理员:角色 555 未配任何等级;普通成员:非管理员;
	// B 企业老板:角色 777(COMPANY 级),验证「宽于保底时不降级」与「跨企业算范围必为空」
	companyB, _ := createTestCompany(t, db, "企业B", 200)
	bossID, deptAdminID, memberID, bossBID := uint(11), uint(22), uint(33), uint(44)
	adminTrue, adminFalse := true, false
	bossAuthority, unconfiguredAuthority, memberAuthority, companyAuthority := uint(8881), uint(555), uint(9527), uint(777)
	relations := []model.OrgOrganizationalUser{
		{OrgID: &company.ID, UserID: &bossID, AuthorityId: &bossAuthority, IsAdmin: &adminTrue},
		{OrgID: &department.ID, UserID: &deptAdminID, AuthorityId: &unconfiguredAuthority, IsAdmin: &adminTrue},
		{OrgID: &department.ID, UserID: &memberID, AuthorityId: &memberAuthority, IsAdmin: &adminFalse},
		{OrgID: &companyB.ID, UserID: &bossBID, AuthorityId: &companyAuthority, IsAdmin: &adminTrue},
	}
	if err := db.Create(&relations).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	authorityIDs := func(list []*model.OrgAuthorityPermission) map[uint]bool {
		got := make(map[uint]bool)
		for _, item := range list {
			if item != nil && item.AuthorityId != nil {
				got[*item.AuthorityId] = true
			}
		}
		return got
	}

	// 老板对孙子节点(自己没有关系行)算范围:沿祖先命中根公司锚点,等级=部门及子部门
	list, err := Organizational.GetNodeAdminAuthorityList(bossID, subDept.ID)
	if err != nil {
		t.Fatalf("boss assignable on grandchild node: %v", err)
	}
	got := authorityIDs(list)
	if !got[8881] || !got[9527] {
		t.Fatalf("boss should assign 8881/9527 on grandchild node, got %v", got)
	}
	if got[777] {
		t.Fatalf("COMPANY-level role must not be assignable by DEPARTMENT-level admin, got %v", got)
	}

	// 等级未配置的管理员:缓存兜底 SELF,应被保底提升为 DEPARTMENT,可分配 8881
	list, err = Organizational.GetNodeAdminAuthorityList(deptAdminID, department.ID)
	if err != nil {
		t.Fatalf("dept admin assignable: %v", err)
	}
	if got = authorityIDs(list); !got[8881] {
		t.Fatalf("is_admin without configured level should floor to DEPARTMENT and assign 8881, got %v", got)
	}

	// 非管理员:空列表且不报错(调用方据此拒绝分配)
	list, err = Organizational.GetNodeAdminAuthorityList(memberID, department.ID)
	if err != nil {
		t.Fatalf("plain member assignable: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("plain member should have empty assignable list, got %v", authorityIDs(list))
	}

	// 等级宽于保底(COMPANY)的管理员:保持原等级不被降到 DEPARTMENT,可分配 777
	list, err = Organizational.GetNodeAdminAuthorityList(bossBID, companyB.ID)
	if err != nil {
		t.Fatalf("company-level admin assignable: %v", err)
	}
	if got = authorityIDs(list); !got[777] || !got[8881] {
		t.Fatalf("COMPANY-level admin should keep wide bracket (777+8881), got %v", got)
	}

	// 跨企业:B 老板对 A 企业节点算范围,沿祖先找不到自己的 is_admin 行,必为空
	list, err = Organizational.GetNodeAdminAuthorityList(bossBID, department.ID)
	if err != nil {
		t.Fatalf("cross-tenant assignable: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("cross-tenant node should yield empty assignable list, got %v", authorityIDs(list))
	}

	// 运行时缓存链路(不重启):成员被改成未配置等级的角色并设为管理员——
	// CacheUpdateNodeUserLevel 的 SELF 兜底 + effectiveLevel 的 NONE 保底须共同生效,
	// 否则该管理员取列表报「用户权限不足」,重启后又自愈(审查实测复现过的海森 bug)
	if err := db.Model(&model.OrgOrganizationalUser{}).
		Where("org_id = ? AND user_id = ?", department.ID, memberID).
		Updates(map[string]any{"authority_id": unconfiguredAuthority, "is_admin": true}).Error; err != nil {
		t.Fatal(err)
	}
	PermissionService.CacheUpdateNodeUserLevel(department.ID, memberID, unconfiguredAuthority)
	list, err = Organizational.GetNodeAdminAuthorityList(memberID, department.ID)
	if err != nil {
		t.Fatalf("runtime-updated admin assignable: %v", err)
	}
	if got = authorityIDs(list); !got[8881] {
		t.Fatalf("runtime cache path should floor to DEPARTMENT and assign 8881, got %v", got)
	}
}
