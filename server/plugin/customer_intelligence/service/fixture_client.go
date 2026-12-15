package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
)

type FixtureClient struct {
	mu         sync.RWMutex
	customers  []model.CustomerSummary
	details    map[string]model.CustomerDetail
	evidence   map[string]model.Evidence
	health     []model.SourceHealth
	runs       []model.CleaningRun
	pending    model.PendingReviewSummary
	management map[string]model.CustomerManagement
}

func NewFixtureClient() *FixtureClient {
	dataAsOf := fixtureTime("2026-08-10T18:30:00+08:00")
	lastActivity := fixtureTime("2026-08-10T16:20:00+08:00")
	sourceRow := 12
	score := 1.0
	confirmedAt := fixtureTime("2026-08-10T18:00:00+08:00")

	customers := []model.CustomerSummary{
		{
			CustomerUID: "cust_fixture_001", DisplayName: "合成客户甲", Aliases: []string{"甲公司（合成）"},
			Manager:      model.ManagerAssignment{Status: model.ManagerStatusConfirmed, ManagerUID: "mgr_fixture_001", ManagerName: "合成经理周", SourceFile: "fixture/project_manager_archive_match.csv", SourceRow: &sourceRow, MatchMethod: "exact_fixture", MatchScore: &score, ConfirmedAt: &confirmedAt, RuleVersion: "fixture-v1", EvidenceNote: "合成强证据，仅用于开发验证"},
			StateSummary: "合成数据：已完成方案会，待确认下一次复盘时间。", LastActivityAt: &lastActivity,
			DataAsOf: dataAsOf, SourceStatus: model.SourceStatusStale, DataMode: model.DataModeFixture,
		},
		{
			CustomerUID: "cust_fixture_002", DisplayName: "合成客户乙", Aliases: []string{},
			Manager:      model.ManagerAssignment{Status: model.ManagerStatusNoOwner, RuleVersion: "fixture-v1", EvidenceNote: "已确认尚未分配"},
			StateSummary: "合成数据：首次需求访谈已归档。", LastActivityAt: nil,
			DataAsOf: dataAsOf, SourceStatus: model.SourceStatusHealthy, DataMode: model.DataModeFixture,
		},
		{
			CustomerUID: "cust_fixture_003", DisplayName: "合成客户丙", Aliases: []string{"丙项目（合成）"},
			Manager:      model.ManagerAssignment{Status: model.ManagerStatusPending, RuleVersion: "fixture-v1", EvidenceNote: "证据不足，待人工确认；未伪造经理"},
			StateSummary: "合成数据：归属和部分来源仍在复核。", LastActivityAt: nil,
			DataAsOf: dataAsOf, SourceStatus: model.SourceStatusMissing, DataMode: model.DataModeFixture,
		},
		{
			CustomerUID: "cust_fixture_004", DisplayName: "合成客户丁", Aliases: []string{},
			Manager:      model.ManagerAssignment{Status: model.ManagerStatusHistorical, ManagerUID: "mgr_fixture_004", ManagerName: "合成历史经理林", RuleVersion: "fixture-v1", EvidenceNote: "仅用于历史追溯，不代表当前归属"},
			StateSummary: "合成数据：仅保留历史归属证据。", LastActivityAt: nil,
			DataAsOf: dataAsOf, SourceStatus: model.SourceStatusHealthy, DataMode: model.DataModeFixture,
		},
	}

	meetingAt := fixtureTime("2026-08-09T15:00:00+08:00")
	chatAt := fixtureTime("2026-08-10T16:20:00+08:00")
	reviewedAt := fixtureTime("2026-08-10T17:00:00+08:00")
	timeline := []model.TimelineEvent{
		{EventID: "evt_fixture_meeting_001", EventType: "meeting", OccurredAt: meetingAt, SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMinutes, Title: "合成飞书妙记方案会", MeetingSummaryCandidate: "客户确认先验证样例，再约复盘时间。", MeetingSummaryStatus: model.MeetingSummaryPending, Content: "合成飞书妙记原文：客户确认本周先完成样例验证，样例通过后再安排复盘。", ContentAvailable: true, EvidenceID: "evt_fixture_meeting_001", EvidenceHash: "sha256:fixture-meeting-001", MeetingSummaryReview: &model.MeetingSummaryReview{CandidateID: "cand_fixture_001", CandidateSummary: "客户确认先验证样例，再约复盘时间。", Version: 1, EvidenceID: "evt_fixture_meeting_001", EvidenceContentHash: "sha256:fixture-meeting-001"}, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		{EventID: "evt_fixture_meeting_002", EventType: "meeting", OccurredAt: meetingAt.Add(-time.Hour), SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMeeting, Title: "合成飞书会议复盘", MeetingSummary: "样例已通过，下周检查实际使用效果。", MeetingSummaryCandidate: "样例已通过，下周检查实际使用效果。", MeetingSummaryStatus: model.MeetingSummaryConfirmed, Content: "合成飞书会议原文：样例已经通过，约定下周检查实际使用效果。", ContentAvailable: true, EvidenceID: "evt_fixture_meeting_002", EvidenceHash: "sha256:fixture-meeting-002", MeetingSummaryReview: &model.MeetingSummaryReview{CandidateID: "cand_fixture_002", CandidateSummary: "样例已通过，下周检查实际使用效果。", ReviewerName: "合成审核员", ReviewedAt: &reviewedAt, Version: 2, EvidenceID: "evt_fixture_meeting_002", EvidenceContentHash: "sha256:fixture-meeting-002"}, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		{EventID: "evt_fixture_meeting_003", EventType: "meeting", OccurredAt: meetingAt.Add(-2 * time.Hour), SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMinutes, Title: "合成飞书妙记候选摘要", MeetingSummaryCandidate: "这条候选摘要与原文不符。", MeetingSummaryStatus: model.MeetingSummaryRejected, Content: "合成飞书妙记原文：会议只确认了待办，并未形成方案结论。", ContentAvailable: true, EvidenceID: "evt_fixture_meeting_003", EvidenceHash: "sha256:fixture-meeting-003", MeetingSummaryReview: &model.MeetingSummaryReview{CandidateID: "cand_fixture_003", CandidateSummary: "这条候选摘要与原文不符。", ReviewerName: "合成审核员", ReviewedAt: &reviewedAt, Version: 2, EvidenceID: "evt_fixture_meeting_003", EvidenceContentHash: "sha256:fixture-meeting-003"}, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		{EventID: "evt_fixture_meeting_004", EventType: "meeting", OccurredAt: meetingAt.Add(-3 * time.Hour), SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMeeting, Title: "合成飞书会议（原文缺失）", MeetingSummaryStatus: model.MeetingSummaryMissing, EvidenceID: "evt_fixture_meeting_004", EvidenceHash: "", RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		{EventID: "evt_fixture_chat_001", EventType: "chat_message", OccurredAt: chatAt, SourceType: model.SourceTypeChat, SourceSystem: model.SourceSystemWeChatChat, Title: "合成微信聊天进展", Summary: "客户确认已收到样例，等待内部反馈。", Content: "合成微信聊天：已收到样例，等待内部反馈。", ContentAvailable: true, ActorRole: "customer", EvidenceID: "evt_fixture_chat_001", EvidenceHash: "sha256:fixture-chat-001", RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
	}
	state := model.CustomerState{
		Summary:     "合成数据：样例已交付，下一步等待客户反馈。",
		Risks:       []string{"数据源已超过示例新鲜度阈值"},
		Commitments: []string{"客户表示会在下一次复盘前给出反馈"},
		ActionItems: []string{"确认下一次复盘时间"},
		UpdatedAt:   dataAsOf,
	}
	details := make(map[string]model.CustomerDetail, len(customers))
	management := make(map[string]model.CustomerManagement, len(customers))
	managerOptions := []model.CustomerManagerOption{{ManagerUID: "mgr_fixture_001", ManagerName: "合成经理周", Source: "fixture", Active: true}}
	for _, customer := range customers {
		customerState := model.CustomerState{Summary: customer.StateSummary, Risks: []string{}, Commitments: []string{}, ActionItems: []string{}, UpdatedAt: dataAsOf}
		customerTimeline := make([]model.TimelineEvent, 0)
		if customer.CustomerUID == "cust_fixture_001" {
			customerState = state
			customerTimeline = append(customerTimeline, timeline...)
		}
		details[customer.CustomerUID] = model.CustomerDetail{Customer: customer, State: customerState, Timeline: customerTimeline, DataMode: model.DataModeFixture}
		management[customer.CustomerUID] = model.CustomerManagement{
			Profile: model.CustomerManagementProfile{
				CustomerUID: customer.CustomerUID, ManagerUID: customer.Manager.ManagerUID,
				ManagerName: customer.Manager.ManagerName, Version: 0,
				UpdatedAt: dataAsOf, UpdatedByName: "合成数据流程",
			},
			Managers:  append([]model.CustomerManagerOption{}, managerOptions...),
			AuditLogs: []model.CustomerManagementAudit{},
		}
	}

	evidence := map[string]model.Evidence{
		"cust_fixture_001:evt_fixture_meeting_001": {EventID: "evt_fixture_meeting_001", CustomerUID: "cust_fixture_001", SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMinutes, SourceFreshness: "stale", ExternalObjectType: "feishu_minutes_transcript", ExternalID: "fixture-minute-token-001", Content: "合成飞书妙记原文：客户确认本周先完成样例验证，样例通过后再安排复盘。", ContentHash: "sha256:fixture-meeting-001", CapturedAt: dataAsOf, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		"cust_fixture_001:evt_fixture_meeting_002": {EventID: "evt_fixture_meeting_002", CustomerUID: "cust_fixture_001", SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMeeting, SourceFreshness: "fresh", ExternalObjectType: "feishu_meeting_transcript", ExternalID: "fixture-meeting-002", Content: "合成飞书会议原文：样例已经通过，约定下周检查实际使用效果。", ContentHash: "sha256:fixture-meeting-002", CapturedAt: dataAsOf, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		"cust_fixture_001:evt_fixture_meeting_003": {EventID: "evt_fixture_meeting_003", CustomerUID: "cust_fixture_001", SourceType: model.SourceTypeMeeting, SourceSystem: model.SourceSystemFeishuMinutes, SourceFreshness: "fresh", ExternalObjectType: "feishu_minutes_transcript", ExternalID: "fixture-minute-token-003", Content: "合成飞书妙记原文：会议只确认了待办，并未形成方案结论。", ContentHash: "sha256:fixture-meeting-003", CapturedAt: dataAsOf, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
		"cust_fixture_001:evt_fixture_chat_001":    {EventID: "evt_fixture_chat_001", CustomerUID: "cust_fixture_001", SourceType: model.SourceTypeChat, SourceSystem: model.SourceSystemWeChatChat, SourceFreshness: "stale", ExternalObjectType: "wechat_chat_message", ExternalID: "fixture-message-001", Content: "合成微信聊天：已收到样例，等待内部反馈。", ContentHash: "sha256:fixture-chat-001", CapturedAt: dataAsOf, RunID: "run_fixture_20260810", DataAsOf: dataAsOf},
	}

	lastMeetingSuccess := fixtureTime("2026-08-10T18:30:00+08:00")
	health := []model.SourceHealth{
		{SourceType: "wechat_chat", Status: model.SourceStatusMissing, Message: "合成示例：真实微信聊天尚未接入", PendingCount: 0},
		{SourceType: "feishu_minutes", Status: model.SourceStatusHealthy, LastSuccessAt: &lastMeetingSuccess, DataAsOf: &lastMeetingSuccess, Message: "合成示例：飞书会议/妙记来源健康"},
		{SourceType: "project_manager", Status: model.SourceStatusHealthy, LastSuccessAt: &lastMeetingSuccess, DataAsOf: &lastMeetingSuccess, Message: "合成示例：归属表已读取"},
	}
	finishedAt := fixtureTime("2026-08-10T18:35:00+08:00")
	runs := []model.CleaningRun{{RunID: "run_fixture_20260810", Status: "succeeded", StartedAt: fixtureTime("2026-08-10T18:20:00+08:00"), FinishedAt: &finishedAt, RuleVersion: "fixture-v1", InputCount: 6, ConfirmedCount: 4, PendingCount: 2, FailedCount: 0}}

	return &FixtureClient{
		customers:  customers,
		details:    details,
		evidence:   evidence,
		health:     health,
		runs:       runs,
		pending:    model.PendingReviewSummary{Total: 2, ByType: map[string]int{"customer_identity": 1, "manager_assignment": 1}},
		management: management,
	}
}

func (c *FixtureClient) ListCustomers(_ context.Context, scope RequestScope, query request.CustomerListQuery) (pluginresponse.CustomerList, error) {
	if err := validateFixtureScope(scope); err != nil {
		return pluginresponse.CustomerList{}, err
	}
	page := normalizePage(query.Page)
	pageSize := normalizePageSize(query.PageSize)
	filtered := make([]model.CustomerSummary, 0)
	keyword := strings.ToLower(strings.TrimSpace(query.Keyword))
	for _, customer := range c.customers {
		if keyword != "" && !matchesCustomerKeyword(customer, keyword) {
			continue
		}
		if query.ManagerStatus != "" && customer.Manager.Status != query.ManagerStatus {
			continue
		}
		if query.ManagerName != "" && !strings.Contains(strings.ToLower(customer.Manager.ManagerName), strings.ToLower(strings.TrimSpace(query.ManagerName))) {
			continue
		}
		if query.SourceStatus != "" && customer.SourceStatus != query.SourceStatus {
			continue
		}
		filtered = append(filtered, cloneCustomerSummary(customer))
	}
	start := (page - 1) * pageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	items := append(make([]model.CustomerSummary, 0, end-start), filtered[start:end]...)
	return pluginresponse.CustomerList{Items: items, Total: len(filtered), Page: page, PageSize: pageSize, DataAsOf: fixtureTime("2026-08-10T18:30:00+08:00"), SourceStatus: model.SourceStatusStale, DataMode: model.DataModeFixture}, nil
}

func (c *FixtureClient) CreateCustomer(_ context.Context, scope RequestScope, input request.CreateCustomerRequest) (model.CustomerSummary, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerSummary{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	uid := fmt.Sprintf("cust_fixture_manual_%03d", len(c.customers)+1)
	manager := model.ManagerAssignment{Status: model.ManagerStatusNoOwner, RuleVersion: "fixture-manual-v1"}
	if input.ManagerUID != "" {
		manager = model.ManagerAssignment{Status: model.ManagerStatusConfirmed, ManagerUID: input.ManagerUID, ManagerName: "合成客户经理", RuleVersion: "fixture-manual-v1"}
	}
	created := model.CustomerSummary{
		CustomerUID: uid, DisplayName: input.DisplayName, Manager: manager,
		RosterStatus: input.RosterStatus, DataAsOf: now, SourceStatus: model.SourceStatusHealthy,
		DataMode: model.DataModeFixture, Achievements: []model.EvidenceBackedText{}, LandedSkills: []model.EvidenceBackedText{},
	}
	c.customers = append(c.customers, created)
	c.details[uid] = model.CustomerDetail{Customer: created, State: model.CustomerState{Risks: []string{}, Commitments: []string{}, ActionItems: []string{}, UpdatedAt: now}, Timeline: []model.TimelineEvent{}, DataMode: model.DataModeFixture}
	c.management[uid] = model.CustomerManagement{Profile: model.CustomerManagementProfile{CustomerUID: uid, ManagerUID: manager.ManagerUID, ManagerName: manager.ManagerName, UpdatedAt: now, UpdatedByName: scope.UserName}, Managers: []model.CustomerManagerOption{}, AuditLogs: []model.CustomerManagementAudit{}}
	return created, nil
}

func (c *FixtureClient) GetCustomer(_ context.Context, scope RequestScope, customerUID string) (model.CustomerSummary, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerSummary{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	detail, ok := c.details[strings.TrimSpace(customerUID)]
	if !ok {
		return model.CustomerSummary{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	return cloneCustomerSummary(detail.Customer), nil
}

func (c *FixtureClient) GetCustomerDetail(_ context.Context, scope RequestScope, customerUID string) (model.CustomerDetail, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerDetail{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	detail, ok := c.details[strings.TrimSpace(customerUID)]
	if !ok {
		return model.CustomerDetail{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	return cloneCustomerDetail(detail), nil
}

func (c *FixtureClient) GetCustomerManagement(_ context.Context, scope RequestScope, customerUID string) (model.CustomerManagement, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerManagement{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	result, ok := c.management[strings.TrimSpace(customerUID)]
	if !ok {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	result.Managers = append([]model.CustomerManagerOption{}, result.Managers...)
	result.AuditLogs = append([]model.CustomerManagementAudit{}, result.AuditLogs...)
	return result, nil
}

func (c *FixtureClient) UpdateCustomerManagement(_ context.Context, scope RequestScope, input request.UpdateCustomerManagementRequest) (model.CustomerManagement, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerManagement{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	result, ok := c.management[input.CustomerUID]
	if !ok {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	if result.Profile.Version != input.ExpectedVersion {
		return model.CustomerManagement{}, &ContractError{Kind: ErrorConflict, Message: "客户配置已变化，请刷新后重试"}
	}
	before := result.Profile
	result.Profile.ServiceStartedAt = fixtureOptionalTime(input.ServiceStartedAt)
	result.Profile.ServiceEndsAt = fixtureOptionalTime(input.ServiceEndsAt)
	result.Profile.ManagerUID = input.ManagerUID
	result.Profile.ManagerName = input.ManagerName
	result.Profile.Version++
	result.Profile.UpdatedAt = time.Now().UTC()
	result.Profile.UpdatedByName = firstNonEmpty(scope.UserName, "预览用户")
	result.AuditLogs = append([]model.CustomerManagementAudit{{
		AuditID: fmt.Sprintf("fixture-audit-%d", result.Profile.Version), CustomerUID: input.CustomerUID,
		Action: "profile_updated", ChangeSummary: "调整了客户面板", ChangedFields: []string{"服务周期", "客户经理"},
		Before: before, After: result.Profile, ChangedByUserID: fmt.Sprintf("%d", scope.UserID),
		ChangedByName: result.Profile.UpdatedByName, ChangedAt: result.Profile.UpdatedAt,
	}}, result.AuditLogs...)
	c.management[input.CustomerUID] = result
	return result, nil
}

func (c *FixtureClient) CreateCustomerManager(_ context.Context, scope RequestScope, input request.CreateCustomerManagerRequest) (model.CustomerManagerOption, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerManagerOption{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	result, ok := c.management[input.CustomerUID]
	if !ok {
		return model.CustomerManagerOption{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	for _, option := range result.Managers {
		if option.ManagerName == input.ManagerName {
			return option, nil
		}
	}
	option := model.CustomerManagerOption{
		ManagerUID:  fmt.Sprintf("mgr_fixture_%d", len(result.Managers)+1),
		ManagerName: input.ManagerName, Source: "fixture", Active: true,
	}
	result.Managers = append(result.Managers, option)
	c.management[input.CustomerUID] = result
	return option, nil
}

func (c *FixtureClient) ListCustomerManagers(_ context.Context, scope RequestScope, includeInactive bool) ([]model.CustomerManagerOption, error) {
	if err := validateFixtureScope(scope); err != nil {
		return nil, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	seen := map[string]model.CustomerManagerOption{}
	for _, management := range c.management {
		for _, item := range management.Managers {
			if includeInactive || item.Active {
				seen[item.ManagerUID] = item
			}
		}
	}
	items := make([]model.CustomerManagerOption, 0, len(seen))
	for _, item := range seen {
		items = append(items, item)
	}
	return items, nil
}

func (c *FixtureClient) CreateManagerDirectory(ctx context.Context, scope RequestScope, name string) (model.CustomerManagerOption, error) {
	return c.CreateCustomerManager(ctx, scope, request.CreateCustomerManagerRequest{CustomerUID: "cust_fixture_001", ManagerName: name})
}

func (c *FixtureClient) DeactivateCustomerManager(_ context.Context, scope RequestScope, managerUID string) (model.CustomerManagerOption, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.CustomerManagerOption{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for customerUID, management := range c.management {
		for index, item := range management.Managers {
			if item.ManagerUID == managerUID {
				item.Active = false
				management.Managers[index] = item
				c.management[customerUID] = management
				return item, nil
			}
		}
	}
	return model.CustomerManagerOption{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户经理不存在"}
}

func (c *FixtureClient) GetManagerPortfolio(_ context.Context, scope RequestScope, managerUID string) (model.ManagerPortfolio, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.ManagerPortfolio{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := model.ManagerPortfolio{Items: []model.CustomerPortfolioItem{}}
	for _, detail := range c.details {
		if detail.Customer.Manager.ManagerUID == managerUID {
			result.Items = append(result.Items, model.CustomerPortfolioItem{CustomerUID: detail.Customer.CustomerUID, DisplayName: detail.Customer.DisplayName})
		}
	}
	for _, management := range c.management {
		for _, item := range management.Managers {
			if item.ManagerUID == managerUID {
				result.Manager = item
			}
		}
	}
	if result.Manager.ManagerUID == "" {
		return result, &ContractError{Kind: ErrorNotFound, Message: "合成客户经理不存在"}
	}
	return result, nil
}

func (c *FixtureClient) AssignCustomerManager(ctx context.Context, scope RequestScope, input request.AssignCustomerManagerRequest) (model.CustomerManagement, error) {
	management, err := c.GetCustomerManagement(ctx, scope, input.CustomerUID)
	if err != nil {
		return management, err
	}
	name := ""
	for _, item := range management.Managers {
		if item.ManagerUID == input.ManagerUID && item.Active {
			name = item.ManagerName
		}
	}
	if input.ManagerUID != "" && name == "" {
		return management, &ContractError{Kind: ErrorInvalidRequest, Message: "客户经理不在有效名单中"}
	}
	return c.UpdateCustomerManagement(ctx, scope, request.UpdateCustomerManagementRequest{CustomerUID: input.CustomerUID, ManagerUID: input.ManagerUID, ManagerName: name, ExpectedVersion: input.ExpectedVersion})
}

func (c *FixtureClient) ListPendingMeetingReviews(_ context.Context, scope RequestScope) (model.PendingMeetingReviewList, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.PendingMeetingReviewList{}, err
	}
	when := fixtureTime("2026-08-10T15:00:00+08:00")
	item := model.PendingMeetingReview{ReviewID: "review_fixture_meeting_001", ReviewType: "customer_match", Status: "pending", Reason: "合成会议尚未匹配客户", SourceType: model.SourceSystemFeishuMeeting, SourceRecordID: "meeting_fixture_unmatched_001", OccurredAt: &when, Title: "合成待匹配会议"}
	return model.PendingMeetingReviewList{Items: []model.PendingMeetingReview{item}, Total: 1}, nil
}

func (c *FixtureClient) ResolvePendingMeeting(_ context.Context, scope RequestScope, input request.ResolvePendingMeetingRequest) (model.PendingMeetingResolution, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.PendingMeetingResolution{}, err
	}
	if _, ok := c.details[input.CustomerUID]; !ok {
		return model.PendingMeetingResolution{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	return model.PendingMeetingResolution{ReviewID: input.ReviewID, EventID: "evt_fixture_resolved", CustomerUID: input.CustomerUID, Status: "resolved"}, nil
}

func (c *FixtureClient) SearchAllEvidence(_ context.Context, scope RequestScope, input request.GlobalEvidenceSearchRequest) (model.GlobalEvidenceSearchResult, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.GlobalEvidenceSearchResult{}, err
	}
	items := make([]model.GlobalEvidenceSearchItem, 0)
	query := strings.ToLower(strings.TrimSpace(input.Query))
	for _, item := range c.evidence {
		if strings.Contains(strings.ToLower(item.Content), query) {
			detail := c.details[item.CustomerUID]
			occurred := item.OccurredAt
			items = append(items, model.GlobalEvidenceSearchItem{EventID: item.EventID, CustomerUID: item.CustomerUID, CustomerName: detail.Customer.DisplayName, ManagerName: detail.Customer.Manager.ManagerName, SourceType: item.SourceSystem, OccurredAt: occurred, Title: item.ExternalObjectType, Excerpt: item.Content})
		}
	}
	return model.GlobalEvidenceSearchResult{Items: items, Total: len(items), Page: normalizePage(input.Page), PageSize: normalizePageSize(input.PageSize), DataAsOf: fixtureTime("2026-08-10T18:30:00+08:00")}, nil
}

func (c *FixtureClient) ListWeeklyFollowUps(_ context.Context, scope RequestScope, customerUID string) ([]model.WeeklyFollowUp, error) {
	if err := validateFixtureScope(scope); err != nil {
		return nil, err
	}
	if _, ok := c.details[customerUID]; !ok {
		return nil, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	return []model.WeeklyFollowUp{}, nil
}

func (c *FixtureClient) UpdateWeeklyFollowUp(_ context.Context, scope RequestScope, input request.UpdateWeeklyFollowUpRequest) (model.WeeklyFollowUp, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.WeeklyFollowUp{}, err
	}
	management, ok := c.management[input.CustomerUID]
	if !ok {
		return model.WeeklyFollowUp{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	now := time.Now().UTC()
	version := input.ExpectedVersion + 1
	return model.WeeklyFollowUp{FollowUpID: "weekly_fixture_" + input.WeekStart, CustomerUID: input.CustomerUID, WeekStart: input.WeekStart, PlanText: input.PlanText, OutcomeStatus: input.OutcomeStatus, OutcomeNote: input.OutcomeNote, ManagerUID: management.Profile.ManagerUID, ManagerName: management.Profile.ManagerName, Version: version, UpdatedAt: now, UpdatedByName: firstNonEmpty(scope.UserName, "预览用户"), History: []model.WeeklyFollowUpRevision{}}, nil
}

func (c *FixtureClient) ListCompanyWeeklyFollowUps(_ context.Context, scope RequestScope, weekStart string) ([]model.WeeklyFollowUp, error) {
	if err := validateFixtureScope(scope); err != nil {
		return nil, err
	}
	return []model.WeeklyFollowUp{}, nil
}

func (c *FixtureClient) GetEvidence(_ context.Context, scope RequestScope, customerUID, eventID string) (model.Evidence, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.Evidence{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	evidence, ok := c.evidence[strings.TrimSpace(customerUID)+":"+strings.TrimSpace(eventID)]
	if !ok {
		return model.Evidence{}, &ContractError{Kind: ErrorNotFound, Message: "合成证据不存在"}
	}
	return evidence, nil
}

func (c *FixtureClient) SearchEvidence(_ context.Context, scope RequestScope, customerUID, query string, limit int) ([]model.Evidence, error) {
	if err := validateFixtureScope(scope); err != nil {
		return nil, err
	}
	customerUID = strings.TrimSpace(customerUID)
	query = strings.ToLower(strings.TrimSpace(query))
	c.mu.RLock()
	defer c.mu.RUnlock()
	if _, ok := c.details[customerUID]; !ok {
		return nil, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	if limit < 1 || limit > 20 {
		limit = 8
	}
	items := make([]model.Evidence, 0)
	for key, item := range c.evidence {
		if !strings.HasPrefix(key, customerUID+":") || !isAllowedCustomerEvidenceSource(item.SourceSystem) {
			continue
		}
		haystack := strings.ToLower(item.Content + " " + item.ExternalObjectType)
		if strings.Contains(haystack, query) {
			items = append(items, item)
			if len(items) == limit {
				break
			}
		}
	}
	return items, nil
}

func (c *FixtureClient) ReviewMeetingSummary(_ context.Context, scope RequestScope, input request.ReviewMeetingSummaryRequest) (model.MeetingSummaryReviewResult, error) {
	if err := validateFixtureScope(scope); err != nil {
		return model.MeetingSummaryReviewResult{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	detail, ok := c.details[input.CustomerUID]
	if !ok {
		return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorNotFound, Message: "合成客户不存在"}
	}
	for index := range detail.Timeline {
		event := &detail.Timeline[index]
		if event.EventID != input.EventID {
			continue
		}
		if event.SourceType != model.SourceTypeMeeting || (event.SourceSystem != model.SourceSystemFeishuMeeting && event.SourceSystem != model.SourceSystemFeishuMinutes) {
			return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorInvalidRequest, Message: "只允许审核飞书会议或妙记摘要"}
		}
		if event.MeetingSummaryStatus == model.MeetingSummaryMissing || !event.ContentAvailable {
			return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorSourceMissing, Message: "会议原文缺失，不能审核摘要"}
		}
		review := event.MeetingSummaryReview
		if review == nil || review.CandidateID != input.CandidateID || review.CandidateSummary != input.CandidateSummary {
			return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorNotFound, Message: "当前合成会议候选不存在"}
		}
		if review.Version != input.ExpectedVersion {
			return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorConflict, Message: "摘要版本已变更，请刷新后重试"}
		}
		if input.EvidenceContentHash != event.EvidenceHash {
			return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorConflict, Message: "证据原文已变更，请重新审核"}
		}
		now := time.Now().UTC()
		status := model.MeetingSummaryStatus(input.Decision)
		event.MeetingSummaryStatus = status
		candidateSummary := review.CandidateSummary
		if status == model.MeetingSummaryConfirmed {
			event.MeetingSummary = strings.TrimSpace(input.Summary)
			candidateSummary = event.MeetingSummary
			event.MeetingSummaryCandidate = candidateSummary
		} else {
			event.MeetingSummary = ""
		}
		reviewer := strings.TrimSpace(scope.UserName)
		if reviewer == "" {
			reviewer = "预览用户"
		}
		event.MeetingSummaryReview = &model.MeetingSummaryReview{
			CandidateID: input.CandidateID, CandidateSummary: candidateSummary,
			ReviewerName: reviewer, ReviewedAt: &now, Version: review.Version + 1,
			EvidenceID: event.EvidenceID, EvidenceContentHash: event.EvidenceHash,
		}
		c.details[input.CustomerUID] = detail
		return model.MeetingSummaryReviewResult{
			CustomerUID: input.CustomerUID, EventID: input.EventID, CandidateID: input.CandidateID, Status: status,
			Summary: event.MeetingSummary, Candidate: event.MeetingSummaryCandidate,
			ReviewerName: reviewer, ReviewedAt: &now, Version: event.MeetingSummaryReview.Version,
			EvidenceID: event.EvidenceID, EvidenceContentHash: event.EvidenceHash,
			DataAsOf: event.DataAsOf, DataMode: model.DataModeFixture,
		}, nil
	}
	return model.MeetingSummaryReviewResult{}, &ContractError{Kind: ErrorNotFound, Message: "合成会议事件不存在"}
}

func (c *FixtureClient) GetSourceHealth(_ context.Context, scope RequestScope) (pluginresponse.SourceHealth, error) {
	if err := validateFixtureScope(scope); err != nil {
		return pluginresponse.SourceHealth{}, err
	}
	items := append(make([]model.SourceHealth, 0, len(c.health)), c.health...)
	return pluginresponse.SourceHealth{Items: items, DataMode: model.DataModeFixture}, nil
}

func (c *FixtureClient) GetCleaningSummary(_ context.Context, scope RequestScope, query request.CleaningSummaryQuery) (pluginresponse.CleaningSummary, error) {
	if err := validateFixtureScope(scope); err != nil {
		return pluginresponse.CleaningSummary{}, err
	}
	page := normalizePage(query.Page)
	pageSize := normalizePageSize(query.PageSize)
	runs := append(make([]model.CleaningRun, 0, len(c.runs)), c.runs...)
	return pluginresponse.CleaningSummary{Runs: runs, PendingReviews: model.PendingReviewSummary{Total: c.pending.Total, ByType: cloneCountMap(c.pending.ByType)}, Total: len(runs), Page: page, PageSize: pageSize, DataMode: model.DataModeFixture}, nil
}

func validateFixtureScope(scope RequestScope) error {
	return validateScope(scope)
}

func matchesCustomerKeyword(customer model.CustomerSummary, keyword string) bool {
	if strings.Contains(strings.ToLower(customer.DisplayName), keyword) || strings.Contains(strings.ToLower(customer.CustomerUID), keyword) {
		return true
	}
	for _, alias := range customer.Aliases {
		if strings.Contains(strings.ToLower(alias), keyword) {
			return true
		}
	}
	return false
}

func cloneCustomerSummary(customer model.CustomerSummary) model.CustomerSummary {
	customer.Aliases = append(make([]string, 0, len(customer.Aliases)), customer.Aliases...)
	return customer
}

func cloneCustomerDetail(detail model.CustomerDetail) model.CustomerDetail {
	detail.Customer = cloneCustomerSummary(detail.Customer)
	detail.State.Risks = append(make([]string, 0, len(detail.State.Risks)), detail.State.Risks...)
	detail.State.Commitments = append(make([]string, 0, len(detail.State.Commitments)), detail.State.Commitments...)
	detail.State.ActionItems = append(make([]string, 0, len(detail.State.ActionItems)), detail.State.ActionItems...)
	timeline := make([]model.TimelineEvent, len(detail.Timeline))
	copy(timeline, detail.Timeline)
	for index := range timeline {
		if timeline[index].MeetingSummaryReview != nil {
			review := *timeline[index].MeetingSummaryReview
			timeline[index].MeetingSummaryReview = &review
		}
	}
	detail.Timeline = timeline
	return detail
}

func cloneCountMap(source map[string]int) map[string]int {
	result := make(map[string]int, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func fixtureTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func fixtureOptionalTime(value *string) *time.Time {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	parsed := fixtureTime(*value)
	return &parsed
}

func sortTimeline(items []model.TimelineEvent) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].OccurredAt.After(items[j].OccurredAt) })
}
