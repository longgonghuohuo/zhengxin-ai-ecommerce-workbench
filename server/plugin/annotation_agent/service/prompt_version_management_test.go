package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"gorm.io/gorm"
)

func setupPromptDeploymentFixture(t *testing.T) (*gorm.DB, RequestScope, annotationModel.Profile, annotationModel.PromptVersion, annotationModel.PromptVersion) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&annotationModel.Profile{}, &annotationModel.PromptVersion{},
		&agentModel.AgentSession{}, &annotationModel.SessionBinding{},
	); err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`CREATE TABLE agent_org_grant (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, agent_uuid text NOT NULL, org_id integer NOT NULL, created_by integer)`,
		`CREATE TABLE agent_member_grant (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, org_node_id integer NOT NULL, user_id integer NOT NULL, agent_uuid text NOT NULL, created_by integer)`,
		`CREATE TABLE annotation_agent_gray_assignments (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, tenant_id integer NOT NULL, profile_id integer NOT NULL, version_id integer NOT NULL, org_node_id integer NOT NULL, user_id integer NOT NULL, created_by integer NOT NULL)`,
		`CREATE TABLE annotation_agent_version_events (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, tenant_id integer NOT NULL, profile_id integer NOT NULL, version_id integer NOT NULL, action text NOT NULL, reason text, operator_id integer NOT NULL, from_version_id integer, to_version_id integer, scope_snapshot text)`,
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	stableID := uint(10)
	agentUUID := uuid.New()
	profile := annotationModel.Profile{
		GVA_MODEL: global.GVA_MODEL{ID: 1}, TenantID: 707, OrgID: 77,
		ManagedAgentUUID: agentUUID, SourceAgentUUID: uuid.New(), StableVersionID: &stableID,
		CreatedBy: 7, ActivatedAt: time.Now(),
	}
	stable := annotationModel.PromptVersion{
		GVA_MODEL: global.GVA_MODEL{ID: stableID}, TenantID: 707, ProfileID: 1, VersionNo: 1,
		PromptContent: "v1 stable", Status: annotationModel.PromptVersionStatusStable, CreatedBy: 7,
	}
	draft := annotationModel.PromptVersion{
		GVA_MODEL: global.GVA_MODEL{ID: 11}, TenantID: 707, ProfileID: 1, VersionNo: 2,
		PromptContent: "v2 gray", Status: annotationModel.PromptVersionStatusDraft, CreatedBy: 7,
	}
	for _, value := range []any{&profile, &stable, &draft, &agentModel.AgentOrgGrant{
		OrgID: 77, AgentUUID: agentUUID, CreatedBy: 7,
	}, &agentModel.AgentMemberGrant{
		OrgNodeID: 77, UserID: 7, AgentUUID: agentUUID, CreatedBy: 7,
	}} {
		if err := db.Create(value).Error; err != nil {
			t.Fatal(err)
		}
	}
	scope := RequestScope{TenantID: 707, OrgID: 77, UserID: 7, IsSuperAdmin: true, AccessibleOrgIDs: []uint{77}}
	return db, scope, profile, stable, draft
}

func TestPromptDeploymentFreezesGrayAndKeepsExistingSessionsBound(t *testing.T) {
	db, scope, profile, stable, draft := setupPromptDeploymentFixture(t)
	oldSessionID := createOwnedManagedSession(t, db, scope.TenantID, scope.OrgID, scope.UserID, profile.ManagedAgentUUID)
	if err := db.Create(&annotationModel.SessionBinding{
		SessionID: oldSessionID, TenantID: scope.TenantID, ProfileID: profile.ID,
		VersionID: stable.ID, UserID: scope.UserID, AgentUUID: profile.ManagedAgentUUID, BoundAt: time.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}

	svc := PromptVersionService{}
	if err := svc.StartGray(context.Background(), scope, annotationRequest.StartPromptGrayRequest{
		ProfileID: profile.ID, VersionID: draft.ID, Members: []annotationRequest.GrayMember{{OrgNodeID: scope.OrgID, UserID: scope.UserID}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateDraft(context.Background(), scope, annotationRequest.UpdatePromptDraftRequest{
		ProfileID: profile.ID, ID: draft.ID, PromptContent: "must not change",
	}); err == nil {
		t.Fatal("gray prompt remained editable")
	}
	if err := svc.Publish(context.Background(), scope, annotationRequest.PromptVersionActionRequest{ProfileID: profile.ID, VersionID: draft.ID}); err != nil {
		t.Fatal(err)
	}

	oldResolution, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: oldSessionID.String(), AgentUUID: profile.ManagedAgentUUID.String(),
		TenantID: scope.TenantID, OrgID: scope.OrgID, UserID: scope.UserID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if oldResolution.VersionID != stable.ID || oldResolution.Prompt != "v1 stable" {
		t.Fatalf("old session drifted after publish: %+v", oldResolution)
	}
	newSessionID := createOwnedManagedSession(t, db, scope.TenantID, scope.OrgID, scope.UserID, profile.ManagedAgentUUID)
	newResolution, err := (&SessionBindingService{}).ResolveRuntimePrompt(context.Background(), RuntimePromptInput{
		SessionID: newSessionID.String(), AgentUUID: profile.ManagedAgentUUID.String(),
		TenantID: scope.TenantID, OrgID: scope.OrgID, UserID: scope.UserID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if newResolution.VersionID != draft.ID || newResolution.Prompt != "v2 gray" {
		t.Fatalf("new session did not use published version: %+v", newResolution)
	}

	var storedStable, storedDraft annotationModel.PromptVersion
	if err := db.First(&storedStable, stable.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&storedDraft, draft.ID).Error; err != nil {
		t.Fatal(err)
	}
	if storedStable.Status != annotationModel.PromptVersionStatusRetired || storedDraft.Status != annotationModel.PromptVersionStatusStable {
		t.Fatalf("published statuses old=%s new=%s", storedStable.Status, storedDraft.Status)
	}
}

func TestStartGrayRejectsDuplicateUserAcrossOrganizations(t *testing.T) {
	_, scope, profile, _, draft := setupPromptDeploymentFixture(t)
	err := (&PromptVersionService{}).StartGray(context.Background(), scope, annotationRequest.StartPromptGrayRequest{
		ProfileID: profile.ID, VersionID: draft.ID,
		Members: []annotationRequest.GrayMember{
			{OrgNodeID: 77, UserID: 7},
			{OrgNodeID: 88, UserID: 7},
		},
	})
	if err == nil {
		t.Fatal("the same employee must not appear twice in one gray cohort")
	}
}

func TestStartGrayRejectsOrganizationOutsideManagerScope(t *testing.T) {
	_, scope, profile, _, draft := setupPromptDeploymentFixture(t)
	err := (&PromptVersionService{}).StartGray(context.Background(), scope, annotationRequest.StartPromptGrayRequest{
		ProfileID: profile.ID, VersionID: draft.ID,
		Members: []annotationRequest.GrayMember{{OrgNodeID: 88, UserID: 7}},
	})
	if err == nil {
		t.Fatal("manager must not assign gray users outside the accessible organization scope")
	}
}

func TestRetireRejectsCurrentStableVersion(t *testing.T) {
	_, scope, profile, stable, _ := setupPromptDeploymentFixture(t)
	err := (&PromptVersionService{}).Retire(context.Background(), scope, annotationRequest.PromptVersionActionRequest{ProfileID: profile.ID, VersionID: stable.ID})
	if err == nil {
		t.Fatal("the current stable version must remain available until publish or rollback replaces it")
	}
}
