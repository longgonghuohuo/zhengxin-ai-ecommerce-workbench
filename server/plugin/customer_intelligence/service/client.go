package service

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
)

type ErrorKind string

const (
	ErrorPermissionDenied     ErrorKind = "permission_denied"
	ErrorNotFound             ErrorKind = "not_found"
	ErrorPending              ErrorKind = "pending"
	ErrorStale                ErrorKind = "stale"
	ErrorSourceMissing        ErrorKind = "source_missing"
	ErrorServiceUnavailable   ErrorKind = "service_unavailable"
	ErrorInvalidResponse      ErrorKind = "invalid_response"
	ErrorInvalidRequest       ErrorKind = "invalid_request"
	ErrorSessionScopeMismatch ErrorKind = "session_scope_mismatch"
	ErrorConflict             ErrorKind = "conflict"
)

type ContractError struct {
	Kind      ErrorKind
	Message   string
	RequestID string
	Retryable bool
	Cause     error
}

func (e *ContractError) Error() string { return e.Message }
func (e *ContractError) Unwrap() error { return e.Cause }

func IsErrorKind(err error, kind ErrorKind) bool {
	var contractErr *ContractError
	return errors.As(err, &contractErr) && contractErr.Kind == kind
}

type RequestScope struct {
	TenantID    uint
	UserID      uint
	OrgID       uint
	AuthorityID uint
	RequestID   string
	UserName    string
}

type CustomerDataClient interface {
	ListCustomers(context.Context, RequestScope, request.CustomerListQuery) (pluginresponse.CustomerList, error)
	CreateCustomer(context.Context, RequestScope, request.CreateCustomerRequest) (model.CustomerSummary, error)
	GetCustomer(context.Context, RequestScope, string) (model.CustomerSummary, error)
	GetCustomerDetail(context.Context, RequestScope, string) (model.CustomerDetail, error)
	GetCustomerManagement(context.Context, RequestScope, string) (model.CustomerManagement, error)
	UpdateCustomerManagement(context.Context, RequestScope, request.UpdateCustomerManagementRequest) (model.CustomerManagement, error)
	CreateCustomerManager(context.Context, RequestScope, request.CreateCustomerManagerRequest) (model.CustomerManagerOption, error)
	ListCustomerManagers(context.Context, RequestScope, bool) ([]model.CustomerManagerOption, error)
	CreateManagerDirectory(context.Context, RequestScope, string) (model.CustomerManagerOption, error)
	DeactivateCustomerManager(context.Context, RequestScope, string) (model.CustomerManagerOption, error)
	GetManagerPortfolio(context.Context, RequestScope, string) (model.ManagerPortfolio, error)
	AssignCustomerManager(context.Context, RequestScope, request.AssignCustomerManagerRequest) (model.CustomerManagement, error)
	ListPendingMeetingReviews(context.Context, RequestScope) (model.PendingMeetingReviewList, error)
	ResolvePendingMeeting(context.Context, RequestScope, request.ResolvePendingMeetingRequest) (model.PendingMeetingResolution, error)
	SearchAllEvidence(context.Context, RequestScope, request.GlobalEvidenceSearchRequest) (model.GlobalEvidenceSearchResult, error)
	ListWeeklyFollowUps(context.Context, RequestScope, string) ([]model.WeeklyFollowUp, error)
	UpdateWeeklyFollowUp(context.Context, RequestScope, request.UpdateWeeklyFollowUpRequest) (model.WeeklyFollowUp, error)
	ListCompanyWeeklyFollowUps(context.Context, RequestScope, string) ([]model.WeeklyFollowUp, error)
	GetEvidence(context.Context, RequestScope, string, string) (model.Evidence, error)
	SearchEvidence(context.Context, RequestScope, string, string, int) ([]model.Evidence, error)
	ReviewMeetingSummary(context.Context, RequestScope, request.ReviewMeetingSummaryRequest) (model.MeetingSummaryReviewResult, error)
	GetSourceHealth(context.Context, RequestScope) (pluginresponse.SourceHealth, error)
	GetCleaningSummary(context.Context, RequestScope, request.CleaningSummaryQuery) (pluginresponse.CleaningSummary, error)
}
