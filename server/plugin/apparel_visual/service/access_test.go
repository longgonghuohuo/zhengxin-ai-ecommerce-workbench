package service

import (
	"context"
	"errors"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
)

func TestCreateOperationDeniedBeforeInfrastructureOrProvider(t *testing.T) {
	denied := errors.New("explicit operation denial")
	calls := 0
	s := TaskService{requireCompanyAPI: func(_ context.Context, user, source, company uint, key string) error {
		calls++
		if user != 7 || source != 12 || company != 10 || key != "/apparelVisual/createApparelTask" {
			t.Fatalf("wrong business identity: %d %d %d %s", user, source, company, key)
		}
		return denied
	}}
	r := modelRequest.CreateApparelTaskRequest{Operation: "garment_swap"}
	if _, err := s.CreateTask(context.Background(), r, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}); !errors.Is(err, denied) {
		t.Fatalf("CreateTask got %v, want access denial before DB/Redis/model access", err)
	}
	if calls != 1 {
		t.Fatalf("gate called %d times", calls)
	}
}

func TestOperationMappingsAndSavedWorkerIdentity(t *testing.T) {
	for _, tc := range []struct{ operation, key string }{{"garment_extract", "/apparelVisual/createApparelTask"}, {"garment_swap", "/apparelVisual/createApparelTask"}, {"pose_change", "/apparelVisual/createApparelTask"}} {
		got, err := operationAPIPath(tc.operation)
		if err != nil || got != tc.key {
			t.Fatalf("operation %s -> %s, %v", tc.operation, got, err)
		}
	}
	if _, err := operationAPIPath("/detailPageGenerator/createTask"); err == nil {
		t.Fatal("untrusted API path accepted as operation")
	}
	company, source := uint(10), uint(12)
	denied := errors.New("worker role revoked")
	s := TaskService{requireCompanyAPI: func(_ context.Context, u, o, c uint, key string) error {
		if u != 7 || o != 12 || c != 10 || key != "/apparelVisual/createApparelTask" {
			t.Fatalf("worker identity not from saved task: %d %d %d %s", u, o, c, key)
		}
		return denied
	}}
	task := model.Task{OwnerID: 7, OrgID: &company, SourceOrgID: &source, Operation: model.OperationPoseChange}
	if err := s.executeResult(context.Background(), &task, &model.Result{}); !errors.Is(err, denied) {
		t.Fatalf("worker reached model/DB despite revoked role permission: %v", err)
	}
}
