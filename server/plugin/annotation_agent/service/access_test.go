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
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

func setupAccessTestDB(t *testing.T) (*gorm.DB, annotationModel.Profile) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&annotationModel.Profile{}, &orgModel.OrgOrganizationalUser{}); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TABLE agent_org_grant (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, agent_uuid text NOT NULL, org_id integer NOT NULL, created_by integer)`,
		`CREATE UNIQUE INDEX idx_test_agent_org_grant ON agent_org_grant(agent_uuid, org_id)`,
		`CREATE TABLE agent_member_grant (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime, org_node_id integer NOT NULL, user_id integer NOT NULL, agent_uuid text NOT NULL, created_by integer)`,
		`CREATE UNIQUE INDEX idx_test_agent_member_grant ON agent_member_grant(org_node_id, user_id, agent_uuid)`,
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
	for _, userID := range []uint{9, 10, 88} {
		orgID := uint(22)
		if err := db.Create(&orgModel.OrgOrganizationalUser{OrgID: &orgID, UserID: &userID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db, profile
}

func TestSetMembersAssignsOrgAndKeepsExplicitSelectedWhitelist(t *testing.T) {
	db, profile := setupAccessTestDB(t)
	scope := RequestScope{
		TenantID: 101, OrgID: 22, UserID: 88, CanManageProfile: true, AccessibleOrgIDs: []uint{22},
	}
	svc := AccessService{}
	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 22, UserIDs: []uint{9},
	}); err != nil {
		t.Fatal(err)
	}
	var orgGrantCount, firstMemberCount int64
	if err := db.Model(&agentModel.AgentOrgGrant{}).Where("agent_uuid = ? AND org_id = ?", profile.ManagedAgentUUID, 22).Count(&orgGrantCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&agentModel.AgentMemberGrant{}).Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", profile.ManagedAgentUUID, 22, 9).Count(&firstMemberCount).Error; err != nil {
		t.Fatal(err)
	}
	if orgGrantCount != 1 || firstMemberCount != 1 {
		t.Fatalf("grant counts org=%d member=%d", orgGrantCount, firstMemberCount)
	}

	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 22, UserIDs: []uint{10},
	}); err != nil {
		t.Fatal(err)
	}
	var active []agentModel.AgentMemberGrant
	if err := db.Where("agent_uuid = ? AND org_node_id = ?", profile.ManagedAgentUUID, 22).Find(&active).Error; err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].UserID != 10 {
		t.Fatalf("active whitelist = %+v", active)
	}
}

func TestSetMembersAllowsAllScopeByRemovingMemberNarrowing(t *testing.T) {
	db, profile := setupAccessTestDB(t)
	svc := AccessService{}
	scope := RequestScope{TenantID: 101, OrgID: 22, UserID: 88, CanManageProfile: true, AccessibleOrgIDs: []uint{22}}
	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 22, UserIDs: []uint{9},
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilityAll, OrgNodeID: 22,
	}); err != nil {
		t.Fatal(err)
	}
	var members int64
	if err := db.Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ?", profile.ManagedAgentUUID, 22).
		Count(&members).Error; err != nil {
		t.Fatal(err)
	}
	if members != 0 {
		t.Fatalf("all scope must have no active member narrowing, got %d", members)
	}
	access, err := svc.GetAccess(context.Background(), scope, annotationRequest.ProfileAccessRequest{ProfileID: profile.ID, OrgNodeID: 22})
	if err != nil {
		t.Fatal(err)
	}
	if access.VisibilityScope != annotationRequest.ProfileVisibilityAll || len(access.UserIDs) != 0 {
		t.Fatalf("unexpected access summary: %+v", access)
	}
}

func TestSetMembersRejectsInvalidSelectedAndOutOfScope(t *testing.T) {
	_, profile := setupAccessTestDB(t)
	svc := AccessService{}
	scope := RequestScope{TenantID: 101, OrgID: 22, UserID: 88, CanManageProfile: true, AccessibleOrgIDs: []uint{22}}
	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 22,
	}); err == nil {
		t.Fatal("selected scope must contain at least one member")
	}
	if err := svc.SetMembers(context.Background(), scope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 33, UserIDs: []uint{9},
	}); err == nil {
		t.Fatal("out-of-scope organization must fail")
	}
	superScope := RequestScope{TenantID: 101, OrgID: 22, UserID: 1, IsSuperAdmin: true, AccessibleOrgIDs: []uint{22}}
	if err := svc.SetMembers(context.Background(), superScope, annotationRequest.SetMemberAccessRequest{
		ProfileID: profile.ID, VisibilityScope: annotationRequest.ProfileVisibilitySelected, OrgNodeID: 33, UserIDs: []uint{9},
	}); err == nil {
		t.Fatal("super admin must remain inside the current tenant organization scope")
	}
}
