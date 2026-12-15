package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"gorm.io/gorm"
)

func setupSessionBindingTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&agentModel.AgentSession{},
		&annotationModel.Profile{},
		&annotationModel.PromptVersion{},
		&annotationModel.GrayAssignment{},
		&annotationModel.SessionBinding{},
	); err != nil {
		t.Fatalf("migrate session binding models: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func createBindingFixture(t *testing.T, db *gorm.DB, tenantID, orgID, userID uint) (annotationModel.Profile, annotationModel.PromptVersion, annotationModel.PromptVersion, uuid.UUID) {
	t.Helper()
	agentUUID := uuid.New()
	profile := annotationModel.Profile{
		GVA_MODEL: global.GVA_MODEL{ID: tenantID},
		TenantID:  tenantID, OrgID: orgID, ManagedAgentUUID: agentUUID, SourceAgentUUID: uuid.New(),
		CreatedBy: userID,
	}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	stable := annotationModel.PromptVersion{
		GVA_MODEL: global.GVA_MODEL{ID: tenantID*10 + 1},
		TenantID:  tenantID, ProfileID: profile.ID, VersionNo: 1, PromptContent: "stable prompt",
		Status: annotationModel.PromptVersionStatusStable, CreatedBy: userID,
	}
	gray := annotationModel.PromptVersion{
		GVA_MODEL: global.GVA_MODEL{ID: tenantID*10 + 2},
		TenantID:  tenantID, ProfileID: profile.ID, VersionNo: 2, PromptContent: "gray prompt",
		Status: annotationModel.PromptVersionStatusGray, CreatedBy: userID,
	}
	if err := db.Create(&stable).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&gray).Error; err != nil {
		t.Fatal(err)
	}
	profile.StableVersionID = &stable.ID
	profile.GrayVersionID = &gray.ID
	if err := db.Save(&profile).Error; err != nil {
		t.Fatal(err)
	}
	return profile, stable, gray, agentUUID
}

func createOwnedManagedSession(t *testing.T, db *gorm.DB, tenantID, orgID, userID uint, agentUUID uuid.UUID) uuid.UUID {
	t.Helper()
	sessionID := uuid.New()
	session := agentModel.AgentSession{
		SessionID: &sessionID, TenantID: &tenantID, OrgID: &orgID, CreatedBy: &userID, AgentUUID: &agentUUID,
	}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	return sessionID
}

func TestResolveRuntimePromptUsesStableAndKeepsExistingBinding(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	profile, stable, gray, agentUUID := createBindingFixture(t, db, 101, 11, 9)
	sessionID := createOwnedManagedSession(t, db, 101, 11, 9, agentUUID)

	svc := SessionBindingService{}
	input := RuntimePromptInput{SessionID: sessionID.String(), AgentUUID: agentUUID.String(), TenantID: 101, UserID: 9, OrgID: 11}
	got, err := svc.ResolveRuntimePrompt(context.Background(), input)
	if err != nil {
		t.Fatalf("ResolveRuntimePrompt() error = %v", err)
	}
	if !got.Matched || got.VersionID != stable.ID || got.Prompt != "stable prompt" {
		t.Fatalf("stable resolution = %+v", got)
	}

	if err := db.Create(&annotationModel.GrayAssignment{TenantID: 101, ProfileID: profile.ID, VersionID: gray.ID, OrgNodeID: 11, UserID: 9, CreatedBy: 9}).Error; err != nil {
		t.Fatal(err)
	}
	got, err = svc.ResolveRuntimePrompt(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if got.VersionID != stable.ID || got.Prompt != "stable prompt" {
		t.Fatalf("existing session binding changed after gray assignment: %+v", got)
	}
}

func TestNewSessionBindingDefaultsToPrivateVisibility(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	_, _, _, agentUUID := createBindingFixture(t, db, 111, 12, 10)
	sessionID := createOwnedManagedSession(t, db, 111, 12, 10, agentUUID)

	if _, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: sessionID.String(), AgentUUID: agentUUID.String(), TenantID: 111, UserID: 10, OrgID: 12,
	}); err != nil {
		t.Fatal(err)
	}

	var binding annotationModel.SessionBinding
	if err := db.Where("session_id = ?", sessionID).First(&binding).Error; err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(binding)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"visibilityScope":"private"`) {
		t.Fatalf("new binding payload = %s, want private visibility", payload)
	}
}

func TestResolveRuntimePromptUsesGrayForAssignedEmployee(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	profile, _, gray, agentUUID := createBindingFixture(t, db, 202, 22, 19)
	if err := db.Create(&annotationModel.GrayAssignment{TenantID: 202, ProfileID: profile.ID, VersionID: gray.ID, OrgNodeID: 22, UserID: 19, CreatedBy: 19}).Error; err != nil {
		t.Fatal(err)
	}
	sessionID := createOwnedManagedSession(t, db, 202, 22, 19, agentUUID)

	got, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: sessionID.String(), AgentUUID: agentUUID.String(), TenantID: 202, UserID: 19, OrgID: 22,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matched || got.VersionID != gray.ID || got.Prompt != "gray prompt" {
		t.Fatalf("gray resolution = %+v", got)
	}
}

func TestResolveRuntimePromptRejectsSessionIdentityMismatch(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	_, _, _, agentUUID := createBindingFixture(t, db, 303, 33, 29)
	sessionID := createOwnedManagedSession(t, db, 303, 33, 29, agentUUID)

	_, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: sessionID.String(), AgentUUID: agentUUID.String(), TenantID: 303, UserID: 999, OrgID: 33,
	})
	if err == nil {
		t.Fatal("session owner mismatch should fail")
	}
}

func TestResolveRuntimePromptIgnoresOrdinaryAgent(t *testing.T) {
	setupSessionBindingTestDB(t)
	got, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: uuid.NewString(), AgentUUID: uuid.NewString(), TenantID: 404, UserID: 39, OrgID: 44,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Matched {
		t.Fatalf("ordinary agent unexpectedly matched: %+v", got)
	}
}

func TestResolveRuntimePromptIgnoresEmptyDefaultAgent(t *testing.T) {
	previous := global.GVA_DB
	global.GVA_DB = nil
	t.Cleanup(func() { global.GVA_DB = previous })

	got, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{})
	if err != nil {
		t.Fatalf("ResolveRuntimePrompt() error = %v", err)
	}
	if got.Matched || got.Prompt != "" {
		t.Fatalf("empty default agent unexpectedly matched: %+v", got)
	}
}

func TestGetSessionContextDoesNotExposePrompt(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	_, stable, _, agentUUID := createBindingFixture(t, db, 505, 55, 49)
	sessionID := createOwnedManagedSession(t, db, 505, 55, 49, agentUUID)
	if err := db.Create(&annotationModel.SessionBinding{
		SessionID: sessionID, TenantID: 505, ProfileID: 505, VersionID: stable.ID,
		UserID: 49, AgentUUID: agentUUID,
	}).Error; err != nil {
		t.Fatal(err)
	}

	got, err := (&SessionBindingService{}).GetSessionContext(context.Background(), RequestScope{
		TenantID: 505, OrgID: 55, UserID: 49,
	}, sessionID.String())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.VersionID != stable.ID || got.VersionNo != 1 {
		t.Fatalf("session context = %+v", got)
	}
	payload, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "stable prompt") || strings.Contains(string(payload), "prompt") {
		t.Fatalf("employee session context leaked prompt data: %s", payload)
	}
}

func TestOnlyConversationOwnerCanPublishConversation(t *testing.T) {
	db := setupSessionBindingTestDB(t)
	profile, stable, _, agentUUID := createBindingFixture(t, db, 606, 66, 59)
	sessionID := createOwnedManagedSession(t, db, 606, 66, 59, agentUUID)
	if err := db.Create(&annotationModel.SessionBinding{
		SessionID: sessionID, TenantID: 606, ProfileID: profile.ID, VersionID: stable.ID,
		UserID: 59, AgentUUID: agentUUID, VisibilityScope: annotationModel.SessionVisibilityPrivate,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := SessionBindingService{}
	if err := svc.UpdateVisibility(context.Background(), RequestScope{TenantID: 606, OrgID: 66, UserID: 99}, annotationRequest.UpdateSessionVisibilityRequest{
		SessionID: sessionID.String(), VisibilityScope: annotationModel.SessionVisibilityAgentMembers,
	}); err == nil {
		t.Fatal("non-owner must not publish another employee's conversation")
	}
	if err := svc.UpdateVisibility(context.Background(), RequestScope{TenantID: 606, OrgID: 66, UserID: 59}, annotationRequest.UpdateSessionVisibilityRequest{
		SessionID: sessionID.String(), VisibilityScope: annotationModel.SessionVisibilityAgentMembers,
	}); err != nil {
		t.Fatal(err)
	}
	var stored annotationModel.SessionBinding
	if err := db.Where("session_id = ?", sessionID).First(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.VisibilityScope != annotationModel.SessionVisibilityAgentMembers || stored.VisibilityUpdatedBy != 59 || stored.VisibilityUpdatedAt == nil {
		t.Fatalf("unexpected visibility state: %+v", stored)
	}
}
