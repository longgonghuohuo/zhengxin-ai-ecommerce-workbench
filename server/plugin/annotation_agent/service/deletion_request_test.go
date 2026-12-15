package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"gorm.io/gorm"
)

func TestDeletionRequiresCreatorRequestAndSuperAdminReview(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&annotationModel.Profile{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE annotation_agent_deletion_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT, created_at datetime, updated_at datetime, deleted_at datetime,
		tenant_id integer NOT NULL, profile_id integer NOT NULL, status text NOT NULL, reason text NOT NULL,
		requested_by integer NOT NULL, reviewed_by integer, review_note text, reviewed_at datetime
	)`).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TABLE agents (uuid text PRIMARY KEY, status integer, show_in_workbench numeric, updated_by integer, updated_at datetime, deleted_at datetime)`).Error; err != nil {
		t.Fatal(err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	agentUUID := uuid.New()
	profile := annotationModel.Profile{
		GVA_MODEL: global.GVA_MODEL{ID: 1}, TenantID: 101, OrgID: 11, ManagedAgentUUID: agentUUID, SourceAgentUUID: uuid.New(), CreatedBy: 9,
	}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO agents (uuid, status, show_in_workbench, updated_by) VALUES (?, ?, ?, ?)", agentUUID, 1, true, 9).Error; err != nil {
		t.Fatal(err)
	}
	svc := DeletionRequestService{}
	if _, err := svc.Request(context.Background(), RequestScope{TenantID: 101, OrgID: 11, UserID: 10}, annotationRequest.RequestProfileDeletionRequest{
		ProfileID: profile.ID, Reason: "越权申请",
	}); err == nil {
		t.Fatal("non-creator submitted a deletion request")
	}
	request, err := svc.Request(context.Background(), RequestScope{TenantID: 101, OrgID: 11, UserID: 9}, annotationRequest.RequestProfileDeletionRequest{
		ProfileID: profile.ID, Reason: "不再维护",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Request(context.Background(), RequestScope{TenantID: 101, OrgID: 11, UserID: 9}, annotationRequest.RequestProfileDeletionRequest{
		ProfileID: profile.ID, Reason: "重复申请",
	}); err == nil {
		t.Fatal("a second pending deletion request was accepted")
	}
	if err := svc.Review(context.Background(), RequestScope{TenantID: 101, OrgID: 11, UserID: 88}, annotationRequest.ReviewProfileDeletionRequest{
		RequestID: request.ID, Decision: annotationRequest.DeletionDecisionApprove,
	}); err == nil {
		t.Fatal("ordinary administrator approved deletion")
	}
	if err := svc.Review(context.Background(), RequestScope{TenantID: 101, OrgID: 11, UserID: 1, IsSuperAdmin: true}, annotationRequest.ReviewProfileDeletionRequest{
		RequestID: request.ID, Decision: annotationRequest.DeletionDecisionApprove, ReviewNote: "同意",
	}); err != nil {
		t.Fatal(err)
	}
	var storedProfile annotationModel.Profile
	if err := db.First(&storedProfile, profile.ID).Error; err != nil {
		t.Fatal(err)
	}
	if storedProfile.DisabledAt == nil {
		t.Fatal("approved deletion did not disable the profile")
	}
	var agentState struct {
		Status          int
		ShowInWorkbench bool
	}
	if err := db.Table("agents").Select("status", "show_in_workbench").Where("uuid = ?", agentUUID).Scan(&agentState).Error; err != nil {
		t.Fatal(err)
	}
	if agentState.Status != 0 || agentState.ShowInWorkbench {
		t.Fatalf("managed agent remained active: %+v", agentState)
	}
}
