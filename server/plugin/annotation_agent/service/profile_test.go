package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"gorm.io/gorm"
)

func setupProfilePermissionTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&annotationModel.Profile{}, &annotationModel.Maintainer{}); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TABLE sys_users (id INTEGER PRIMARY KEY, tenant_id integer NOT NULL, deleted_at datetime)`,
		`CREATE TABLE org_organizational_user (user_id integer NOT NULL, authority_id integer)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	profile := annotationModel.Profile{
		GVA_MODEL: global.GVA_MODEL{ID: 1}, TenantID: 101, OrgID: 11,
		ManagedAgentUUID: uuid.New(), SourceAgentUUID: uuid.New(), CreatedBy: 1,
	}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`INSERT INTO sys_users (id, tenant_id) VALUES (9, 101), (10, 202), (11, 101)`,
		`INSERT INTO org_organizational_user (user_id, authority_id) VALUES (9, 8881), (10, 8881), (11, 9527)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestSetMaintainersOnlyAcceptsCurrentTenantManagers(t *testing.T) {
	db := setupProfilePermissionTestDB(t)
	scope := RequestScope{TenantID: 101, OrgID: 11, UserID: 1, CanManageProfile: true}
	svc := ProfileService{}

	if err := svc.SetMaintainers(context.Background(), scope, 1, []uint{9}); err != nil {
		t.Fatalf("current tenant manager should be accepted: %v", err)
	}
	var count int64
	if err := db.Model(&annotationModel.Maintainer{}).Where("tenant_id = ? AND user_id = ?", 101, 9).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("maintainer count = %d, want 1", count)
	}
	if err := svc.SetMaintainers(context.Background(), scope, 1, []uint{10}); err == nil {
		t.Fatal("cross-tenant manager should be rejected")
	}
	if err := svc.SetMaintainers(context.Background(), scope, 1, []uint{11}); err == nil {
		t.Fatal("ordinary employee should be rejected")
	}
}

func TestProfileAllowsMultipleRowsPerTenant(t *testing.T) {
	db := setupProfilePermissionTestDB(t)
	second := annotationModel.Profile{
		TenantID: 101, OrgID: 11,
		ManagedAgentUUID: uuid.New(), SourceAgentUUID: uuid.New(), CreatedBy: 9,
	}
	if err := db.Create(&second).Error; err != nil {
		t.Fatalf("creating a second annotation-agent profile in one tenant failed: %v", err)
	}

	var count int64
	if err := db.Model(&annotationModel.Profile{}).Where("tenant_id = ?", 101).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("profile count for tenant = %d, want 2", count)
	}
}

func TestOrdinaryEmployeeCanCreateMultipleProfilesWithAllMemberDefault(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&agentModel.Agent{}, &agentModel.AgentOrgGrant{}, &agentModel.AgentMemberGrant{},
	); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TABLE annotation_agent_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime,
			tenant_id integer NOT NULL, org_id integer NOT NULL, managed_agent_uuid text NOT NULL,
			source_agent_uuid text NOT NULL, stable_version_id integer, gray_version_id integer,
			created_by integer NOT NULL, updated_by integer, activated_at datetime NOT NULL, disabled_at datetime
		)`,
		`CREATE TABLE annotation_agent_prompt_versions (
			id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime,
			tenant_id integer NOT NULL, profile_id integer NOT NULL, version_no integer NOT NULL,
			parent_version_id integer, prompt_content text NOT NULL, status text NOT NULL, change_reason text,
			created_by integer NOT NULL, updated_by integer, frozen_at datetime, published_at datetime, retired_at datetime
		)`,
		`CREATE TABLE annotation_agent_version_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime,
			tenant_id integer NOT NULL, profile_id integer NOT NULL, version_id integer NOT NULL, action text NOT NULL,
			reason text, operator_id integer NOT NULL, from_version_id integer, to_version_id integer, scope_snapshot text
		)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	llmID := uint(3)
	sourceName := "来源智能体"
	source := &agentModel.Agent{UUID: uuid.New(), Name: &sourceName, LlmID: &llmID}
	scope := RequestScope{
		TenantID: 101, OrgID: 11, UserID: 9, AuthorityID: 9527, AccessibleOrgIDs: []uint{11},
	}
	svc := ProfileService{}
	for _, name := range []string{"客服批注助手", "销售批注助手"} {
		profile, version, err := svc.CreateProfile(context.Background(), CreateProfileInput{
			Scope: scope, Source: source, Name: name, PromptContent: "你是一名专业助手。",
			VisibilityScope: annotationRequest.ProfileVisibilityAll, OrgNodeID: 11,
		})
		if err != nil {
			t.Fatalf("ordinary employee create %s failed: %v", name, err)
		}
		if version.ProfileID != profile.ID || version.VersionNo != 1 {
			t.Fatalf("invalid created profile/version: profile=%+v version=%+v", profile, version)
		}
	}
	var profiles, orgGrants, memberGrants int64
	if err := db.Model(&annotationModel.Profile{}).Where("tenant_id = ?", 101).Count(&profiles).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&agentModel.AgentOrgGrant{}).Where("org_id = ?", 11).Count(&orgGrants).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&agentModel.AgentMemberGrant{}).Where("org_node_id = ?", 11).Count(&memberGrants).Error; err != nil {
		t.Fatal(err)
	}
	if profiles != 2 || orgGrants != 2 || memberGrants != 0 {
		t.Fatalf("all-member defaults profiles=%d orgGrants=%d memberGrants=%d", profiles, orgGrants, memberGrants)
	}
}

func TestGetEntryContextOnlyReturnsManagedUUIDToAuthorizedUsers(t *testing.T) {
	db := setupProfilePermissionTestDB(t)
	if err := db.AutoMigrate(&agentModel.AgentOrgGrant{}, &agentModel.AgentMemberGrant{}); err != nil {
		t.Fatal(err)
	}
	var profile annotationModel.Profile
	if err := db.Where("tenant_id = ?", 101).First(&profile).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&agentModel.AgentMemberGrant{
		AgentUUID: profile.ManagedAgentUUID, OrgNodeID: 11, UserID: 9, CreatedBy: 1,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&agentModel.AgentOrgGrant{
		AgentUUID: profile.ManagedAgentUUID, OrgID: 11, CreatedBy: 1,
	}).Error; err != nil {
		t.Fatal(err)
	}

	svc := ProfileService{}
	selected, err := svc.GetEntryContext(context.Background(), RequestScope{
		TenantID: 101, OrgID: 11, UserID: 9, AuthorityID: 9527,
	})
	if err != nil {
		t.Fatalf("selected employee entry failed: %v", err)
	}
	if !selected.Configured || !selected.Authorized || selected.ManagedAgentUUID == nil {
		t.Fatalf("selected employee entry = %#v, want configured and authorized with UUID", selected)
	}

	unselected, err := svc.GetEntryContext(context.Background(), RequestScope{
		TenantID: 101, OrgID: 11, UserID: 11, AuthorityID: 9527,
	})
	if err != nil {
		t.Fatalf("unselected employee entry failed: %v", err)
	}
	if !unselected.Configured || unselected.Authorized || unselected.ManagedAgentUUID != nil {
		t.Fatalf("unselected employee entry = %#v, want configured without authorization or UUID", unselected)
	}

	manager, err := svc.GetEntryContext(context.Background(), RequestScope{
		TenantID: 101, OrgID: 11, UserID: 1, AuthorityID: 8881, CanManageProfile: true,
	})
	if err != nil {
		t.Fatalf("manager entry failed: %v", err)
	}
	if !manager.CanManage || !manager.Authorized || manager.ManagedAgentUUID == nil {
		t.Fatalf("manager entry = %#v, want management and chat access", manager)
	}
}

func TestGetEntryContextReturnsSetupStateWithoutProfile(t *testing.T) {
	db := setupProfilePermissionTestDB(t)
	if err := db.Where("tenant_id = ?", 101).Delete(&annotationModel.Profile{}).Error; err != nil {
		t.Fatal(err)
	}

	entry, err := (&ProfileService{}).GetEntryContext(context.Background(), RequestScope{
		TenantID: 101, OrgID: 11, UserID: 1, AuthorityID: 888, IsSuperAdmin: true, CanManageProfile: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Configured || entry.Authorized || entry.ManagedAgentUUID != nil || !entry.CanManage {
		t.Fatalf("setup entry = %#v, want unconfigured manager state", entry)
	}
}
