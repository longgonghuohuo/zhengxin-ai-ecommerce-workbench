package service

import (
	"context"
	"testing"

	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
)

func TestPublishedSessionRequiresOwnerOptInAndCurrentAgentAccess(t *testing.T) {
	fixture := setupMessageAnnotationFixture(t)
	if err := fixture.db.AutoMigrate(&agentModel.AgentOrgGrant{}, &agentModel.AgentMemberGrant{}); err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Exec(`CREATE TABLE sys_users (id INTEGER PRIMARY KEY, tenant_id integer, nick_name text, username text, deleted_at datetime)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Exec("INSERT INTO sys_users (id, tenant_id, nick_name, username) VALUES (?, ?, ?, ?)", fixture.scope.UserID, fixture.scope.TenantID, "员工甲", "employee-a").Error; err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Create(&agentModel.AgentOrgGrant{
		AgentUUID: fixture.profile.ManagedAgentUUID,
		OrgID:     fixture.scope.OrgID,
		CreatedBy: fixture.scope.UserID,
	}).Error; err != nil {
		t.Fatal(err)
	}

	peer := fixture.scope
	peer.UserID = 99
	svc := WorkspaceService{}
	if _, err := svc.GetPublishedSession(context.Background(), peer, fixture.sessionID.String()); err == nil {
		t.Fatal("private conversation must not be readable by another member")
	}

	if err := fixture.db.Model(&annotationModel.SessionBinding{}).
		Where("session_id = ?", fixture.sessionID).
		Update("visibility_scope", annotationModel.SessionVisibilityAgentMembers).Error; err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetPublishedSession(context.Background(), peer, fixture.sessionID.String())
	if err != nil {
		t.Fatal(err)
	}
	if got.ProfileID != fixture.profile.ID || got.VersionID != fixture.version.ID || got.VersionNo != 1 {
		t.Fatalf("published session identity = %+v", got)
	}
	if got.OwnerName != "员工甲" || len(got.Messages) != 2 {
		t.Fatalf("published session content = %+v", got)
	}
	if got.Messages[0].Content != "请给我一个方案" || got.Messages[1].Content != "第一段正确，第二段需要修改。" {
		t.Fatalf("published messages = %+v", got.Messages)
	}

	if err := fixture.db.Where("agent_uuid = ?", fixture.profile.ManagedAgentUUID).
		Delete(&agentModel.AgentOrgGrant{}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPublishedSession(context.Background(), peer, fixture.sessionID.String()); err == nil {
		t.Fatal("former member must lose access to a published conversation")
	}
}

func TestWorkspaceSessionsOnlyReturnsCurrentUsersConversationsWithVersion(t *testing.T) {
	fixture := setupMessageAnnotationFixture(t)
	title := "我的客服对话"
	if err := fixture.db.Model(&agentModel.AgentSession{}).
		Where("session_id = ?", fixture.sessionID).
		Update("title", title).Error; err != nil {
		t.Fatal(err)
	}

	items, err := (&WorkspaceService{}).ListSessions(context.Background(), fixture.scope, fixture.profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("workspace sessions = %d, want 1", len(items))
	}
	if items[0].SessionID != fixture.sessionID || items[0].Title != title || items[0].VersionNo != 1 {
		t.Fatalf("workspace session metadata = %+v", items[0])
	}
	if items[0].VisibilityScope != annotationModel.SessionVisibilityPrivate {
		t.Fatalf("blank legacy visibility should render private, got %q", items[0].VisibilityScope)
	}
}
