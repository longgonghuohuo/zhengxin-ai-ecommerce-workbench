package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model/request"
)

func TestBuildRoleTask_RequiresReferenceByType(t *testing.T) {
	skillID := uint(7)
	cases := []struct {
		name    string
		input   request.WorkspaceRoleTaskInput
		wantErr bool
	}{
		{"agent 缺 UUID", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "agent"}, true},
		{"agent UUID 非法", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "agent", AgentUUID: "nope"}, true},
		{"agent 合法", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "agent", AgentUUID: "2b9a0f5e-3f3f-4c3e-9a3a-2f1c3c0e9d11"}, false},
		{"skill 缺 ID", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "skill"}, true},
		{"skill 合法", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "skill", SkillID: &skillID}, false},
		{"tool 缺菜单名", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "tool", MenuName: "  "}, true},
		{"tool 合法", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "tool", MenuName: "RecruitmentWorkspace"}, false},
		{"scheduled 缺关键词", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "scheduled"}, true},
		{"scheduled 合法", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "scheduled", TaskKeyword: "竞品"}, false},
		{"标题为空", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "   ", CapabilityType: "tool", MenuName: "X"}, true},
		{"未知类型", request.WorkspaceRoleTaskInput{AuthorityID: 1, Title: "x", CapabilityType: "other"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			task, err := buildRoleTask(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望报错，实际返回 %+v", task)
				}
				return
			}
			if err != nil {
				t.Fatalf("不期望报错: %v", err)
			}
			if !task.Enabled {
				t.Fatalf("未显式传 enabled 时应默认启用")
			}
		})
	}
}

func TestBuildRoleTask_EnabledFalseIsKept(t *testing.T) {
	disabled := false
	task, err := buildRoleTask(request.WorkspaceRoleTaskInput{
		AuthorityID: 1, Title: "x", CapabilityType: "tool", MenuName: "X", Enabled: &disabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	if task.Enabled {
		t.Fatal("enabled=false 应被保留")
	}
}
