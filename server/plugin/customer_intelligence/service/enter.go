package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
)

type serviceGroup struct {
	Customer    *CustomerService
	Session     *SessionService
	DataMode    model.DataMode
	ConfigError error
}

var Service = newServiceGroupFromEnvironment()

func newServiceGroupFromEnvironment() *serviceGroup {
	client, mode, err := clientFromEnvironment()
	if err != nil {
		client = &unavailableClient{cause: err}
	}
	customerService := NewCustomerService(client)
	customerModel := CustomerModel(NewContextPreviewModel())
	if strings.EqualFold(strings.TrimSpace(os.Getenv("CUSTOMER_INTELLIGENCE_AI_ENABLED")), "true") {
		customerModel = NewNuwaDefaultModel()
	}
	return &serviceGroup{
		Customer:    customerService,
		Session:     NewSessionService(customerService, customerModel, time.Hour),
		DataMode:    mode,
		ConfigError: err,
	}
}

func clientFromEnvironment() (CustomerDataClient, model.DataMode, error) {
	mode := model.DataMode(strings.ToLower(strings.TrimSpace(os.Getenv("CUSTOMER_INTELLIGENCE_DATA_MODE"))))
	if mode == "" {
		mode = model.DataModeRemote
	}
	switch mode {
	case model.DataModeFixture:
		return NewFixtureClient(), mode, nil
	case model.DataModeRemote:
		tokenByUser, parseErr := parseUserTokenMap(os.Getenv("CUSTOMER_DATA_SERVICE_USER_TOKEN_MAP_JSON"))
		if parseErr != nil {
			return nil, mode, parseErr
		}
		client, err := NewRemoteClient(RemoteClientConfig{
			BaseURL:     strings.TrimSpace(os.Getenv("CUSTOMER_DATA_SERVICE_BASE_URL")),
			Token:       strings.TrimSpace(os.Getenv("CUSTOMER_DATA_SERVICE_TOKEN")),
			TokenByUser: tokenByUser,
		})
		if err != nil {
			return nil, mode, fmt.Errorf("初始化共享客户数据服务客户端失败: %w", err)
		}
		return client, mode, nil
	default:
		return nil, mode, &ContractError{Kind: ErrorInvalidRequest, Message: "CUSTOMER_INTELLIGENCE_DATA_MODE 只允许 remote 或 fixture"}
	}
}

func parseUserTokenMap(value string) (map[uint]string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	var raw map[string]string
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "CUSTOMER_DATA_SERVICE_USER_TOKEN_MAP_JSON 必须是 JSON 对象", Cause: err}
	}
	result := make(map[uint]string, len(raw))
	for userIDText, token := range raw {
		userID, err := strconv.ParseUint(strings.TrimSpace(userIDText), 10, 32)
		if err != nil || userID == 0 || strings.TrimSpace(token) == "" {
			return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "用户数据令牌映射包含无效用户 ID 或空令牌"}
		}
		result[uint(userID)] = strings.TrimSpace(token)
	}
	return result, nil
}

type unavailableClient struct {
	cause error
}

func (c *unavailableClient) err() error {
	return &ContractError{Kind: ErrorServiceUnavailable, Message: "共享客户数据服务尚未配置", Retryable: false, Cause: c.cause}
}

func (c *unavailableClient) ListCustomers(context.Context, RequestScope, request.CustomerListQuery) (pluginresponse.CustomerList, error) {
	return pluginresponse.CustomerList{}, c.err()
}
func (c *unavailableClient) CreateCustomer(context.Context, RequestScope, request.CreateCustomerRequest) (model.CustomerSummary, error) {
	return model.CustomerSummary{}, c.err()
}
func (c *unavailableClient) GetCustomer(context.Context, RequestScope, string) (model.CustomerSummary, error) {
	return model.CustomerSummary{}, c.err()
}
func (c *unavailableClient) GetCustomerDetail(context.Context, RequestScope, string) (model.CustomerDetail, error) {
	return model.CustomerDetail{}, c.err()
}
func (c *unavailableClient) GetCustomerManagement(context.Context, RequestScope, string) (model.CustomerManagement, error) {
	return model.CustomerManagement{}, c.err()
}
func (c *unavailableClient) UpdateCustomerManagement(context.Context, RequestScope, request.UpdateCustomerManagementRequest) (model.CustomerManagement, error) {
	return model.CustomerManagement{}, c.err()
}
func (c *unavailableClient) CreateCustomerManager(context.Context, RequestScope, request.CreateCustomerManagerRequest) (model.CustomerManagerOption, error) {
	return model.CustomerManagerOption{}, c.err()
}
func (c *unavailableClient) ListCustomerManagers(context.Context, RequestScope, bool) ([]model.CustomerManagerOption, error) {
	return nil, c.err()
}
func (c *unavailableClient) CreateManagerDirectory(context.Context, RequestScope, string) (model.CustomerManagerOption, error) {
	return model.CustomerManagerOption{}, c.err()
}
func (c *unavailableClient) DeactivateCustomerManager(context.Context, RequestScope, string) (model.CustomerManagerOption, error) {
	return model.CustomerManagerOption{}, c.err()
}
func (c *unavailableClient) GetManagerPortfolio(context.Context, RequestScope, string) (model.ManagerPortfolio, error) {
	return model.ManagerPortfolio{}, c.err()
}
func (c *unavailableClient) AssignCustomerManager(context.Context, RequestScope, request.AssignCustomerManagerRequest) (model.CustomerManagement, error) {
	return model.CustomerManagement{}, c.err()
}
func (c *unavailableClient) ListPendingMeetingReviews(context.Context, RequestScope) (model.PendingMeetingReviewList, error) {
	return model.PendingMeetingReviewList{}, c.err()
}
func (c *unavailableClient) ResolvePendingMeeting(context.Context, RequestScope, request.ResolvePendingMeetingRequest) (model.PendingMeetingResolution, error) {
	return model.PendingMeetingResolution{}, c.err()
}
func (c *unavailableClient) SearchAllEvidence(context.Context, RequestScope, request.GlobalEvidenceSearchRequest) (model.GlobalEvidenceSearchResult, error) {
	return model.GlobalEvidenceSearchResult{}, c.err()
}
func (c *unavailableClient) ListWeeklyFollowUps(context.Context, RequestScope, string) ([]model.WeeklyFollowUp, error) {
	return nil, c.err()
}
func (c *unavailableClient) UpdateWeeklyFollowUp(context.Context, RequestScope, request.UpdateWeeklyFollowUpRequest) (model.WeeklyFollowUp, error) {
	return model.WeeklyFollowUp{}, c.err()
}
func (c *unavailableClient) ListCompanyWeeklyFollowUps(context.Context, RequestScope, string) ([]model.WeeklyFollowUp, error) {
	return nil, c.err()
}
func (c *unavailableClient) GetEvidence(context.Context, RequestScope, string, string) (model.Evidence, error) {
	return model.Evidence{}, c.err()
}
func (c *unavailableClient) SearchEvidence(context.Context, RequestScope, string, string, int) ([]model.Evidence, error) {
	return nil, c.err()
}
func (c *unavailableClient) ReviewMeetingSummary(context.Context, RequestScope, request.ReviewMeetingSummaryRequest) (model.MeetingSummaryReviewResult, error) {
	return model.MeetingSummaryReviewResult{}, c.err()
}
func (c *unavailableClient) GetSourceHealth(context.Context, RequestScope) (pluginresponse.SourceHealth, error) {
	return pluginresponse.SourceHealth{}, c.err()
}
func (c *unavailableClient) GetCleaningSummary(context.Context, RequestScope, request.CleaningSummaryQuery) (pluginresponse.CleaningSummary, error) {
	return pluginresponse.CleaningSummary{}, c.err()
}
