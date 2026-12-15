package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
)

const maxResponseBytes = 10 << 20

var stableIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

type RemoteClientConfig struct {
	BaseURL     string
	Token       string
	TokenByUser map[uint]string
	HTTPClient  *http.Client
}

type RemoteClient struct {
	baseURL     *url.URL
	token       string
	tokenByUser map[uint]string
	httpClient  *http.Client
}

type remoteSummaryCandidate struct {
	CandidateID         string                     `json:"candidate_id"`
	CustomerUID         string                     `json:"customer_uid"`
	EventID             string                     `json:"event_id"`
	Summary             string                     `json:"summary"`
	Status              model.MeetingSummaryStatus `json:"status"`
	EvidenceContentHash string                     `json:"evidence_content_hash"`
	ReviewedBy          string                     `json:"reviewed_by"`
	ReviewedAt          *time.Time                 `json:"reviewed_at"`
	ReviewReason        string                     `json:"review_reason"`
	CreatedAt           time.Time                  `json:"created_at"`
	Version             uint                       `json:"-"`
}

func NewRemoteClient(config RemoteClientConfig) (*RemoteClient, error) {
	parsed, err := url.Parse(strings.TrimSpace(config.BaseURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "共享客户数据服务地址无效", Cause: err}
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "共享客户数据服务只允许 http/https"}
	}
	if parsed.User != nil {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "共享客户数据服务地址不得包含凭据"}
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 8 * time.Second}
	}
	tokenByUser := make(map[uint]string, len(config.TokenByUser))
	for userID, token := range config.TokenByUser {
		if userID == 0 || strings.TrimSpace(token) == "" {
			return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "用户数据令牌映射包含空用户或空令牌"}
		}
		tokenByUser[userID] = strings.TrimSpace(token)
	}
	return &RemoteClient{baseURL: parsed, token: strings.TrimSpace(config.Token), tokenByUser: tokenByUser, httpClient: httpClient}, nil
}

func (c *RemoteClient) ListCustomers(ctx context.Context, scope RequestScope, query request.CustomerListQuery) (pluginresponse.CustomerList, error) {
	values := url.Values{}
	values.Set("page", strconv.Itoa(normalizePage(query.Page)))
	values.Set("page_size", strconv.Itoa(normalizePageSize(query.PageSize)))
	values.Set("limit", "100")
	setQuery(values, "keyword", query.Keyword)
	setQuery(values, "name", query.Keyword)
	setQuery(values, "manager_status", string(query.ManagerStatus))
	setQuery(values, "manager_name", query.ManagerName)
	setQuery(values, "source_status", string(query.SourceStatus))
	setQuery(values, "service_status", string(query.ServiceStatus))

	var result pluginresponse.CustomerList
	if err := c.get(ctx, scope, "/v1/customers", values, &result); err != nil {
		return pluginresponse.CustomerList{}, err
	}
	sawNativeCursor := result.NextCursor != ""
	seenCursors := make(map[string]struct{})
	for result.NextCursor != "" {
		cursor := result.NextCursor
		if _, exists := seenCursors[cursor]; exists {
			return pluginresponse.CustomerList{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了重复客户游标"}
		}
		seenCursors[cursor] = struct{}{}
		if len(seenCursors) > 1000 {
			return pluginresponse.CustomerList{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务客户分页超过安全上限"}
		}

		nextValues := cloneValues(values)
		nextValues.Set("cursor", cursor)
		var next pluginresponse.CustomerList
		if err := c.get(ctx, scope, "/v1/customers", nextValues, &next); err != nil {
			return pluginresponse.CustomerList{}, err
		}
		result.Items = append(result.Items, next.Items...)
		result.NextCursor = next.NextCursor
	}
	if result.Items == nil {
		result.Items = make([]model.CustomerSummary, 0)
	}
	for index := range result.Items {
		normalizeRemoteCustomerProjection(&result.Items[index])
		if err := validateCustomerProjection(result.Items[index]); err != nil {
			return pluginresponse.CustomerList{}, err
		}
		result.Items[index].DataMode = model.DataModeRemote
	}
	if result.DataAsOf.IsZero() {
		for _, customer := range result.Items {
			if customer.DataAsOf.After(result.DataAsOf) {
				result.DataAsOf = customer.DataAsOf
			}
		}
	}
	result.DataMode = model.DataModeRemote
	if result.Total == 0 || sawNativeCursor {
		result.Total = len(result.Items)
	}
	if result.Page == 0 {
		result.Page = normalizePage(query.Page)
	}
	if result.PageSize == 0 {
		result.PageSize = normalizePageSize(query.PageSize)
	}
	return result, nil
}

func (c *RemoteClient) CreateCustomer(ctx context.Context, scope RequestScope, input request.CreateCustomerRequest) (model.CustomerSummary, error) {
	var result model.CustomerSummary
	if err := c.doJSON(ctx, scope, http.MethodPost, "/v1/customers", nil, input, &result); err != nil {
		return model.CustomerSummary{}, err
	}
	if result.CustomerUID == "" || result.DisplayName != input.DisplayName {
		return model.CustomerSummary{}, &ContractError{Kind: ErrorInvalidResponse, Message: "新增客户保存回读不一致"}
	}
	result.DataMode = model.DataModeRemote
	return result, nil
}

func (c *RemoteClient) GetCustomer(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerSummary, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return model.CustomerSummary{}, err
	}
	var result model.CustomerSummary
	if err := c.get(ctx, scope, customerPath(customerUID), nil, &result); err != nil {
		return model.CustomerSummary{}, err
	}
	normalizeRemoteCustomerProjection(&result)
	if err := validateCustomerProjection(result); err != nil {
		return model.CustomerSummary{}, err
	}
	result.DataMode = model.DataModeRemote
	return result, nil
}

func (c *RemoteClient) GetCustomerDetail(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerDetail, error) {
	customer, err := c.GetCustomer(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerDetail{}, err
	}
	manager, err := c.GetCustomerManager(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerDetail{}, err
	}
	state, err := c.GetCustomerState(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerDetail{}, err
	}
	timeline, err := c.GetCustomerTimeline(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerDetail{}, err
	}
	candidates, err := c.listSummaryCandidates(ctx, scope, customerUID)
	if err != nil {
		return model.CustomerDetail{}, err
	}
	mergeSummaryCandidates(timeline.Items, candidates)
	for index := range timeline.Items {
		if timeline.Items[index].DataAsOf.IsZero() {
			timeline.Items[index].DataAsOf = customer.DataAsOf
		}
	}
	customer.Manager = manager
	return model.CustomerDetail{Customer: customer, State: state, Timeline: timeline.Items, DataMode: model.DataModeRemote}, nil
}

func (c *RemoteClient) GetCustomerManagement(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerManagement, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return model.CustomerManagement{}, err
	}
	var result model.CustomerManagement
	if err := c.get(ctx, scope, customerPath(customerUID)+"/management", nil, &result); err != nil {
		return model.CustomerManagement{}, err
	}
	if result.Profile.CustomerUID != customerUID {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorInvalidResponse, Message: "客户管理信息与当前客户不一致"}
	}
	if result.Managers == nil {
		result.Managers = make([]model.CustomerManagerOption, 0)
	}
	if result.AuditLogs == nil {
		result.AuditLogs = make([]model.CustomerManagementAudit, 0)
	}
	return result, nil
}

func (c *RemoteClient) UpdateCustomerManagement(ctx context.Context, scope RequestScope, input request.UpdateCustomerManagementRequest) (model.CustomerManagement, error) {
	payload := struct {
		ServiceStartedAt *string `json:"service_started_at"`
		ServiceEndsAt    *string `json:"service_ends_at"`
		ManagerUID       *string `json:"manager_uid"`
		ManagerName      *string `json:"manager_name"`
		ExpectedVersion  uint    `json:"expected_version"`
	}{
		ServiceStartedAt: input.ServiceStartedAt,
		ServiceEndsAt:    input.ServiceEndsAt,
		ExpectedVersion:  input.ExpectedVersion,
	}
	if input.ManagerUID != "" {
		payload.ManagerUID = &input.ManagerUID
		payload.ManagerName = &input.ManagerName
	}
	var result model.CustomerManagement
	if err := c.doJSON(ctx, scope, http.MethodPut, customerPath(input.CustomerUID)+"/management", nil, payload, &result); err != nil {
		return model.CustomerManagement{}, err
	}
	if result.Profile.CustomerUID != input.CustomerUID || result.Profile.Version < input.ExpectedVersion {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorInvalidResponse, Message: "客户管理保存回读不一致"}
	}
	return result, nil
}

func (c *RemoteClient) CreateCustomerManager(ctx context.Context, scope RequestScope, input request.CreateCustomerManagerRequest) (model.CustomerManagerOption, error) {
	payload := struct {
		ManagerName string `json:"manager_name"`
	}{ManagerName: input.ManagerName}
	var result model.CustomerManagerOption
	if err := c.doJSON(ctx, scope, http.MethodPost, customerPath(input.CustomerUID)+"/managers", nil, payload, &result); err != nil {
		return model.CustomerManagerOption{}, err
	}
	if result.ManagerUID == "" || result.ManagerName != input.ManagerName || !result.Active {
		return model.CustomerManagerOption{}, &ContractError{Kind: ErrorInvalidResponse, Message: "新增客户经理回读不一致"}
	}
	return result, nil
}

func (c *RemoteClient) ListCustomerManagers(ctx context.Context, scope RequestScope, includeInactive bool) ([]model.CustomerManagerOption, error) {
	var result struct {
		Items []model.CustomerManagerOption `json:"items"`
	}
	values := url.Values{"include_inactive": {strconv.FormatBool(includeInactive)}}
	if err := c.get(ctx, scope, "/v1/customer-managers", values, &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = make([]model.CustomerManagerOption, 0)
	}
	return result.Items, nil
}

func (c *RemoteClient) CreateManagerDirectory(ctx context.Context, scope RequestScope, managerName string) (model.CustomerManagerOption, error) {
	payload := struct {
		ManagerName string `json:"manager_name"`
	}{ManagerName: managerName}
	var result model.CustomerManagerOption
	if err := c.doJSON(ctx, scope, http.MethodPost, "/v1/customer-managers", nil, payload, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *RemoteClient) DeactivateCustomerManager(ctx context.Context, scope RequestScope, managerUID string) (model.CustomerManagerOption, error) {
	if err := validateStableID("manager_uid", managerUID); err != nil {
		return model.CustomerManagerOption{}, err
	}
	var result model.CustomerManagerOption
	path := "/v1/customer-managers/" + url.PathEscape(managerUID) + "/deactivate"
	if err := c.doJSON(ctx, scope, http.MethodPost, path, nil, struct{}{}, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *RemoteClient) GetManagerPortfolio(ctx context.Context, scope RequestScope, managerUID string) (model.ManagerPortfolio, error) {
	if err := validateStableID("manager_uid", managerUID); err != nil {
		return model.ManagerPortfolio{}, err
	}
	var result model.ManagerPortfolio
	path := "/v1/customer-managers/" + url.PathEscape(managerUID) + "/customers"
	if err := c.get(ctx, scope, path, nil, &result); err != nil {
		return result, err
	}
	if result.Items == nil {
		result.Items = make([]model.CustomerPortfolioItem, 0)
	}
	return result, nil
}

func (c *RemoteClient) AssignCustomerManager(ctx context.Context, scope RequestScope, input request.AssignCustomerManagerRequest) (model.CustomerManagement, error) {
	payload := struct {
		CustomerUID     string  `json:"customer_uid"`
		ManagerUID      *string `json:"manager_uid"`
		ExpectedVersion uint    `json:"expected_version"`
	}{CustomerUID: input.CustomerUID, ExpectedVersion: input.ExpectedVersion}
	if input.ManagerUID != "" {
		payload.ManagerUID = &input.ManagerUID
	}
	var result model.CustomerManagement
	if err := c.doJSON(ctx, scope, http.MethodPost, "/v1/customer-manager-assignments", nil, payload, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *RemoteClient) ListPendingMeetingReviews(ctx context.Context, scope RequestScope) (model.PendingMeetingReviewList, error) {
	values := url.Values{"review_type": {"customer_match"}, "limit": {"100"}}
	var result model.PendingMeetingReviewList
	if err := c.get(ctx, scope, "/v1/pending-reviews", values, &result); err != nil {
		return result, err
	}
	if result.Items == nil {
		result.Items = make([]model.PendingMeetingReview, 0)
	}
	filtered := make([]model.PendingMeetingReview, 0, len(result.Items))
	for _, item := range result.Items {
		if item.SourceType == model.SourceSystemFeishuMeeting || item.SourceType == model.SourceSystemFeishuMinutes {
			filtered = append(filtered, item)
		}
	}
	result.Items, result.Total = filtered, len(filtered)
	return result, nil
}

func (c *RemoteClient) ResolvePendingMeeting(ctx context.Context, scope RequestScope, input request.ResolvePendingMeetingRequest) (model.PendingMeetingResolution, error) {
	if err := validateStableID("review_id", input.ReviewID); err != nil {
		return model.PendingMeetingResolution{}, err
	}
	payload := struct {
		CustomerUID string `json:"customer_uid"`
	}{CustomerUID: input.CustomerUID}
	var result model.PendingMeetingResolution
	path := "/v1/pending-reviews/" + url.PathEscape(input.ReviewID) + "/resolve-customer-match"
	if err := c.doJSON(ctx, scope, http.MethodPost, path, nil, payload, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *RemoteClient) SearchAllEvidence(ctx context.Context, scope RequestScope, input request.GlobalEvidenceSearchRequest) (model.GlobalEvidenceSearchResult, error) {
	var result model.GlobalEvidenceSearchResult
	if err := c.doJSON(ctx, scope, http.MethodPost, "/v1/evidence-search", nil, input, &result); err != nil {
		return result, err
	}
	if result.Items == nil {
		result.Items = make([]model.GlobalEvidenceSearchItem, 0)
	}
	return result, nil
}

func (c *RemoteClient) ListWeeklyFollowUps(ctx context.Context, scope RequestScope, customerUID string) ([]model.WeeklyFollowUp, error) {
	var result struct {
		Items []model.WeeklyFollowUp `json:"items"`
	}
	if err := c.get(ctx, scope, customerPath(customerUID)+"/weekly-follow-ups", nil, &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = make([]model.WeeklyFollowUp, 0)
	}
	return result.Items, nil
}

func (c *RemoteClient) UpdateWeeklyFollowUp(ctx context.Context, scope RequestScope, input request.UpdateWeeklyFollowUpRequest) (model.WeeklyFollowUp, error) {
	var result model.WeeklyFollowUp
	path := customerPath(input.CustomerUID) + "/weekly-follow-ups/" + url.PathEscape(input.WeekStart)
	if err := c.doJSON(ctx, scope, http.MethodPut, path, nil, input, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *RemoteClient) ListCompanyWeeklyFollowUps(ctx context.Context, scope RequestScope, weekStart string) ([]model.WeeklyFollowUp, error) {
	var result struct {
		Items []model.WeeklyFollowUp `json:"items"`
	}
	if err := c.get(ctx, scope, "/v1/weekly-follow-ups", url.Values{"week_start": {weekStart}}, &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = make([]model.WeeklyFollowUp, 0)
	}
	return result.Items, nil
}

func (c *RemoteClient) GetCustomerManager(ctx context.Context, scope RequestScope, customerUID string) (model.ManagerAssignment, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return model.ManagerAssignment{}, err
	}
	var result model.ManagerAssignment
	if err := c.get(ctx, scope, customerPath(customerUID)+"/manager", nil, &result); err != nil {
		return model.ManagerAssignment{}, err
	}
	if err := validateManagerAssignment(result); err != nil {
		return model.ManagerAssignment{}, err
	}
	return result, nil
}

func (c *RemoteClient) GetCustomerState(ctx context.Context, scope RequestScope, customerUID string) (model.CustomerState, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return model.CustomerState{}, err
	}
	var wire struct {
		model.CustomerState
		State        model.CustomerState `json:"state"`
		RebuiltAt    time.Time           `json:"rebuilt_at"`
		DataCutoffAt time.Time           `json:"data_cutoff_at"`
	}
	if err := c.get(ctx, scope, customerPath(customerUID)+"/state", nil, &wire); err != nil {
		return model.CustomerState{}, err
	}
	result := wire.CustomerState
	if result.Summary == "" && (wire.State.Summary != "" || len(wire.State.Risks) > 0 || len(wire.State.Commitments) > 0 || len(wire.State.ActionItems) > 0) {
		result = wire.State
	}
	if result.UpdatedAt.IsZero() {
		result.UpdatedAt = wire.RebuiltAt
		if result.UpdatedAt.IsZero() {
			result.UpdatedAt = wire.DataCutoffAt
		}
	}
	ensureStateSlices(&result)
	return result, nil
}

func (c *RemoteClient) GetCustomerTimeline(ctx context.Context, scope RequestScope, customerUID string) (pluginresponse.Timeline, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return pluginresponse.Timeline{}, err
	}
	values := url.Values{"limit": {"100"}}
	var result pluginresponse.Timeline
	if err := c.get(ctx, scope, customerPath(customerUID)+"/timeline", values, &result); err != nil {
		return pluginresponse.Timeline{}, err
	}
	seenCursors := make(map[string]struct{})
	for result.NextCursor != "" {
		cursor := result.NextCursor
		if _, exists := seenCursors[cursor]; exists {
			return pluginresponse.Timeline{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了重复时间线游标"}
		}
		seenCursors[cursor] = struct{}{}
		if len(seenCursors) > 1000 {
			return pluginresponse.Timeline{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务时间线分页超过安全上限"}
		}
		nextValues := cloneValues(values)
		nextValues.Set("before", cursor)
		var next pluginresponse.Timeline
		if err := c.get(ctx, scope, customerPath(customerUID)+"/timeline", nextValues, &next); err != nil {
			return pluginresponse.Timeline{}, err
		}
		result.Items = append(result.Items, next.Items...)
		result.NextCursor = next.NextCursor
	}
	if result.Items == nil {
		result.Items = make([]model.TimelineEvent, 0)
	}
	filtered := make([]model.TimelineEvent, 0, len(result.Items))
	for index := range result.Items {
		item := result.Items[index]
		if item.SourceSystem == "" {
			item.SourceSystem = sourceSystemFromWire(string(item.SourceType))
		}
		if !isAllowedCustomerEvidenceSource(item.SourceSystem) {
			continue
		}
		switch item.EventType {
		case "meeting":
			item.SourceType = model.SourceTypeMeeting
			if item.Title == "" {
				item.Title = item.Summary
			}
			if item.MeetingSummaryStatus == "" {
				switch {
				case item.MeetingSummary != "":
					item.MeetingSummaryStatus = model.MeetingSummaryConfirmed
				case item.ContentAvailable || strings.TrimSpace(item.Content) != "":
					item.MeetingSummaryStatus = model.MeetingSummaryPending
				default:
					item.MeetingSummaryStatus = model.MeetingSummaryMissing
				}
			}
			if !validMeetingSummaryStatus(item.MeetingSummaryStatus) {
				return pluginresponse.Timeline{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效会议摘要状态"}
			}
		case "chat_message":
			item.SourceType = model.SourceTypeChat
			if item.ActorRole == "internal" {
				item.ActorRole = "staff"
			}
			if item.Title == "" || item.Title == item.Summary {
				if item.ActorRole == "customer" {
					item.Title = "客户消息"
				} else {
					item.Title = "服务消息"
				}
			}
		default:
			continue
		}
		if item.RunID == "" {
			item.RunID = item.CleaningRunID
			if item.RunID == "" {
				item.RunID = "unknown"
			}
		}
		filtered = append(filtered, item)
	}
	result.Items = filtered
	return result, nil
}

func (c *RemoteClient) GetEvidence(ctx context.Context, scope RequestScope, customerUID, eventID string) (model.Evidence, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return model.Evidence{}, err
	}
	if err := validateStableID("event_id", eventID); err != nil {
		return model.Evidence{}, err
	}
	var result model.Evidence
	path := customerPath(customerUID) + "/evidence/" + url.PathEscape(eventID)
	if err := c.get(ctx, scope, path, nil, &result); err != nil {
		return model.Evidence{}, err
	}
	normalizeRemoteEvidence(&result)
	if result.CustomerUID != "" && result.CustomerUID != strings.TrimSpace(customerUID) {
		return model.Evidence{}, &ContractError{Kind: ErrorInvalidResponse, Message: "证据 customer_uid 与请求不一致"}
	}
	if !isAllowedCustomerEvidenceSource(result.SourceSystem) {
		return model.Evidence{}, &ContractError{Kind: ErrorSourceMissing, Message: "该证据不是明确的微信聊天或飞书会议来源"}
	}
	return result, nil
}

func (c *RemoteClient) SearchEvidence(ctx context.Context, scope RequestScope, customerUID, query string, limit int) ([]model.Evidence, error) {
	if err := validateCustomerUID(customerUID); err != nil {
		return nil, err
	}
	payload := struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}{Query: strings.TrimSpace(query), Limit: limit}
	if payload.Query == "" {
		return nil, &ContractError{Kind: ErrorInvalidRequest, Message: "证据搜索词不能为空"}
	}
	result := struct {
		Items []model.TimelineEvent `json:"items"`
	}{Items: make([]model.TimelineEvent, 0)}
	if err := c.doJSON(ctx, scope, http.MethodPost, customerPath(customerUID)+"/evidence-search", nil, payload, &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = make([]model.TimelineEvent, 0)
	}
	contextValues := url.Values{"limit": {"100"}}
	var aiContext struct {
		CustomerUID     string                `json:"customer_uid"`
		DataCutoffAt    time.Time             `json:"data_cutoff_at"`
		SourceFreshness string                `json:"source_freshness"`
		Events          []model.TimelineEvent `json:"events"`
	}
	if err := c.get(ctx, scope, customerPath(customerUID)+"/ai-context", contextValues, &aiContext); err != nil {
		return nil, err
	}
	if aiContext.CustomerUID != strings.TrimSpace(customerUID) {
		return nil, &ContractError{Kind: ErrorInvalidResponse, Message: "AI context customer_uid 与当前会话客户不一致"}
	}
	allowed := make(map[string]model.TimelineEvent, len(aiContext.Events))
	for _, item := range aiContext.Events {
		allowed[item.EventID] = item
	}
	filtered := make([]model.Evidence, 0, len(result.Items))
	for _, item := range result.Items {
		contextItem, ok := allowed[item.EventID]
		if !ok {
			continue
		}
		sourceSystem := sourceSystemFromWire(string(item.SourceType))
		if !isAllowedCustomerEvidenceSource(sourceSystem) {
			continue
		}
		sourceType := model.SourceTypeMeeting
		if sourceSystem == model.SourceSystemWeChatChat || sourceSystem == model.SourceSystemFeishuChat {
			sourceType = model.SourceTypeChat
		}
		occurredAt := item.OccurredAt
		filtered = append(filtered, model.Evidence{
			EventID: item.EventID, CustomerUID: customerUID, SourceType: sourceType,
			SourceSystem: sourceSystem, SourceFreshness: firstNonEmpty(item.SourceFreshness, contextItem.SourceFreshness, aiContext.SourceFreshness),
			ExternalObjectType: firstNonEmpty(item.Title, contextItem.Title, string(sourceSystem)), ExternalID: item.EventID,
			Content: firstNonEmpty(item.Content, contextItem.Content), ContentHash: firstNonEmpty(item.EvidenceHash, contextItem.EvidenceHash),
			CapturedAt: occurredAt, OccurredAt: &occurredAt, DataAsOf: aiContext.DataCutoffAt,
		})
	}
	return filtered, nil
}

func (c *RemoteClient) ReviewMeetingSummary(ctx context.Context, scope RequestScope, input request.ReviewMeetingSummaryRequest) (model.MeetingSummaryReviewResult, error) {
	candidates, err := c.listSummaryCandidates(ctx, scope, input.CustomerUID)
	if err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	original, ok := findSummaryCandidate(candidates, input.CandidateID)
	if !ok || original.EventID != input.EventID || original.CustomerUID != input.CustomerUID {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorNotFound, Message: "当前客户的会议摘要候选不存在"}
	}
	if original.EvidenceContentHash != input.EvidenceContentHash {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorConflict, Message: "会议证据哈希已变化，请刷新后重试"}
	}
	if original.Version != input.ExpectedVersion {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorConflict, Message: "会议摘要审核版本已变化，请刷新后重试"}
	}
	if original.Status != model.MeetingSummaryPending {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorConflict, Message: "会议摘要候选已被审核，请刷新后重试"}
	}

	target := original
	if input.Decision == string(model.MeetingSummaryConfirmed) && input.Summary != input.CandidateSummary {
		target, err = c.createEditedSummaryCandidate(ctx, scope, input)
		if err != nil {
			return model.MeetingSummaryReviewResult{}, err
		}
		if target.Status == model.MeetingSummaryConfirmed {
			return c.summaryCandidateResult(ctx, scope, target)
		}
		if _, err := c.reviewSummaryCandidate(ctx, scope, input.CustomerUID, original.CandidateID, string(model.MeetingSummaryRejected), "由女娲插件编辑后替换为候选 "+target.CandidateID); err != nil {
			return model.MeetingSummaryReviewResult{}, err
		}
	}
	reviewed, err := c.reviewSummaryCandidate(ctx, scope, input.CustomerUID, target.CandidateID, input.Decision, input.Reason)
	if err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	return c.summaryCandidateResult(ctx, scope, reviewed)
}

func (c *RemoteClient) GetSourceHealth(ctx context.Context, scope RequestScope) (pluginresponse.SourceHealth, error) {
	var result pluginresponse.SourceHealth
	if err := c.get(ctx, scope, "/v1/source-health", nil, &result); err != nil {
		return pluginresponse.SourceHealth{}, err
	}
	if result.Items == nil {
		result.Items = make([]model.SourceHealth, 0)
	}
	for _, item := range result.Items {
		if item.SourceType == "" || !validRequiredSourceStatus(item.Status) {
			return pluginresponse.SourceHealth{}, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效来源健康状态"}
		}
	}
	result.DataMode = model.DataModeRemote
	return result, nil
}

func (c *RemoteClient) GetCleaningSummary(ctx context.Context, scope RequestScope, query request.CleaningSummaryQuery) (pluginresponse.CleaningSummary, error) {
	page := normalizePage(query.Page)
	pageSize := normalizePageSize(query.PageSize)
	values := url.Values{"page": {strconv.Itoa(page)}, "page_size": {strconv.Itoa(pageSize)}}
	var runs pluginresponse.CleaningRunList
	if err := c.get(ctx, scope, "/v1/cleaning/runs", values, &runs); err != nil {
		return pluginresponse.CleaningSummary{}, err
	}
	var pending model.PendingReviewSummary
	if err := c.get(ctx, scope, "/v1/pending-reviews", url.Values{"summary": {"true"}}, &pending); err != nil {
		return pluginresponse.CleaningSummary{}, err
	}
	if runs.Items == nil {
		runs.Items = make([]model.CleaningRun, 0)
	}
	if pending.ByType == nil {
		pending.ByType = make(map[string]int)
	}
	return pluginresponse.CleaningSummary{Runs: runs.Items, PendingReviews: pending, Total: runs.Total, Page: page, PageSize: pageSize, DataMode: model.DataModeRemote}, nil
}

func (c *RemoteClient) GetCleaningRun(ctx context.Context, scope RequestScope, runID string) (model.CleaningRun, error) {
	if err := validateStableID("run_id", runID); err != nil {
		return model.CleaningRun{}, err
	}
	var result model.CleaningRun
	if err := c.get(ctx, scope, "/v1/cleaning/runs/"+url.PathEscape(runID), nil, &result); err != nil {
		return model.CleaningRun{}, err
	}
	return result, nil
}

func validateStableID(field, value string) error {
	value = strings.TrimSpace(value)
	if !stableIDPattern.MatchString(value) {
		return &ContractError{Kind: ErrorInvalidRequest, Message: field + " 格式无效"}
	}
	return nil
}

func sourceSystemFromWire(value string) model.SourceSystem {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(model.SourceSystemWeChatChat):
		return model.SourceSystemWeChatChat
	case string(model.SourceSystemFeishuChat):
		return model.SourceSystemFeishuChat
	case string(model.SourceSystemFeishuMeeting):
		return model.SourceSystemFeishuMeeting
	case string(model.SourceSystemFeishuMinutes):
		return model.SourceSystemFeishuMinutes
	default:
		return ""
	}
}

func (c *RemoteClient) listSummaryCandidates(ctx context.Context, scope RequestScope, customerUID string) ([]remoteSummaryCandidate, error) {
	var result struct {
		Items []remoteSummaryCandidate `json:"items"`
	}
	if err := c.get(ctx, scope, customerPath(customerUID)+"/meeting-summary-candidates", url.Values{"limit": {"100"}}, &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		result.Items = make([]remoteSummaryCandidate, 0)
	}
	for _, item := range result.Items {
		if item.CustomerUID != customerUID || item.CandidateID == "" || item.EventID == "" || item.EvidenceContentHash == "" || !validMeetingSummaryStatus(item.Status) || item.Status == model.MeetingSummaryMissing {
			return nil, &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效会议摘要候选"}
		}
	}
	for index := range result.Items {
		version, err := c.getSummaryCandidateVersion(ctx, scope, customerUID, result.Items[index])
		if err != nil {
			return nil, err
		}
		result.Items[index].Version = version
	}
	return result.Items, nil
}

func (c *RemoteClient) getSummaryCandidateVersion(ctx context.Context, scope RequestScope, customerUID string, candidate remoteSummaryCandidate) (uint, error) {
	var result struct {
		Candidate remoteSummaryCandidate `json:"candidate"`
		Versions  []struct {
			VersionNumber uint   `json:"version_number"`
			Summary       string `json:"summary"`
			EvidenceHash  string `json:"evidence_content_hash"`
		} `json:"versions"`
	}
	path := customerPath(customerUID) + "/meeting-summary-candidates/" + url.PathEscape(candidate.CandidateID) + "/history"
	if err := c.get(ctx, scope, path, nil, &result); err != nil {
		return 0, err
	}
	if result.Candidate.CandidateID != candidate.CandidateID || result.Candidate.CustomerUID != customerUID || result.Candidate.EventID != candidate.EventID || len(result.Versions) == 0 {
		return 0, &ContractError{Kind: ErrorInvalidResponse, Message: "会议摘要版本历史与候选不一致"}
	}
	latest := result.Versions[len(result.Versions)-1]
	if latest.VersionNumber == 0 || latest.Summary != candidate.Summary || latest.EvidenceHash != candidate.EvidenceContentHash {
		return 0, &ContractError{Kind: ErrorInvalidResponse, Message: "会议摘要最新版本缺少正文或证据绑定"}
	}
	return latest.VersionNumber, nil
}

func mergeSummaryCandidates(events []model.TimelineEvent, candidates []remoteSummaryCandidate) {
	latest := make(map[string]remoteSummaryCandidate, len(candidates))
	for _, candidate := range candidates {
		if _, exists := latest[candidate.EventID]; !exists {
			latest[candidate.EventID] = candidate
		}
	}
	for index := range events {
		item := &events[index]
		if item.SourceType != model.SourceTypeMeeting {
			continue
		}
		candidate, ok := latest[item.EventID]
		if !ok {
			continue
		}
		item.MeetingSummaryCandidate = candidate.Summary
		item.MeetingSummaryStatus = candidate.Status
		if candidate.Status == model.MeetingSummaryConfirmed {
			item.MeetingSummary = candidate.Summary
		}
		item.MeetingSummaryReview = &model.MeetingSummaryReview{
			CandidateID: candidate.CandidateID, CandidateSummary: candidate.Summary,
			ReviewerName: candidate.ReviewedBy, ReviewedAt: candidate.ReviewedAt,
			Version: candidate.Version, EvidenceID: item.EvidenceID,
			EvidenceContentHash: candidate.EvidenceContentHash,
		}
	}
}

func candidateVersion(status model.MeetingSummaryStatus) uint {
	if status == model.MeetingSummaryPending {
		return 1
	}
	return 2
}

func findSummaryCandidate(candidates []remoteSummaryCandidate, candidateID string) (remoteSummaryCandidate, bool) {
	for _, candidate := range candidates {
		if candidate.CandidateID == candidateID {
			return candidate, true
		}
	}
	return remoteSummaryCandidate{}, false
}

func (c *RemoteClient) createEditedSummaryCandidate(ctx context.Context, scope RequestScope, input request.ReviewMeetingSummaryRequest) (remoteSummaryCandidate, error) {
	keySource := strings.Join([]string{input.CustomerUID, input.EventID, input.EvidenceContentHash, input.Summary}, "\x00")
	key := fmt.Sprintf("nuwa-customer-intelligence:%x", sha256.Sum256([]byte(keySource)))
	payload := struct {
		EventID       string `json:"event_id"`
		CandidateKey  string `json:"candidate_key"`
		Summary       string `json:"summary"`
		GeneratorType string `json:"generator_type"`
		GeneratorRef  string `json:"generator_ref"`
		RuleVersion   string `json:"rule_version"`
	}{
		EventID: input.EventID, CandidateKey: key, Summary: input.Summary,
		GeneratorType: "manual", GeneratorRef: "nuwa-customer-intelligence",
		RuleVersion: "nuwa-customer-intelligence.v1",
	}
	var result remoteSummaryCandidate
	if err := c.doJSON(ctx, scope, http.MethodPost, customerPath(input.CustomerUID)+"/meeting-summary-candidates", nil, payload, &result); err != nil {
		return remoteSummaryCandidate{}, err
	}
	if result.CustomerUID != input.CustomerUID || result.EventID != input.EventID || result.Summary != input.Summary || result.EvidenceContentHash != input.EvidenceContentHash {
		return remoteSummaryCandidate{}, &ContractError{Kind: ErrorInvalidResponse, Message: "新摘要候选回读与当前客户、会议或证据不一致"}
	}
	return result, nil
}

func (c *RemoteClient) reviewSummaryCandidate(ctx context.Context, scope RequestScope, customerUID, candidateID, action, reason string) (remoteSummaryCandidate, error) {
	payload := struct {
		Action string `json:"action"`
		Reason string `json:"reason,omitempty"`
	}{Action: action, Reason: strings.TrimSpace(reason)}
	path := customerPath(customerUID) + "/meeting-summary-candidates/" + url.PathEscape(candidateID) + "/review"
	var result remoteSummaryCandidate
	if err := c.doJSON(ctx, scope, http.MethodPost, path, nil, payload, &result); err != nil {
		return remoteSummaryCandidate{}, err
	}
	if result.CustomerUID != customerUID || result.CandidateID != candidateID || result.Status != model.MeetingSummaryStatus(action) {
		return remoteSummaryCandidate{}, &ContractError{Kind: ErrorInvalidResponse, Message: "摘要审核回读与请求不一致"}
	}
	return result, nil
}

func (c *RemoteClient) summaryCandidateResult(ctx context.Context, scope RequestScope, candidate remoteSummaryCandidate) (model.MeetingSummaryReviewResult, error) {
	customer, err := c.GetCustomer(ctx, scope, candidate.CustomerUID)
	if err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	version := candidate.Version
	if version == 0 {
		version = candidateVersion(candidate.Status)
	}
	return model.MeetingSummaryReviewResult{
		CustomerUID: candidate.CustomerUID, EventID: candidate.EventID, CandidateID: candidate.CandidateID,
		Status: candidate.Status, Summary: candidate.Summary, Candidate: candidate.Summary,
		ReviewerName: candidate.ReviewedBy, ReviewedAt: candidate.ReviewedAt,
		Version: version, EvidenceID: candidate.EventID,
		EvidenceContentHash: candidate.EvidenceContentHash, DataAsOf: customer.DataAsOf, DataMode: model.DataModeRemote,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func isAllowedCustomerEvidenceSource(source model.SourceSystem) bool {
	switch source {
	case model.SourceSystemWeChatChat, model.SourceSystemFeishuChat, model.SourceSystemFeishuMeeting, model.SourceSystemFeishuMinutes:
		return true
	default:
		return false
	}
}

func validMeetingSummaryStatus(status model.MeetingSummaryStatus) bool {
	switch status {
	case model.MeetingSummaryPending, model.MeetingSummaryConfirmed, model.MeetingSummaryRejected, model.MeetingSummaryMissing:
		return true
	default:
		return false
	}
}

func normalizeRemoteEvidence(item *model.Evidence) {
	if item.SourceSystem == "" {
		item.SourceSystem = sourceSystemFromWire(string(item.SourceType))
	}
	switch item.SourceSystem {
	case model.SourceSystemWeChatChat, model.SourceSystemFeishuChat:
		item.SourceType = model.SourceTypeChat
	case model.SourceSystemFeishuMeeting, model.SourceSystemFeishuMinutes:
		item.SourceType = model.SourceTypeMeeting
	}
	if item.ExternalID == "" {
		item.ExternalID = item.SourceRecordID
	}
	if item.CapturedAt.IsZero() && item.IngestedAt != nil {
		item.CapturedAt = *item.IngestedAt
	}
	if item.DataAsOf.IsZero() {
		if item.IngestedAt != nil {
			item.DataAsOf = *item.IngestedAt
		} else if item.OccurredAt != nil {
			item.DataAsOf = *item.OccurredAt
		}
	}
}

func (c *RemoteClient) get(ctx context.Context, scope RequestScope, path string, values url.Values, out any) error {
	return c.doJSON(ctx, scope, http.MethodGet, path, values, nil, out)
}

func (c *RemoteClient) doJSON(ctx context.Context, scope RequestScope, method, path string, values url.Values, body any, out any) error {
	if err := validateScope(scope); err != nil {
		return err
	}
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(c.baseURL.Path, "/") + path
	endpoint.RawQuery = values.Encode()

	var bodyReader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &ContractError{Kind: ErrorInvalidRequest, Message: "请求编码失败", Cause: err}
		}
		bodyReader = bytes.NewReader(encoded)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, method, endpoint.String(), bodyReader)
	if err != nil {
		return &ContractError{Kind: ErrorInvalidRequest, Message: "创建共享服务请求失败", Cause: err}
	}
	httpRequest.Header.Set("Accept", "application/json")
	if body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	httpRequest.Header.Set("X-Tenant-ID", strconv.FormatUint(uint64(scope.TenantID), 10))
	httpRequest.Header.Set("X-Nuwa-User-ID", strconv.FormatUint(uint64(scope.UserID), 10))
	httpRequest.Header.Set("X-Nuwa-Org-ID", strconv.FormatUint(uint64(scope.OrgID), 10))
	httpRequest.Header.Set("X-Nuwa-Authority-ID", strconv.FormatUint(uint64(scope.AuthorityID), 10))
	if scope.RequestID != "" {
		httpRequest.Header.Set("X-Request-ID", scope.RequestID)
	}
	if strings.TrimSpace(scope.UserName) != "" {
		httpRequest.Header.Set("X-Actor-Name", url.QueryEscape(strings.TrimSpace(scope.UserName)))
	}
	token := c.token
	if len(c.tokenByUser) > 0 {
		var ok bool
		token, ok = c.tokenByUser[scope.UserID]
		if !ok {
			return &ContractError{Kind: ErrorPermissionDenied, Message: "当前女娲用户尚未配置客户数据权限", RequestID: scope.RequestID}
		}
	}
	if token != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+token)
	}

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return &ContractError{Kind: ErrorServiceUnavailable, Message: "共享客户数据服务不可用", RequestID: scope.RequestID, Retryable: true, Cause: err}
	}
	defer httpResponse.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(httpResponse.Body, maxResponseBytes+1))
	if err != nil {
		return &ContractError{Kind: ErrorServiceUnavailable, Message: "读取共享客户数据服务响应失败", RequestID: scope.RequestID, Retryable: true, Cause: err}
	}
	if len(payload) > maxResponseBytes {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享客户数据服务响应超过大小限制", RequestID: scope.RequestID}
	}
	if httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return decodeContractError(httpResponse.StatusCode, payload, scope.RequestID)
	}
	if err := decodeSuccess(payload, out); err != nil {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享客户数据服务响应不符合合同", RequestID: scope.RequestID, Cause: err}
	}
	return nil
}

func decodeSuccess(payload []byte, out any) error {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return err
	}
	if len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		return json.Unmarshal(envelope.Data, out)
	}
	return json.Unmarshal(payload, out)
}

func decodeContractError(status int, payload []byte, requestID string) error {
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return &ContractError{Kind: kindFromStatus(status), Message: http.StatusText(status), RequestID: requestID, Retryable: status >= 500, Cause: err}
	}
	code := envelope.Error.Code
	message := envelope.Error.Message
	if code == "" {
		code = envelope.Code
	}
	if message == "" {
		message = envelope.Message
	}
	kind := ErrorKind(code)
	if !knownErrorKind(kind) {
		kind = kindFromStatus(status)
	}
	if message == "" {
		message = http.StatusText(status)
	}
	return &ContractError{Kind: kind, Message: message, RequestID: requestID, Retryable: kind == ErrorServiceUnavailable}
}

func knownErrorKind(kind ErrorKind) bool {
	switch kind {
	case ErrorPermissionDenied, ErrorNotFound, ErrorPending, ErrorStale, ErrorSourceMissing, ErrorServiceUnavailable, ErrorInvalidResponse, ErrorInvalidRequest, ErrorConflict:
		return true
	default:
		return false
	}
}

func kindFromStatus(status int) ErrorKind {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrorPermissionDenied
	case http.StatusNotFound:
		return ErrorNotFound
	case http.StatusConflict:
		return ErrorPending
	case http.StatusPreconditionFailed:
		return ErrorStale
	case http.StatusFailedDependency:
		return ErrorSourceMissing
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return ErrorInvalidRequest
	default:
		return ErrorServiceUnavailable
	}
}

func validateScope(scope RequestScope) error {
	if scope.TenantID == 0 || scope.UserID == 0 {
		return &ContractError{Kind: ErrorPermissionDenied, Message: "缺少可信租户或用户作用域", RequestID: scope.RequestID}
	}
	return nil
}

func validateCustomerUID(customerUID string) error {
	customerUID = strings.TrimSpace(customerUID)
	if customerUID == "" {
		return &ContractError{Kind: ErrorInvalidRequest, Message: "customer_uid 不能为空"}
	}
	if !stableIDPattern.MatchString(customerUID) {
		return &ContractError{Kind: ErrorInvalidRequest, Message: "customer_uid 格式无效"}
	}
	return nil
}

func customerPath(customerUID string) string {
	return "/v1/customers/" + url.PathEscape(strings.TrimSpace(customerUID))
}

func setQuery(values url.Values, key, value string) {
	if value = strings.TrimSpace(value); value != "" {
		values.Set(key, value)
	}
}

func cloneValues(values url.Values) url.Values {
	cloned := make(url.Values, len(values))
	for key, entries := range values {
		cloned[key] = append([]string(nil), entries...)
	}
	return cloned
}

func normalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

func normalizePageSize(pageSize int) int {
	if pageSize < 1 {
		return 20
	}
	if pageSize > 100 {
		return 100
	}
	return pageSize
}

func ensureStateSlices(state *model.CustomerState) {
	if state.Risks == nil {
		state.Risks = make([]string, 0)
	}
	if state.Commitments == nil {
		state.Commitments = make([]string, 0)
	}
	if state.ActionItems == nil {
		state.ActionItems = make([]string, 0)
	}
}

func validateCustomerProjection(customer model.CustomerSummary) error {
	if err := validateCustomerUID(customer.CustomerUID); err != nil {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效 customer_uid", Cause: err}
	}
	if strings.TrimSpace(customer.DisplayName) == "" {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务客户投影缺少显示名"}
	}
	if err := validateManagerAssignment(customer.Manager); err != nil {
		return err
	}
	if !validRequiredSourceStatus(customer.SourceStatus) {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务客户投影包含无效来源状态"}
	}
	if err := validateDashboardProjection(customer); err != nil {
		return err
	}
	return nil
}

func normalizeRemoteCustomerProjection(customer *model.CustomerSummary) {
	if customer.Aliases == nil {
		customer.Aliases = make([]string, 0)
	}
	if customer.Achievements == nil {
		customer.Achievements = make([]model.EvidenceBackedText, 0)
	}
	if customer.LandedSkills == nil {
		customer.LandedSkills = make([]model.EvidenceBackedText, 0)
	}
	if customer.Manager.Status == "" && customer.ManagerStatusProjection != "" {
		customer.Manager.Status = customer.ManagerStatusProjection
		customer.Manager.ManagerName = customer.ManagerNameProjection
	}
	if customer.DataAsOf.IsZero() && customer.DataCutoffAt != nil {
		customer.DataAsOf = *customer.DataCutoffAt
	}
	if customer.SourceStatus == "" {
		switch customer.SourceFreshness {
		case "fresh":
			customer.SourceStatus = model.SourceStatusHealthy
		case "stale":
			customer.SourceStatus = model.SourceStatusStale
		case "missing":
			customer.SourceStatus = model.SourceStatusMissing
		case "error":
			customer.SourceStatus = model.SourceStatusError
		default:
			customer.SourceStatus = model.SourceStatusUnknown
		}
	}
}

func validateDashboardProjection(customer model.CustomerSummary) error {
	period := customer.ServicePeriod
	if period == nil {
		return nil
	}
	if !validServicePeriodStatus(period.Status) || period.Status == "" {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效服务期状态"}
	}
	if period.SourceStatus != model.ServicePeriodSourceStatusConfirmed && period.Status != model.ServicePeriodStatusUnknown {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "未确认服务期不得标记为在服或过期"}
	}
	switch period.SourceStatus {
	case model.ServicePeriodSourceStatusConfirmed, model.ServicePeriodSourceStatusPending, model.ServicePeriodSourceStatusMissing:
	default:
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效服务期来源状态"}
	}
	switch customer.DashboardProjectionStatus {
	case "", model.DashboardProjectionStatusPending, model.DashboardProjectionStatusMissing:
		if len(customer.Achievements) > 0 || len(customer.LandedSkills) > 0 || customer.CurrentStep != nil || customer.NextStep != nil || customer.NeedsFollowUp != nil {
			return &ContractError{Kind: ErrorInvalidResponse, Message: "未确认看台投影不得携带客户事实"}
		}
		return nil
	case model.DashboardProjectionStatusConfirmed:
		claims := append([]model.EvidenceBackedText{}, customer.Achievements...)
		claims = append(claims, customer.LandedSkills...)
		if customer.CurrentStep != nil {
			claims = append(claims, *customer.CurrentStep)
		}
		if customer.NextStep != nil {
			claims = append(claims, *customer.NextStep)
		}
		for _, claim := range claims {
			if strings.TrimSpace(claim.Text) == "" || len(claim.EvidenceEventIDs) == 0 {
				return &ContractError{Kind: ErrorInvalidResponse, Message: "客户看台结论缺少文本或证据 ID"}
			}
			for _, evidenceID := range claim.EvidenceEventIDs {
				if strings.TrimSpace(evidenceID) == "" {
					return &ContractError{Kind: ErrorInvalidResponse, Message: "客户看台结论包含空证据 ID"}
				}
			}
		}
		return nil
	default:
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效看台投影状态"}
	}
}

func validateManagerAssignment(assignment model.ManagerAssignment) error {
	if !validManagerStatus(assignment.Status) || assignment.Status == "" {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "共享服务返回了无效客户经理归属状态"}
	}
	if assignment.Status == model.ManagerStatusConfirmed && strings.TrimSpace(assignment.ManagerName) == "" {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "confirmed 归属缺少客户经理"}
	}
	if assignment.Status == model.ManagerStatusNoOwner && (assignment.ManagerUID != "" || assignment.ManagerName != "") {
		return &ContractError{Kind: ErrorInvalidResponse, Message: "no_owner 归属不应携带客户经理"}
	}
	return nil
}

func validRequiredSourceStatus(status model.SourceStatus) bool {
	return status != "" && validSourceStatus(status)
}

func (e *ContractError) GoString() string {
	return fmt.Sprintf("ContractError{Kind:%q, Message:%q, RequestID:%q}", e.Kind, e.Message, e.RequestID)
}
