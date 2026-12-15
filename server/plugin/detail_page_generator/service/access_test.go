package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestCreateAccessDeniedBeforeInfrastructureOrProvider(t *testing.T) {
	denied := errors.New("explicit role denial")
	calls := 0
	s := TaskService{requireCompanyAPI: func(_ context.Context, user, source, company uint, key string) error {
		calls++
		if user != 7 || source != 12 || company != 10 || key != "/detailPageGenerator/createTask" {
			t.Fatalf("wrong business identity: %d %d %d %s", user, source, company, key)
		}
		return denied
	}}
	r := modelRequest.CreateTaskRequest{Mode: "module", ProductAssetIDs: []uint{1}, ModuleCodes: []string{"hero"}, Platform: "taobao", Language: "zh"}
	if _, err := s.CreateTask(context.Background(), r, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}); !errors.Is(err, denied) {
		t.Fatalf("CreateTask got %v, want access denial before DB/Redis/model access", err)
	}
	if calls != 1 {
		t.Fatalf("gate called %d times", calls)
	}
}

func TestModeMappingAndSellingPointsCannotBypassRole(t *testing.T) {
	for _, tc := range []struct{ mode, key string }{{"module", "/detailPageGenerator/createTask"}, {"product_set", "/detailPageGenerator/createTask"}, {"reference", ""}, {"", ""}} {
		got, err := modeAPIPath(tc.mode)
		if err != nil || got != tc.key {
			t.Fatalf("mode %q -> %q, %v", tc.mode, got, err)
		}
	}
	if _, err := modeAPIPath("/apparelVisual/createApparelTask"); err == nil {
		t.Fatal("client permission key treated as generation mode")
	}
	denied := errors.New("role denied")
	for _, tc := range []struct{ mode, key string }{{"", "/detailPageGenerator/createTask"}, {"module", "/detailPageGenerator/createTask"}, {"product_set", "/detailPageGenerator/createTask"}} {
		s := TaskService{requireCompanyAPI: func(_ context.Context, u, o, c uint, key string) error {
			if key != tc.key {
				t.Fatalf("AI draft gate=%s want %s", key, tc.key)
			}
			return denied
		}}
		_, err := s.GenerateSellingPoints(context.Background(), modelRequest.GenerateSellingPointsRequest{Mode: tc.mode}, Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10})
		if !errors.Is(err, denied) {
			t.Fatalf("AI draft mode %q bypassed denial: %v", tc.mode, err)
		}
	}
	if _, err := sellingPointsMode("reference"); err == nil {
		t.Fatal("reference bypass accepted for AI drafting")
	}
}

func TestSavedAccessUsesOriginalTaskIdentityAndLegacyKeepsRolePolicy(t *testing.T) {
	company, source := uint(10), uint(12)
	seen := 0
	s := TaskService{requireCompanyAPI: func(_ context.Context, u, o, c uint, key string) error {
		seen++
		if u != 7 || o != 12 || c != 10 || key != "/detailPageGenerator/createTask" {
			t.Fatalf("wrong saved identity: %d %d %d %s", u, o, c, key)
		}
		return nil
	}}
	if err := s.requireSavedAccess(context.Background(), &model.Task{OwnerID: 7, OrgID: &company, SourceOrgID: &source, Mode: model.ModeProductSet}); err != nil {
		t.Fatal(err)
	}
	if err := s.requireSavedAccess(context.Background(), &model.Task{}); err != nil {
		t.Fatalf("legacy reference policy changed: %v", err)
	}
	if seen != 1 {
		t.Fatalf("saved gate calls=%d", seen)
	}
}

func TestRevocationImmediatelyBeforeImageCallStopsResult(t *testing.T) {
	db := taskTestDB(t)
	company, source := uint(10), uint(12)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: 7}, OwnerID: 7, OrgID: &company, SourceOrgID: &source, Mode: model.ModeProductSet, ModuleCount: 1, Status: model.StatusProcessing}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 9}, TaskID: 7, ModuleCode: "white_background", SlotIndex: 1, Status: model.StatusQueued, Prompt: "test"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	denied := errors.New("revoked after input preparation")
	calls := 0
	s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error {
		calls++
		if calls == 2 {
			return denied
		}
		return nil
	}}
	err := s.processResult(context.Background(), &task, &result, mmModel.Model{}, []imageInput{{Content: []byte("product")}})
	if !errors.Is(err, denied) || calls != 2 {
		t.Fatalf("revocation did not stop before provider: calls=%d err=%v", calls, err)
	}
	if strings.Contains(err.Error(), "模型") {
		t.Fatal("reached model instead of access gate")
	}
}

func TestRetriesRejectRevokedSavedModeWithoutChangingSlots(t *testing.T) {
	db := taskTestDB(t)
	company, source := uint(10), uint(12)
	task := model.Task{GVA_MODEL: global.GVA_MODEL{ID: 7}, OwnerID: 7, OrgID: &company, SourceOrgID: &source, Mode: model.ModeProductSet, ModuleCount: 1, Status: model.StatusFailed, QueueVersion: 1}
	result := model.Result{GVA_MODEL: global.GVA_MODEL{ID: 9}, TaskID: 7, ModuleCode: "white_background", SlotIndex: 1, Status: model.StatusFailed, Prompt: "test"}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&result).Error; err != nil {
		t.Fatal(err)
	}
	denied := errors.New("product-set role revoked")
	s := TaskService{requireCompanyAPI: func(_ context.Context, u, o, c uint, key string) error {
		if key != "/detailPageGenerator/createTask" {
			t.Fatalf("retry checked wrong API: %s", key)
		}
		return denied
	}, enqueueTaskFn: func(*model.Task) error { t.Fatal("revoked retry reached queue"); return nil }}
	actor := Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}
	if _, err := s.RetryTask(context.Background(), 7, actor); !errors.Is(err, denied) {
		t.Fatalf("task retry bypassed: %v", err)
	}
	if _, err := s.RetryResult(context.Background(), 9, actor); !errors.Is(err, denied) {
		t.Fatalf("result retry bypassed: %v", err)
	}
	var got model.Result
	if err := db.First(&got, 9).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != model.StatusFailed {
		t.Fatalf("denied retry changed result to %s", got.Status)
	}
}
