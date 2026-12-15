package initialize

import (
	"fmt"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestCustomerIntelligencePermissionsOnlyReachInternalRoles(t *testing.T) {
	originalDB := global.GVA_DB
	t.Cleanup(func() { global.GVA_DB = originalDB })

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err = db.AutoMigrate(&model.SysAuthority{}, &model.SysBaseMenu{}, &adapter.CasbinRule{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	global.GVA_DB = db

	zero := uint(0)
	internalRoot := uint(9999)
	customerRoot := uint(8886)
	authorities := []model.SysAuthority{
		{AuthorityId: 888, AuthorityName: "超级管理员", ParentId: &zero},
		{AuthorityId: internalRoot, AuthorityName: "正心AI团队负责人", ParentId: &zero},
		{AuthorityId: 99990, AuthorityName: "正心AI团队成员", ParentId: &internalRoot},
		{AuthorityId: customerRoot, AuthorityName: "客户-陪跑AI负责人", ParentId: &zero},
		{AuthorityId: 98881, AuthorityName: "陪跑团队员工", ParentId: &customerRoot},
	}
	if err = db.Create(&authorities).Error; err != nil {
		t.Fatalf("create authorities: %v", err)
	}
	if err = registerMenuTree(customerIntelligenceMenus); err != nil {
		t.Fatalf("register menus: %v", err)
	}
	if err = ensureMenusForAuthorities(); err != nil {
		t.Fatalf("sync menu permissions: %v", err)
	}

	for _, authority := range authorities {
		var menuCount int64
		if err = db.Table("sys_authority_menus").
			Where("sys_authority_authority_id = ?", authority.AuthorityId).
			Count(&menuCount).Error; err != nil {
			t.Fatalf("count menus for %d: %v", authority.AuthorityId, err)
		}
		wantGranted := false
		if authority.AuthorityId == 888 || authority.AuthorityId == 9999 || authority.AuthorityId == 99990 {
			wantGranted = true
		}
		if wantGranted && menuCount == 0 {
			t.Errorf("authority %d has no customer intelligence menus", authority.AuthorityId)
		}
		if !wantGranted && menuCount != 0 {
			t.Errorf("authority %d menu count = %d, want 0", authority.AuthorityId, menuCount)
		}
	}

	Casbin(nil)
	for _, authority := range authorities {
		var ruleCount int64
		if err = db.Model(&adapter.CasbinRule{}).
			Where("ptype = ? AND v0 = ? AND v1 LIKE ?", "p", fmt.Sprint(authority.AuthorityId), "/customerIntelligence/%").
			Count(&ruleCount).Error; err != nil {
			t.Fatalf("count API rules for %d: %v", authority.AuthorityId, err)
		}
		want := int64(0)
		if authority.AuthorityId == 888 || authority.AuthorityId == 9999 || authority.AuthorityId == 99990 {
			want = int64(len(apiPermissions))
		}
		if ruleCount != want {
			t.Errorf("authority %d API rule count = %d, want %d", authority.AuthorityId, ruleCount, want)
		}
	}
}
