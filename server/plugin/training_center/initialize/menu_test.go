package initialize

import "testing"

func TestTrainingCenterMenusDefineSingleTopLevelReadOnlyPage(t *testing.T) {
	expectedAuthorities := []uint{888, 8881, 9527}
	if len(trainingCenterAuthorityIDs) != len(expectedAuthorities) {
		t.Fatalf("培训中心应授权 3 个现有登录角色，实际 %d 个", len(trainingCenterAuthorityIDs))
	}
	for index, expected := range expectedAuthorities {
		if trainingCenterAuthorityIDs[index] != expected {
			t.Fatalf("培训中心角色授权不正确: %#v", trainingCenterAuthorityIDs)
		}
	}

	menus := trainingCenterMenus()
	if len(menus) != 1 {
		t.Fatalf("培训中心应只有一个顶级菜单，实际 %d 个", len(menus))
	}

	menu := menus[0]
	if menu.ParentId != 0 || menu.Path != "training-center" || menu.Name != "TrainingCenter" {
		t.Fatalf("培训中心菜单身份不正确: %#v", menu)
	}
	if menu.Hidden {
		t.Fatal("培训中心菜单不应隐藏")
	}
	if menu.Component != "plugins/training-center/pages/training-center-page.tsx" {
		t.Fatalf("培训中心组件路径不正确: %q", menu.Component)
	}
	if menu.Title != "培训中心" || menu.Icon != "graduation-cap" {
		t.Fatalf("培训中心菜单展示信息不正确: title=%q icon=%q", menu.Title, menu.Icon)
	}
}
