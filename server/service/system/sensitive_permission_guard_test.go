package system

import (
	"errors"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	systemRes "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/response"
	"gorm.io/gorm"
)

func setupSensitivePermissionTestDB(t *testing.T) {
	t.Helper()
	// 单测环境没有运行中的 casbin enforcer，菜单→接口联动打桩为空实现（联动本体有独立单测）。
	originalEnsure := menuAPILinkEnsure
	menuAPILinkEnsure = func(uint) error { return nil }
	t.Cleanup(func() { menuAPILinkEnsure = originalEnsure })

	originalDB := global.GVA_DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err = db.AutoMigrate(&systemModel.SysAuthority{}, &systemModel.SysBaseMenu{}, &systemModel.SysAuthorityBtn{}, &adapter.CasbinRule{}); err != nil {
		t.Fatalf("迁移测试表失败: %v", err)
	}
	zero := uint(0)
	internalRoot := uint(9999)
	authorities := []systemModel.SysAuthority{
		{AuthorityId: 888, AuthorityName: "超级管理员", ParentId: &zero},
		{AuthorityId: 8886, AuthorityName: "客户-陪跑AI负责人", ParentId: &zero},
		{AuthorityId: 9999, AuthorityName: "正心AI团队负责人", ParentId: &zero},
		{AuthorityId: 99990, AuthorityName: "正心AI团队成员", ParentId: &internalRoot},
	}
	if err = db.Create(&authorities).Error; err != nil {
		t.Fatalf("创建测试角色失败: %v", err)
	}
	menus := []systemModel.SysBaseMenu{
		{GVA_MODEL: global.GVA_MODEL{ID: 98}, Name: "CustomerIntelligence", Path: "customerIntelligence", Meta: systemModel.Meta{Title: "客户情报台"}},
		{GVA_MODEL: global.GVA_MODEL{ID: 99}, ParentId: 98, Name: "CustomerIntelligenceCustomers", Path: "customers", Meta: systemModel.Meta{Title: "客户列表"}},
	}
	if err = db.Create(&menus).Error; err != nil {
		t.Fatalf("创建测试菜单失败: %v", err)
	}
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = originalDB })
}

func TestUpdateCasbinRejectsCustomerIntelligenceForCustomerRole(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	err := CasbinServiceApp.UpdateCasbin(888, 8886, []systemReq.CasbinInfo{{
		Path: "/customerIntelligence/getCustomerList", Method: "GET",
	}})
	if !errors.Is(err, ErrSensitivePermissionDenied) {
		t.Fatalf("给客户角色分配客户情报台API应被拒绝，实际: %v", err)
	}
}

func TestAddMenuAuthorityRejectsCustomerIntelligenceForCustomerRole(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	err := MenuServiceApp.AddMenuAuthority(
		[]systemModel.SysBaseMenu{{GVA_MODEL: global.GVA_MODEL{ID: 98}}},
		888,
		8886,
	)
	if !errors.Is(err, ErrSensitivePermissionDenied) {
		t.Fatalf("给客户角色分配客户情报台应被拒绝，实际: %v", err)
	}
}

func TestAddMenuAuthorityRejectsProtectedChildMenuForCustomerRole(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	err := MenuServiceApp.AddMenuAuthority(
		[]systemModel.SysBaseMenu{{GVA_MODEL: global.GVA_MODEL{ID: 99}}},
		888,
		8886,
	)
	if !errors.Is(err, ErrSensitivePermissionDenied) {
		t.Fatalf("给客户角色分配客户情报台子菜单应被拒绝，实际: %v", err)
	}
}

func TestAddMenuAuthorityAllowsCustomerIntelligenceForInternalDescendant(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	err := MenuServiceApp.AddMenuAuthority(
		[]systemModel.SysBaseMenu{{GVA_MODEL: global.GVA_MODEL{ID: 98}}},
		888,
		99990,
	)
	if err != nil {
		t.Fatalf("正心AI内部子角色应允许分配客户情报台，实际: %v", err)
	}
}

func TestCopyAuthorityRejectsProtectedPermissionsOutsideInternalRoleTree(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	var source systemModel.SysAuthority
	if err := global.GVA_DB.First(&source, "authority_id = ?", 9999).Error; err != nil {
		t.Fatalf("查询源角色失败: %v", err)
	}
	var protectedMenu systemModel.SysBaseMenu
	if err := global.GVA_DB.First(&protectedMenu, 98).Error; err != nil {
		t.Fatalf("查询敏感菜单失败: %v", err)
	}
	if err := global.GVA_DB.Model(&source).Association("SysBaseMenus").Replace(&protectedMenu); err != nil {
		t.Fatalf("设置源角色菜单失败: %v", err)
	}
	zero := uint(0)
	_, err := AuthorityServiceApp.CopyAuthority(888, systemRes.SysAuthorityCopyResponse{
		OldAuthorityId: 9999,
		Authority: systemModel.SysAuthority{
			AuthorityId: 7777, AuthorityName: "错误复制角色", ParentId: &zero,
		},
	})
	if !errors.Is(err, ErrSensitivePermissionDenied) {
		t.Fatalf("复制敏感权限到非内部角色应被拒绝，实际: %v", err)
	}
}

func TestUpdateAuthorityRejectsMovingProtectedRoleIntoCustomerTree(t *testing.T) {
	setupSensitivePermissionTestDB(t)
	var internalRole systemModel.SysAuthority
	if err := global.GVA_DB.First(&internalRole, "authority_id = ?", 99990).Error; err != nil {
		t.Fatalf("查询内部角色失败: %v", err)
	}
	var protectedMenu systemModel.SysBaseMenu
	if err := global.GVA_DB.First(&protectedMenu, 98).Error; err != nil {
		t.Fatalf("查询敏感菜单失败: %v", err)
	}
	if err := global.GVA_DB.Model(&internalRole).Association("SysBaseMenus").Replace(&protectedMenu); err != nil {
		t.Fatalf("设置内部角色菜单失败: %v", err)
	}

	customerRoot := uint(8886)
	internalRole.ParentId = &customerRoot
	_, err := AuthorityServiceApp.UpdateAuthority(internalRole)
	if !errors.Is(err, ErrSensitivePermissionDenied) {
		t.Fatalf("把敏感角色移入客户树应被拒绝，实际: %v", err)
	}
}
