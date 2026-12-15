package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

type retryAssignmentClient struct {
	unavailableClient
	assignCalls []uint
}

func (c *retryAssignmentClient) AssignCustomerManager(_ context.Context, _ RequestScope, input request.AssignCustomerManagerRequest) (model.CustomerManagement, error) {
	c.assignCalls = append(c.assignCalls, input.ExpectedVersion)
	if len(c.assignCalls) == 1 {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorPending, Message: "customer management version changed; refresh and retry"}
	}
	return model.CustomerManagement{Profile: model.CustomerManagementProfile{
		CustomerUID: input.CustomerUID,
		ManagerUID:  input.ManagerUID,
		Version:     input.ExpectedVersion + 1,
	}}, nil
}

func (c *retryAssignmentClient) GetCustomerManagement(_ context.Context, _ RequestScope, customerUID string) (model.CustomerManagement, error) {
	return model.CustomerManagement{Profile: model.CustomerManagementProfile{CustomerUID: customerUID, Version: 4}}, nil
}

func TestAssignCustomerManagerRefreshesAndRetriesOneVersionConflict(t *testing.T) {
	client := &retryAssignmentClient{}
	service := NewCustomerService(client)

	result, err := service.AssignCustomerManager(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.AssignCustomerManagerRequest{
		CustomerUID: "cust_fixture_001", ManagerUID: "mgr-target", ExpectedVersion: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(client.assignCalls) != 2 || client.assignCalls[0] != 3 || client.assignCalls[1] != 4 {
		t.Fatalf("assign versions = %#v, want [3 4]", client.assignCalls)
	}
	if result.Profile.Version != 5 || result.Profile.ManagerUID != "mgr-target" {
		t.Fatalf("unexpected retry readback: %#v", result.Profile)
	}
}
