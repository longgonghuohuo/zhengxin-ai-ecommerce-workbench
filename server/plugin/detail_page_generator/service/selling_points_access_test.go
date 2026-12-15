package service

import (
	"context"
	"errors"
	"testing"
)

func TestSellingPointsCallStopsOnInsufficientCompanyBalance(t *testing.T) {
	balanceDenied := errors.New("企业 AI 余额不足")
	gateCalls, balanceCalls := 0, 0
	s := TaskService{requireCompanyAPI: func(_ context.Context, user, source, company uint, key string) error {
		gateCalls++
		if user != 7 || source != 12 || company != 10 || key != "/detailPageGenerator/createTask" {
			t.Fatalf("wrong pre-provider identity: %d %d %d %s", user, source, company, key)
		}
		return nil
	}}
	err := s.requireSellingPointsCall(context.Background(), Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}, "product_set", func(_ context.Context, company uint) (uint, error) {
		balanceCalls++
		if company != 10 || gateCalls != 1 {
			t.Fatalf("balance checked before role authorization or against wrong company: company=%d gates=%d", company, gateCalls)
		}
		return 0, balanceDenied
	})
	if !errors.Is(err, balanceDenied) || balanceCalls != 1 {
		t.Fatalf("pre-provider balance denial lost: err=%v calls=%d", err, balanceCalls)
	}
}

func TestSellingPointsCallChecksModuleBeforeBalanceInfrastructure(t *testing.T) {
	moduleDenied := errors.New("当前角色没有生成接口权限")
	s := TaskService{requireCompanyAPI: func(context.Context, uint, uint, uint, string) error { return moduleDenied }}
	err := s.requireSellingPointsCall(context.Background(), Actor{UserID: 7, SourceOrgID: 12, CompanyID: 10}, "module", func(context.Context, uint) (uint, error) {
		t.Fatal("denied module reached balance infrastructure")
		return 0, nil
	})
	if !errors.Is(err, moduleDenied) {
		t.Fatalf("role denial lost before provider: %v", err)
	}
}
