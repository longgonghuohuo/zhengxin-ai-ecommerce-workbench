package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"gorm.io/gorm"
)

type annotationFixture struct {
	db          *gorm.DB
	scope       RequestScope
	profile     annotationModel.Profile
	version     annotationModel.PromptVersion
	sessionID   uuid.UUID
	userMessage uuid.UUID
	aiMessage   uuid.UUID
}

func setupMessageAnnotationFixture(t *testing.T) annotationFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&agentModel.AgentSession{}, &agentModel.AgentMessage{},
		&annotationModel.Profile{}, &annotationModel.Maintainer{}, &annotationModel.PromptVersion{},
		&annotationModel.SessionBinding{},
	); err != nil {
		t.Fatal(err)
	}
	// GVA_MODEL declares bigint IDs for the production database. SQLite does not
	// auto-increment that spelling, so this test-only table uses SQLite's exact
	// INTEGER PRIMARY KEY form to preserve the production identity semantics.
	if err := db.Exec(`
		CREATE TABLE annotation_agent_message_annotations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at datetime,
			updated_at datetime,
			deleted_at datetime,
			tenant_id integer NOT NULL,
			org_id integer NOT NULL,
			profile_id integer NOT NULL,
			version_id integer NOT NULL,
			session_id text NOT NULL,
			message_id text NOT NULL,
			user_message_id text,
			quote text,
			note text NOT NULL,
			assistant_snapshot text NOT NULL,
			user_snapshot text,
			created_by integer NOT NULL,
			updated_by integer
		)
	`).Error; err != nil {
		t.Fatal(err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	tenantID, orgID, userID := uint(101), uint(11), uint(9)
	agentUUID := uuid.New()
	profile := annotationModel.Profile{
		GVA_MODEL: global.GVA_MODEL{ID: 1}, TenantID: tenantID, OrgID: orgID,
		ManagedAgentUUID: agentUUID, SourceAgentUUID: uuid.New(), CreatedBy: userID,
	}
	version := annotationModel.PromptVersion{
		GVA_MODEL: global.GVA_MODEL{ID: 2}, TenantID: tenantID, ProfileID: profile.ID,
		VersionNo: 1, PromptContent: "secret", Status: annotationModel.PromptVersionStatusStable, CreatedBy: userID,
	}
	profile.StableVersionID = &version.ID
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&version).Error; err != nil {
		t.Fatal(err)
	}

	sessionID := uuid.New()
	if err := db.Create(&agentModel.AgentSession{
		SessionID: &sessionID, TenantID: &tenantID, OrgID: &orgID, CreatedBy: &userID, AgentUUID: &agentUUID,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&annotationModel.SessionBinding{
		SessionID: sessionID, TenantID: tenantID, ProfileID: profile.ID, VersionID: version.ID,
		UserID: userID, AgentUUID: agentUUID, BoundAt: time.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}

	userMessageID, aiMessageID := uuid.New(), uuid.New()
	userParts := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: "请给我一个方案"}}
	aiParts := agentModel.ChatMessageParts{{Type: schema.ChatMessagePartTypeText, Text: "第一段正确，第二段需要修改。"}}
	now := time.Now()
	if err := db.Create(&agentModel.AgentMessage{
		MessageID: userMessageID, SessionID: &sessionID, Role: schema.User, Content: &userParts, CreatedAt: now,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&agentModel.AgentMessage{
		MessageID: aiMessageID, SessionID: &sessionID, Role: schema.Assistant, Content: &aiParts, CreatedAt: now.Add(time.Second),
	}).Error; err != nil {
		t.Fatal(err)
	}
	return annotationFixture{
		db: db, scope: RequestScope{TenantID: tenantID, OrgID: orgID, UserID: userID},
		profile: profile, version: version, sessionID: sessionID, userMessage: userMessageID, aiMessage: aiMessageID,
	}
}

func TestCreateMessageAnnotationSnapshotsTurnAndAllowsMultiple(t *testing.T) {
	fixture := setupMessageAnnotationFixture(t)
	svc := MessageAnnotationService{}
	req := annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(),
		Quote: "第二段需要修改", Note: "这里应该给出具体步骤",
	}
	first, err := svc.Create(context.Background(), fixture.scope, req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if first.VersionID != fixture.version.ID || first.UserMessageID == nil || *first.UserMessageID != fixture.userMessage {
		t.Fatalf("annotation identity snapshot = %+v", first)
	}
	if first.UserSnapshot != "请给我一个方案" || first.AssistantSnapshot != "第一段正确，第二段需要修改。" {
		t.Fatalf("annotation turn snapshot = %+v", first)
	}

	second, err := svc.Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(), Note: "整条回复还可以更简洁",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatal("multiple annotations on one message should create distinct rows")
	}
	list, err := svc.ListOwn(context.Background(), fixture.scope, annotationRequest.OwnAnnotationSearch{MessageID: fixture.aiMessage.String()})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("own annotation count = %d, want 2", len(list))
	}
}

func TestMessageAnnotationRejectsInvalidTargetAndOwnership(t *testing.T) {
	fixture := setupMessageAnnotationFixture(t)
	svc := MessageAnnotationService{}
	if _, err := svc.Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.userMessage.String(), Note: "不能批注用户消息",
	}); err == nil {
		t.Fatal("annotating a user message should fail")
	}
	if _, err := svc.Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(), Quote: "不存在的原文", Note: "引用错误",
	}); err == nil {
		t.Fatal("quote outside assistant snapshot should fail")
	}

	created, err := svc.Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(), Note: "我的批注",
	})
	if err != nil {
		t.Fatal(err)
	}
	other := fixture.scope
	other.UserID = 99
	if _, err := svc.Update(context.Background(), other, annotationRequest.UpdateMessageAnnotationRequest{ID: created.ID, Note: "越权修改"}); err == nil {
		t.Fatal("another employee updated the annotation")
	}
	if err := svc.Delete(context.Background(), other, annotationRequest.DeleteMessageAnnotationRequest{ID: created.ID}); err == nil {
		t.Fatal("another employee deleted the annotation")
	}
}

func TestVersionFeedbackHidesConversationUntilOwnerPublishesIt(t *testing.T) {
	fixture := setupMessageAnnotationFixture(t)
	if err := fixture.db.Exec(`CREATE TABLE sys_users (id INTEGER PRIMARY KEY, tenant_id integer, nick_name text, username text, deleted_at datetime)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Exec("INSERT INTO sys_users (id, tenant_id, nick_name, username) VALUES (?, ?, ?, ?)", fixture.scope.UserID, fixture.scope.TenantID, "员工甲", "employee-a").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := (&MessageAnnotationService{}).Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(), Quote: "第二段需要修改", Note: "应该给出操作步骤",
	}); err != nil {
		t.Fatal(err)
	}
	search := annotationRequest.VersionFeedbackSearch{
		PageInfo: commonRequest.PageInfo{Page: 1, PageSize: 20}, ProfileID: fixture.profile.ID, VersionID: fixture.version.ID,
	}
	items, total, err := (&MessageAnnotationService{}).ListVersionFeedback(context.Background(), fixture.scope, search)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 || items[0].Note != "应该给出操作步骤" {
		t.Fatalf("unexpected private feedback: total=%d items=%+v", total, items)
	}
	if items[0].ConversationPublic || items[0].SessionID != nil || items[0].MessageID != nil || items[0].Quote != nil || items[0].AssistantSnapshot != nil || items[0].UserSnapshot != nil {
		t.Fatalf("private feedback leaked conversation fields: %+v", items[0])
	}
	if err := fixture.db.Model(&annotationModel.SessionBinding{}).Where("session_id = ?", fixture.sessionID).
		Update("visibility_scope", annotationModel.SessionVisibilityAgentMembers).Error; err != nil {
		t.Fatal(err)
	}
	items, _, err = (&MessageAnnotationService{}).ListVersionFeedback(context.Background(), fixture.scope, search)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || !items[0].ConversationPublic || items[0].SessionID == nil || items[0].MessageID == nil || items[0].Quote == nil || items[0].AssistantSnapshot == nil || items[0].UserSnapshot == nil {
		t.Fatalf("published feedback did not expose safe snapshots: %+v", items)
	}
}
