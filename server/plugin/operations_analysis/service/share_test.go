package service

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
)

func TestSnapshotVisibleMessagesRemovesHiddenAndToolData(t *testing.T) {
	userContent := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: "商品背景"}}
	toolContent := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: "secret tool output"}}
	reasoning := "hidden chain of thought"
	messages := []agentModel.AgentMessage{
		{Role: schema.User, Content: &userContent, ReasoningContent: &reasoning},
		{Role: schema.Tool, Content: &toolContent},
	}

	got, err := snapshotVisibleMessages(messages)
	if err != nil {
		t.Fatalf("snapshotVisibleMessages() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("snapshotVisibleMessages() len = %d, want 1 visible message", len(got))
	}
	encoded := string(got[0].Content)
	if !strings.Contains(encoded, "商品背景") {
		t.Fatalf("visible content missing: %s", encoded)
	}
	if strings.Contains(encoded, reasoning) || strings.Contains(encoded, "secret tool output") {
		t.Fatalf("hidden data leaked into snapshot: %s", encoded)
	}
}

func TestProjectShareFiltersOtherUsersAndImportIsIdempotent(t *testing.T) {
	db := setupTeamDB(t)
	if err := db.AutoMigrate(&agentModel.AgentMessage{}, &model.Share{}, &model.ShareImport{}); err != nil {
		t.Fatal(err)
	}
	seedClaude47(t, db)
	ctx := context.Background()
	team := TeamService{}
	project, err := team.CreateProject(ctx, 11, 7, request.CreateProject{Name: "洗地机分析", Description: "分享测试"})
	if err != nil {
		t.Fatal(err)
	}
	members, err := team.GetTeam(ctx, 11, project.ID)
	if err != nil {
		t.Fatal(err)
	}
	var leaderUUID string
	for _, member := range members {
		if member.MemberKey == "leader" {
			leaderUUID = member.AgentUUID
			break
		}
	}
	if leaderUUID == "" {
		t.Fatal("leader missing")
	}
	ownedSession, err := agentService.Service.ManagedProject.CreateConversation(ctx, 11, 3, 7, project.ID, leaderUUID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := agentService.Service.ManagedProject.CreateConversation(ctx, 11, 3, 8, project.ID, leaderUUID); err != nil {
		t.Fatal(err)
	}
	ownedID := uuid.MustParse(ownedSession)
	content := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: "仅分享者可见"}}
	message := agentModel.AgentMessage{MessageID: uuid.New(), SessionID: &ownedID, Role: schema.User, Content: &content}
	if err := db.Create(&message).Error; err != nil {
		t.Fatal(err)
	}

	shares := ShareService{}
	item, err := shares.CreateProjectShare(ctx, 11, 3, 7, request.CreateProjectShare{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	// A pre-upgrade snapshot has no includeConversations marker and must still import.
	var legacyShare model.Share
	if err := db.First(&legacyShare, item.ID).Error; err != nil {
		t.Fatal(err)
	}
	var legacyFields map[string]json.RawMessage
	if err := json.Unmarshal(legacyShare.Snapshot, &legacyFields); err != nil {
		t.Fatal(err)
	}
	delete(legacyFields, "includeConversations")
	legacyRaw, err := json.Marshal(legacyFields)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&legacyShare).Update("snapshot", string(legacyRaw)).Error; err != nil {
		t.Fatal(err)
	}
	preview, err := shares.GetSharePreview(ctx, 9, item.Token)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Conversations) != 1 {
		t.Fatalf("shared conversations = %d, want only owner's one conversation", len(preview.Conversations))
	}
	first, err := shares.ImportShare(ctx, 4, 22, 9, item.Token)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Imported || first.ProjectID == 0 || first.SessionID == "" || first.MemberKey != "leader" {
		t.Fatalf("unexpected first import result: %+v", first)
	}
	second, err := shares.ImportShare(ctx, 4, 22, 9, item.Token)
	if err != nil {
		t.Fatal(err)
	}
	if second.Imported || second.ProjectID != first.ProjectID || second.SessionID != first.SessionID {
		t.Fatalf("idempotent import mismatch: first=%+v second=%+v", first, second)
	}
	var importedSession agentModel.AgentSession
	if err := db.Where("session_id = ?", first.SessionID).First(&importedSession).Error; err != nil {
		t.Fatal(err)
	}
	if importedSession.OrgID == nil || *importedSession.OrgID != 22 || importedSession.TenantID == nil || *importedSession.TenantID != 4 || importedSession.CreatedBy == nil || *importedSession.CreatedBy != 9 {
		t.Fatalf("imported session ownership mismatch: %+v", importedSession)
	}
}

func TestProjectShareConversationChoice(t *testing.T) {
	for _, tc := range []struct {
		name, option      string
		wantConversations int
	}{
		{"legacy omitted", "", 1},
		{"legacy null", `,"includeConversations":null`, 1},
		{"explicit full", `,"includeConversations":true`, 1},
		{"configuration only", `,"includeConversations":false`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTeamDB(t)
			if err := db.AutoMigrate(&agentModel.AgentMessage{}, &model.Share{}, &model.ShareImport{}); err != nil {
				t.Fatal(err)
			}
			seedClaude47(t, db)
			ctx := context.Background()
			team := TeamService{}
			project, err := team.CreateProject(ctx, 11, 7, request.CreateProject{Name: "分享配置", Description: "项目说明"})
			if err != nil {
				t.Fatal(err)
			}
			members, err := team.GetTeam(ctx, 11, project.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, member := range members {
				if err := team.UpdateConfig(ctx, 11, 7, request.UpdateMemberConfig{ProjectID: project.ID, MemberKey: member.MemberKey, SystemPrompt: "  专属指令\n" + member.MemberKey, ModelID: member.ModelID}); err != nil {
					t.Fatal(err)
				}
			}
			owned, err := team.CreateConversation(ctx, 11, 3, 7, request.MemberQuery{ProjectID: project.ID, MemberKey: "leader"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := team.CreateConversation(ctx, 11, 3, 8, request.MemberQuery{ProjectID: project.ID, MemberKey: "leader"}); err != nil {
				t.Fatal(err)
			}
			title := "PRIVATE-CONVERSATION-TITLE"
			if err := db.Model(&agentModel.AgentSession{}).Where("session_id = ?", owned).Update("title", title).Error; err != nil {
				t.Fatal(err)
			}
			sid := uuid.MustParse(owned)
			secret := "PRIVATE-CHAT-AND-ATTACHMENT https://example.invalid/private-image.png"
			content := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: secret}}
			if err := db.Create(&agentModel.AgentMessage{MessageID: uuid.New(), SessionID: &sid, Role: schema.User, Content: &content}).Error; err != nil {
				t.Fatal(err)
			}
			var req request.CreateProjectShare
			if err := json.Unmarshal([]byte(fmt.Sprintf(`{"projectID":%d%s}`, project.ID, tc.option)), &req); err != nil {
				t.Fatal(err)
			}
			shares := ShareService{}
			item, err := shares.CreateProjectShare(ctx, 11, 3, 7, req)
			if err != nil {
				t.Fatal(err)
			}
			var stored model.Share
			if err := db.First(&stored, item.ID).Error; err != nil {
				t.Fatal(err)
			}
			var snapshot model.ShareSnapshot
			if err := json.Unmarshal(stored.Snapshot, &snapshot); err != nil {
				t.Fatal(err)
			}
			if len(snapshot.Members) != len(members) || snapshot.Conversations == nil || len(snapshot.Conversations) != tc.wantConversations {
				t.Fatalf("snapshot members=%d conversations=%+v", len(snapshot.Members), snapshot.Conversations)
			}
			if tc.wantConversations == 0 && (strings.Contains(string(stored.Snapshot), title) || strings.Contains(string(stored.Snapshot), secret)) {
				t.Fatal("conversation content leaked into stored configuration share")
			}
			preview, err := shares.GetSharePreview(ctx, 9, item.Token)
			if err != nil {
				t.Fatal(err)
			}
			if preview.IncludeConversations == nil || *preview.IncludeConversations != (tc.wantConversations > 0) || preview.Project.ConversationCount != tc.wantConversations || len(preview.Conversations) != tc.wantConversations {
				t.Fatalf("incorrect preview: %+v", preview)
			}
			imported, err := shares.ImportShare(ctx, 4, 22, 9, item.Token)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantConversations == 0 && (imported.SessionID != "" || imported.MemberKey != "") {
				t.Fatalf("configuration import invented a session: %+v", imported)
			}
			var sessionCount, messageCount int64
			if err := db.Model(&agentModel.AgentSession{}).Where("project_id = ?", imported.ProjectID).Count(&sessionCount).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&agentModel.AgentMessage{}).Count(&messageCount).Error; err != nil {
				t.Fatal(err)
			}
			if sessionCount != int64(tc.wantConversations) || messageCount != int64(1+tc.wantConversations) {
				t.Fatalf("imported sessions=%d total messages=%d", sessionCount, messageCount)
			}
			for _, member := range snapshot.Members {
				config, err := team.GetConfig(ctx, 22, member.MemberKey, imported.ProjectID)
				if err != nil {
					t.Fatal(err)
				}
				if config.SystemPrompt != member.SystemPrompt || !reflect.DeepEqual(config.ModelID, member.ModelID) {
					t.Fatalf("configuration changed for %s: %+v", member.MemberKey, config)
				}
			}
			repeated, err := shares.ImportShare(ctx, 4, 22, 9, item.Token)
			if err != nil {
				t.Fatal(err)
			}
			if repeated.Imported || repeated.ProjectID != imported.ProjectID {
				t.Fatalf("duplicate import: %+v", repeated)
			}
			if _, err := shares.CreateProjectShare(ctx, 99, 3, 7, req); err == nil {
				t.Fatal("cross-organization share accepted")
			}
		})
	}
}

func TestValidateShareStateRejectsRevokedAndExpired(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)
	revoked := now
	for _, test := range []struct {
		name  string
		share model.Share
		want  string
	}{
		{name: "active", share: model.Share{ExpiresAt: &future}},
		{name: "expired", share: model.Share{ExpiresAt: &past}, want: "已过期"},
		{name: "revoked", share: model.Share{ExpiresAt: &future, RevokedAt: &revoked}, want: "已撤销"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateShareState(test.share, now)
			if test.want == "" && err != nil {
				t.Fatalf("validateShareState() error = %v", err)
			}
			if test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("validateShareState() error = %v, want containing %q", err, test.want)
			}
		})
	}
}
