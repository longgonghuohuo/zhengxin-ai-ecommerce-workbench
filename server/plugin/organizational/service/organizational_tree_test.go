package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
)

func TestGetOrganizationalTreeIncludesSubsidiariesForPlatformAdminAndAllPermission(t *testing.T) {
	db := setupTenantTestDB(t)
	companyType, status := 1, 1
	rootName, subsidiaryName := "集团", "新子公司"
	root := model.Organizational{Name: &rootName, Type: &companyType, Status: &status}
	root.ID = 700
	subsidiary := model.Organizational{Name: &subsidiaryName, Type: &companyType, ParentID: root.ID, Status: &status}
	subsidiary.ID = 701
	if err := db.Create(&root).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&subsidiary).Error; err != nil {
		t.Fatal(err)
	}
	tenant := model.Tenant{Code: "group-tree", Name: rootName, RootOrgID: root.ID, Status: model.TenantStatusActive}
	if err := db.Create(&tenant).Error; err != nil {
		t.Fatal(err)
	}

	const userID uint = 77
	allAuthorityID := uint(777)
	isAdmin := false
	if err := db.Create(&model.OrgOrganizationalUser{
		OrgID: &root.ID, UserID: uintTestPointer(userID), AuthorityId: &allAuthorityID, IsAdmin: &isAdmin,
	}).Error; err != nil {
		t.Fatal(err)
	}
	allLevel := int(permission.ALL)
	if err := db.Create(&model.OrgAuthorityPermission{AuthorityId: &allAuthorityID, Level: &allLevel}).Error; err != nil {
		t.Fatal(err)
	}
	if err := PermissionService.Init(); err != nil {
		t.Fatalf("init permission cache: %v", err)
	}

	cases := []struct {
		name          string
		platformAdmin bool
	}{
		{name: "platform admin", platformAdmin: true},
		{name: "all permission", platformAdmin: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := Organizational.GetOrganizationalTree(root.ID, userID, tc.platformAdmin)
			if err != nil {
				t.Fatal(err)
			}
			if len(tree) != 1 {
				t.Fatalf("tree roots = %d, want 1", len(tree))
			}
			if len(tree[0].Children) != 1 || tree[0].Children[0].ID != subsidiary.ID {
				t.Fatalf("subsidiary missing after refresh: children=%v", tree[0].Children)
			}
		})
	}
}
