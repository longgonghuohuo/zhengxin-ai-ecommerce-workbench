package initialize

import "testing"

func TestWorkspaceMenuContract(t *testing.T) {
	menu := workspaceMenu()
	if menu.Name != workspaceMenuName {
		t.Fatalf("unexpected menu name: %s", menu.Name)
	}
	if menu.Path != "enterpriseWorkspace" {
		t.Fatalf("unexpected menu path: %s", menu.Path)
	}
	if menu.Component != "plugins/enterprise-ai-workspace/pages/enterprise-ai-workspace-page.tsx" {
		t.Fatalf("unexpected component: %s", menu.Component)
	}
	if menu.DefaultMenu {
		t.Fatal("workspace menu must not override AgentChat as the default menu")
	}
	if menu.ParentId != 0 {
		t.Fatalf("workspace menu must remain top-level, got parent %d", menu.ParentId)
	}
}
