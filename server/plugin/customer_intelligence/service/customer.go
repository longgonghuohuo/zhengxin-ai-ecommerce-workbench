package service

import (
	"context"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
)

type CustomerService struct {
	client CustomerDataClient
}

func NewCustomerService(client CustomerDataClient) *CustomerService {
	return &CustomerService{client: client}
}

func (s *CustomerService) GetCustomerList(ctx context.Context, scope RequestScope, query request.CustomerListQuery) (pluginresponse.CustomerList, error) {
	if err := validateScope(scope); err != nil {
		return pluginresponse.CustomerList{}, err
	}
	if !validManagerStatus(query.ManagerStatus) {
		return pluginresponse.CustomerList{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户经理归属状态无效", RequestID: scope.RequestID}
	}
	if !validSourceStatus(query.SourceStatus) {
		return pluginresponse.CustomerList{}, &ContractError{Kind: ErrorInvalidRequest, Message: "来源健康状态无效", RequestID: scope.RequestID}
	}
	if !validServicePeriodStatus(query.ServiceStatus) {
		return pluginresponse.CustomerList{}, &ContractError{Kind: ErrorInvalidRequest, Message: "服务期状态无效", RequestID: scope.RequestID}
	}
	query.Page = normalizePage(query.Page)
	query.PageSize = normalizePageSize(query.PageSize)
	return s.client.ListCustomers(ctx, scope, query)
}

func (s *CustomerService) CreateCustomer(ctx context.Context, scope RequestScope, input request.CreateCustomerRequest) (model.CustomerSummary, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerSummary{}, err
	}
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	input.ManagerUID = strings.TrimSpace(input.ManagerUID)
	if input.DisplayName == "" || len([]rune(input.DisplayName)) > 256 {
		return model.CustomerSummary{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户名称需为 1 至 256 字", RequestID: scope.RequestID}
	}
	switch input.RosterStatus {
	case model.CustomerRosterStatusActive, model.CustomerRosterStatusExpired, model.CustomerRosterStatusRefunded, model.CustomerRosterStatusUnassigned:
	default:
		return model.CustomerSummary{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户状态无效", RequestID: scope.RequestID}
	}
	return s.client.CreateCustomer(ctx, scope, input)
}

func (s *CustomerService) GetCustomerDetail(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerDetail, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerDetail{}, err
	}
	if err := validateCustomerUID(customerUID); err != nil {
		return model.CustomerDetail{}, err
	}
	detail, err := s.client.GetCustomerDetail(ctx, scope, strings.TrimSpace(customerUID))
	if err != nil {
		return model.CustomerDetail{}, err
	}
	ensureStateSlices(&detail.State)
	if detail.Timeline == nil {
		detail.Timeline = make([]model.TimelineEvent, 0)
	}
	sortTimeline(detail.Timeline)
	return detail, nil
}

func (s *CustomerService) GetCustomerManagement(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerManagement, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagement{}, err
	}
	if err := validateCustomerUID(customerUID); err != nil {
		return model.CustomerManagement{}, err
	}
	return s.client.GetCustomerManagement(ctx, scope, strings.TrimSpace(customerUID))
}

func (s *CustomerService) UpdateCustomerManagement(ctx context.Context, scope RequestScope, input request.UpdateCustomerManagementRequest) (model.CustomerManagement, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagement{}, err
	}
	input.CustomerUID = strings.TrimSpace(input.CustomerUID)
	input.ManagerUID = strings.TrimSpace(input.ManagerUID)
	input.ManagerName = strings.TrimSpace(input.ManagerName)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.CustomerManagement{}, err
	}
	if (input.ManagerUID == "") != (input.ManagerName == "") {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户经理编号和姓名必须同时提供", RequestID: scope.RequestID}
	}
	return s.client.UpdateCustomerManagement(ctx, scope, input)
}

func (s *CustomerService) CreateCustomerManager(ctx context.Context, scope RequestScope, input request.CreateCustomerManagerRequest) (model.CustomerManagerOption, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagerOption{}, err
	}
	input.CustomerUID = strings.TrimSpace(input.CustomerUID)
	input.ManagerName = strings.TrimSpace(input.ManagerName)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.CustomerManagerOption{}, err
	}
	if input.ManagerName == "" || len([]rune(input.ManagerName)) > 128 {
		return model.CustomerManagerOption{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户经理姓名需为 1 至 128 字", RequestID: scope.RequestID}
	}
	return s.client.CreateCustomerManager(ctx, scope, input)
}

func (s *CustomerService) ListCustomerManagers(ctx context.Context, scope RequestScope, includeInactive bool) ([]model.CustomerManagerOption, error) {
	if err := validateScope(scope); err != nil {
		return nil, err
	}
	return s.client.ListCustomerManagers(ctx, scope, includeInactive)
}

func (s *CustomerService) CreateManagerDirectory(ctx context.Context, scope RequestScope, managerName string) (model.CustomerManagerOption, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagerOption{}, err
	}
	managerName = strings.TrimSpace(managerName)
	if managerName == "" || len([]rune(managerName)) > 128 {
		return model.CustomerManagerOption{}, &ContractError{Kind: ErrorInvalidRequest, Message: "客户经理姓名需为 1 至 128 字"}
	}
	return s.client.CreateManagerDirectory(ctx, scope, managerName)
}

func (s *CustomerService) DeactivateCustomerManager(ctx context.Context, scope RequestScope, managerUID string) (model.CustomerManagerOption, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagerOption{}, err
	}
	return s.client.DeactivateCustomerManager(ctx, scope, strings.TrimSpace(managerUID))
}

func (s *CustomerService) GetManagerPortfolio(ctx context.Context, scope RequestScope, managerUID string) (model.ManagerPortfolio, error) {
	if err := validateScope(scope); err != nil {
		return model.ManagerPortfolio{}, err
	}
	return s.client.GetManagerPortfolio(ctx, scope, strings.TrimSpace(managerUID))
}

func (s *CustomerService) AssignCustomerManager(ctx context.Context, scope RequestScope, input request.AssignCustomerManagerRequest) (model.CustomerManagement, error) {
	if err := validateScope(scope); err != nil {
		return model.CustomerManagement{}, err
	}
	input.CustomerUID, input.ManagerUID = strings.TrimSpace(input.CustomerUID), strings.TrimSpace(input.ManagerUID)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.CustomerManagement{}, err
	}
	result, err := s.client.AssignCustomerManager(ctx, scope, input)
	if err == nil || (!IsErrorKind(err, ErrorPending) && !IsErrorKind(err, ErrorConflict)) {
		return result, err
	}
	latest, refreshErr := s.client.GetCustomerManagement(ctx, scope, input.CustomerUID)
	if refreshErr != nil {
		return model.CustomerManagement{}, err
	}
	input.ExpectedVersion = latest.Profile.Version
	return s.client.AssignCustomerManager(ctx, scope, input)
}

func (s *CustomerService) ListPendingMeetingReviews(ctx context.Context, scope RequestScope) (model.PendingMeetingReviewList, error) {
	if err := validateScope(scope); err != nil {
		return model.PendingMeetingReviewList{}, err
	}
	return s.client.ListPendingMeetingReviews(ctx, scope)
}

func (s *CustomerService) ResolvePendingMeeting(ctx context.Context, scope RequestScope, input request.ResolvePendingMeetingRequest) (model.PendingMeetingResolution, error) {
	if err := validateScope(scope); err != nil {
		return model.PendingMeetingResolution{}, err
	}
	input.ReviewID, input.CustomerUID = strings.TrimSpace(input.ReviewID), strings.TrimSpace(input.CustomerUID)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.PendingMeetingResolution{}, err
	}
	return s.client.ResolvePendingMeeting(ctx, scope, input)
}

func (s *CustomerService) SearchAllEvidence(ctx context.Context, scope RequestScope, input request.GlobalEvidenceSearchRequest) (model.GlobalEvidenceSearchResult, error) {
	if err := validateScope(scope); err != nil {
		return model.GlobalEvidenceSearchResult{}, err
	}
	input.Query = strings.TrimSpace(input.Query)
	if input.Query == "" || len([]rune(input.Query)) > 128 {
		return model.GlobalEvidenceSearchResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "检索词需为 1 至 128 字"}
	}
	input.Page = normalizePage(input.Page)
	input.PageSize = normalizePageSize(input.PageSize)
	return s.client.SearchAllEvidence(ctx, scope, input)
}

func validateWeekStart(value string) error {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil || parsed.Weekday() != time.Monday {
		return &ContractError{Kind: ErrorInvalidRequest, Message: "周起始日期必须是周一"}
	}
	return nil
}

func (s *CustomerService) ListWeeklyFollowUps(ctx context.Context, scope RequestScope, customerUID string) ([]model.WeeklyFollowUp, error) {
	if err := validateScope(scope); err != nil {
		return nil, err
	}
	if err := validateCustomerUID(customerUID); err != nil {
		return nil, err
	}
	return s.client.ListWeeklyFollowUps(ctx, scope, strings.TrimSpace(customerUID))
}

func (s *CustomerService) UpdateWeeklyFollowUp(ctx context.Context, scope RequestScope, input request.UpdateWeeklyFollowUpRequest) (model.WeeklyFollowUp, error) {
	if err := validateScope(scope); err != nil {
		return model.WeeklyFollowUp{}, err
	}
	input.CustomerUID, input.WeekStart, input.PlanText, input.OutcomeNote = strings.TrimSpace(input.CustomerUID), strings.TrimSpace(input.WeekStart), strings.TrimSpace(input.PlanText), strings.TrimSpace(input.OutcomeNote)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.WeeklyFollowUp{}, err
	}
	if err := validateWeekStart(input.WeekStart); err != nil {
		return model.WeeklyFollowUp{}, err
	}
	if input.PlanText == "" {
		return model.WeeklyFollowUp{}, &ContractError{Kind: ErrorInvalidRequest, Message: "周计划不能为空"}
	}
	switch input.OutcomeStatus {
	case "pending", "landed", "partially_landed", "not_landed", "cancelled":
	default:
		return model.WeeklyFollowUp{}, &ContractError{Kind: ErrorInvalidRequest, Message: "落实状态无效"}
	}
	return s.client.UpdateWeeklyFollowUp(ctx, scope, input)
}

func (s *CustomerService) ListCompanyWeeklyFollowUps(ctx context.Context, scope RequestScope, weekStart string) ([]model.WeeklyFollowUp, error) {
	if err := validateScope(scope); err != nil {
		return nil, err
	}
	if err := validateWeekStart(weekStart); err != nil {
		return nil, err
	}
	return s.client.ListCompanyWeeklyFollowUps(ctx, scope, strings.TrimSpace(weekStart))
}

func (s *CustomerService) GetEvidence(ctx context.Context, scope RequestScope, customerUID, eventID string) (model.Evidence, error) {
	if err := validateScope(scope); err != nil {
		return model.Evidence{}, err
	}
	return s.client.GetEvidence(ctx, scope, strings.TrimSpace(customerUID), strings.TrimSpace(eventID))
}

func (s *CustomerService) SearchEvidence(ctx context.Context, scope RequestScope, customerUID, query string, limit int) ([]model.Evidence, error) {
	if err := validateScope(scope); err != nil {
		return nil, err
	}
	if err := validateCustomerUID(customerUID); err != nil {
		return nil, err
	}
	query = strings.TrimSpace(query)
	if query == "" || len([]rune(query)) > 200 {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "证据搜索词需为 1 至 200 字", RequestID: scope.RequestID}
	}
	if limit < 1 || limit > 20 {
		limit = 8
	}
	return s.client.SearchEvidence(ctx, scope, strings.TrimSpace(customerUID), query, limit)
}

func (s *CustomerService) ReviewMeetingSummary(ctx context.Context, scope RequestScope, input request.ReviewMeetingSummaryRequest) (model.MeetingSummaryReviewResult, error) {
	if err := validateScope(scope); err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	input.CustomerUID = strings.TrimSpace(input.CustomerUID)
	input.EventID = strings.TrimSpace(input.EventID)
	input.CandidateID = strings.TrimSpace(input.CandidateID)
	input.CandidateSummary = strings.TrimSpace(input.CandidateSummary)
	input.Decision = strings.TrimSpace(input.Decision)
	input.Summary = strings.TrimSpace(input.Summary)
	input.Reason = strings.TrimSpace(input.Reason)
	input.EvidenceContentHash = strings.TrimSpace(input.EvidenceContentHash)
	if err := validateCustomerUID(input.CustomerUID); err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	if err := validateStableID("event_id", input.EventID); err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	if err := validateStableID("candidate_id", input.CandidateID); err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	if input.CandidateSummary == "" || len([]rune(input.CandidateSummary)) > 50 {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "待审核候选摘要需为 1 至 50 字", RequestID: scope.RequestID}
	}
	if input.Decision != string(model.MeetingSummaryConfirmed) && input.Decision != string(model.MeetingSummaryRejected) {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "摘要审核只允许确认或驳回", RequestID: scope.RequestID}
	}
	if input.Decision == string(model.MeetingSummaryConfirmed) && (input.Summary == "" || len([]rune(input.Summary)) > 50) {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "确认的会议摘要需为 1 至 50 字", RequestID: scope.RequestID}
	}
	if input.EvidenceContentHash == "" {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "缺少当前证据哈希", RequestID: scope.RequestID}
	}
	if len([]rune(input.Reason)) > 512 {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "审核原因不能超过 512 字", RequestID: scope.RequestID}
	}
	return s.client.ReviewMeetingSummary(ctx, scope, input)
}

func (s *CustomerService) GetSourceHealth(ctx context.Context, scope RequestScope) (pluginresponse.SourceHealth, error) {
	if err := validateScope(scope); err != nil {
		return pluginresponse.SourceHealth{}, err
	}
	return s.client.GetSourceHealth(ctx, scope)
}

func (s *CustomerService) GetCleaningSummary(ctx context.Context, scope RequestScope, query request.CleaningSummaryQuery) (pluginresponse.CleaningSummary, error) {
	if err := validateScope(scope); err != nil {
		return pluginresponse.CleaningSummary{}, err
	}
	query.Page = normalizePage(query.Page)
	query.PageSize = normalizePageSize(query.PageSize)
	return s.client.GetCleaningSummary(ctx, scope, query)
}

func validManagerStatus(status model.ManagerStatus) bool {
	switch status {
	case "", model.ManagerStatusConfirmed, model.ManagerStatusNoOwner, model.ManagerStatusPending, model.ManagerStatusHistorical:
		return true
	default:
		return false
	}
}

func validSourceStatus(status model.SourceStatus) bool {
	switch status {
	case "", model.SourceStatusHealthy, model.SourceStatusStale, model.SourceStatusMissing, model.SourceStatusError, model.SourceStatusUnknown:
		return true
	default:
		return false
	}
}

func validServicePeriodStatus(status model.ServicePeriodStatus) bool {
	switch status {
	case "", model.ServicePeriodStatusActive, model.ServicePeriodStatusExpired, model.ServicePeriodStatusUnknown:
		return true
	default:
		return false
	}
}
