package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

func TestInviteDescendantAuthoritiesOnlyReturnsCurrentRoleSubtree(t *testing.T) {
	db := setupTenantTestDB(t)
	if err := db.AutoMigrate(&system.SysAuthority{}); err != nil {
		t.Fatal(err)
	}

	root, child, grandchild := uint(1000), uint(1100), uint(1110)
	sibling, unrelated := uint(1200), uint(2000)
	roles := []system.SysAuthority{
		{AuthorityId: root, AuthorityName: "根角色"},
		{AuthorityId: child, AuthorityName: "子角色", ParentId: &root},
		{AuthorityId: grandchild, AuthorityName: "孙角色", ParentId: &child},
		{AuthorityId: sibling, AuthorityName: "兄弟分支", ParentId: &root},
		{AuthorityId: unrelated, AuthorityName: "无关角色"},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatal(err)
	}

	rootList, err := Organizational.GetInviteDescendantAuthorityList(root)
	if err != nil {
		t.Fatalf("get root descendants: %v", err)
	}
	rootIDs := authorityIDs(rootList)
	if !rootIDs[child] || !rootIDs[grandchild] || !rootIDs[sibling] || rootIDs[root] || rootIDs[unrelated] {
		t.Fatalf("root descendants = %v, want child subtree only", rootIDs)
	}

	list, err := Organizational.GetInviteDescendantAuthorityList(child)
	if err != nil {
		t.Fatalf("get descendants: %v", err)
	}
	if len(list) != 1 || list[0].AuthorityId != grandchild {
		t.Fatalf("child descendants = %v, want only %d", authorityIDs(list), grandchild)
	}

	allowed, err := Organizational.CanInviteAuthority(child, grandchild)
	if err != nil || !allowed {
		t.Fatalf("grandchild should be allowed, allowed=%v err=%v", allowed, err)
	}
	for _, denied := range []uint{child, root, sibling, unrelated} {
		allowed, err = Organizational.CanInviteAuthority(child, denied)
		if err != nil {
			t.Fatalf("check denied role %d: %v", denied, err)
		}
		if allowed {
			t.Fatalf("role %d must not be assignable by %d", denied, child)
		}
	}

	leafList, err := Organizational.GetInviteDescendantAuthorityList(grandchild)
	if err != nil {
		t.Fatalf("get leaf descendants: %v", err)
	}
	if len(leafList) != 0 {
		t.Fatalf("leaf descendants = %v, want empty", authorityIDs(leafList))
	}
}

func TestInviteDescendantAuthoritiesHandlesCycles(t *testing.T) {
	db := setupTenantTestDB(t)
	if err := db.AutoMigrate(&system.SysAuthority{}); err != nil {
		t.Fatal(err)
	}

	a, b, c := uint(3000), uint(3100), uint(3200)
	roles := []system.SysAuthority{
		{AuthorityId: a, AuthorityName: "A", ParentId: &c},
		{AuthorityId: b, AuthorityName: "B", ParentId: &a},
		{AuthorityId: c, AuthorityName: "C", ParentId: &b},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatal(err)
	}

	list, err := Organizational.GetInviteDescendantAuthorityList(a)
	if err != nil {
		t.Fatalf("get cyclic descendants: %v", err)
	}
	got := authorityIDs(list)
	if len(got) != 2 || !got[b] || !got[c] || got[a] {
		t.Fatalf("cyclic descendants = %v, want B/C without current role", got)
	}
}

func authorityIDs(list []system.SysAuthority) map[uint]bool {
	result := make(map[uint]bool, len(list))
	for _, authority := range list {
		result[authority.AuthorityId] = true
	}
	return result
}
