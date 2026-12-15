package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

func TestRemoteClientReviewsMeetingSummaryThroughSharedService(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Tenant-ID") != "7" || r.Header.Get("X-Nuwa-User-ID") != "42" {
			t.Fatalf("missing trusted scope headers: %#v", r.Header)
		}
		switch r.Method + ":" + r.URL.Path {
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates":
			writeTestResponse(t, w, `{"items":[{"candidate_id":"cand_fixture_001","customer_uid":"cust_fixture_001","event_id":"evt_fixture_meeting_001","summary":"确认先完成样例验证。","status":"pending","evidence_content_hash":"sha256:fixture-meeting-001","generator_type":"rule","generator_ref":"fixture","rule_version":"v1","created_at":"2026-08-12T11:00:00Z"}]}`)
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand_fixture_001/history":
			writeTestResponse(t, w, `{"candidate":{"candidate_id":"cand_fixture_001","customer_uid":"cust_fixture_001","event_id":"evt_fixture_meeting_001","summary":"确认先完成样例验证。","status":"pending","evidence_content_hash":"sha256:fixture-meeting-001","created_at":"2026-08-12T11:00:00Z"},"versions":[{"version_number":1,"action":"created","summary":"确认先完成样例验证。","evidence_content_hash":"sha256:fixture-meeting-001","actor":"rule","created_at":"2026-08-12T11:00:00Z"}]}`)
		case "POST:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand_fixture_001/review":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if body["action"] != "confirmed" || body["reason"] != "人工复核通过" || body["decision"] != nil || body["summary"] != nil {
				t.Fatalf("unexpected formal review body: %#v", body)
			}
			writeTestResponse(t, w, `{"candidate_id":"cand_fixture_001","customer_uid":"cust_fixture_001","event_id":"evt_fixture_meeting_001","summary":"确认先完成样例验证。","status":"confirmed","evidence_content_hash":"sha256:fixture-meeting-001","reviewed_by":"admin-a","reviewed_at":"2026-08-12T12:00:00Z","created_at":"2026-08-12T11:00:00Z"}`)
		case "GET:/v1/customers/cust_fixture_001":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","display_name":"合成客户","manager_status":"confirmed","manager_name":"审核员","data_cutoff_at":"2026-08-12T12:00:00Z","source_freshness":"fresh","service_period":{"status":"unknown","source_status":"missing"}}`)
		default:
			t.Fatalf("unexpected request = %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient: %v", err)
	}
	result, err := client.ReviewMeetingSummary(context.Background(), RequestScope{TenantID: 7, UserID: 42}, request.ReviewMeetingSummaryRequest{
		CustomerUID: "cust_fixture_001", EventID: "evt_fixture_meeting_001", Decision: "confirmed",
		CandidateID: "cand_fixture_001", CandidateSummary: "确认先完成样例验证。",
		Summary: "确认先完成样例验证。", Reason: "人工复核通过", ExpectedVersion: 1,
		EvidenceContentHash: "sha256:fixture-meeting-001",
	})
	if err != nil {
		t.Fatalf("ReviewMeetingSummary: %v", err)
	}
	if result.Status != model.MeetingSummaryConfirmed || result.CandidateID != "cand_fixture_001" || result.ReviewerName != "admin-a" || result.Version != 2 || result.DataMode != model.DataModeRemote {
		t.Fatalf("unexpected review result: %#v", result)
	}
}

func TestFixtureMeetingSummaryReviewPersistsOnlyInPreviewMemory(t *testing.T) {
	t.Parallel()

	client := NewFixtureClient()
	service := NewCustomerService(client)
	scope := RequestScope{TenantID: 1, UserID: 2, UserName: "预览审核员"}
	result, err := service.ReviewMeetingSummary(context.Background(), scope, request.ReviewMeetingSummaryRequest{
		CustomerUID: "cust_fixture_001", EventID: "evt_fixture_meeting_001", Decision: "confirmed",
		CandidateID: "cand_fixture_001", CandidateSummary: "客户确认先验证样例，再约复盘时间。",
		Summary: "客户先验证样例，再安排复盘。", ExpectedVersion: 1,
		EvidenceContentHash: "sha256:fixture-meeting-001",
	})
	if err != nil {
		t.Fatalf("ReviewMeetingSummary: %v", err)
	}
	if result.DataMode != model.DataModeFixture || result.Version != 2 || result.ReviewerName != "预览审核员" {
		t.Fatalf("unexpected preview review result: %#v", result)
	}
	detail, err := client.GetCustomerDetail(context.Background(), scope, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerDetail: %v", err)
	}
	if detail.Timeline[0].MeetingSummaryStatus != model.MeetingSummaryConfirmed || detail.Timeline[0].MeetingSummary != "客户先验证样例，再安排复盘。" {
		t.Fatalf("preview review was not readable: %#v", detail.Timeline[0])
	}
	_, err = service.ReviewMeetingSummary(context.Background(), scope, request.ReviewMeetingSummaryRequest{
		CustomerUID: "cust_fixture_001", EventID: "evt_fixture_meeting_001", Decision: "rejected",
		CandidateID: "cand_fixture_001", CandidateSummary: "客户先验证样例，再安排复盘。",
		ExpectedVersion: 1, EvidenceContentHash: "sha256:fixture-meeting-001",
	})
	if !IsErrorKind(err, ErrorConflict) {
		t.Fatalf("stale version error = %v, want conflict", err)
	}
}

func TestRemoteClientPreservesEditedSummaryAsReplacementCandidateHistory(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + ":" + r.URL.Path {
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates":
			writeTestResponse(t, w, `{"items":[{"candidate_id":"cand-old","customer_uid":"cust_fixture_001","event_id":"evt-meeting-1","summary":"旧候选摘要","status":"pending","evidence_content_hash":"sha256:meeting-1","created_at":"2026-08-12T10:00:00Z"}]}`)
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand-old/history":
			writeTestResponse(t, w, `{"candidate":{"candidate_id":"cand-old","customer_uid":"cust_fixture_001","event_id":"evt-meeting-1","summary":"旧候选摘要","status":"pending","evidence_content_hash":"sha256:meeting-1"},"versions":[{"version_number":1,"action":"created","summary":"旧候选摘要","evidence_content_hash":"sha256:meeting-1"}]}`)
		case "POST:/v1/customers/cust_fixture_001/meeting-summary-candidates":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode create candidate: %v", err)
			}
			if body["summary"] != "人工编辑后的摘要" || body["generator_type"] != "manual" || body["generator_ref"] != "nuwa-customer-intelligence" {
				t.Fatalf("edited candidate body = %#v", body)
			}
			writeTestResponse(t, w, `{"candidate_id":"cand-new","customer_uid":"cust_fixture_001","event_id":"evt-meeting-1","summary":"人工编辑后的摘要","status":"pending","evidence_content_hash":"sha256:meeting-1","created_at":"2026-08-12T11:00:00Z"}`)
		case "POST:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand-old/review":
			writeTestResponse(t, w, `{"candidate_id":"cand-old","customer_uid":"cust_fixture_001","event_id":"evt-meeting-1","summary":"旧候选摘要","status":"rejected","evidence_content_hash":"sha256:meeting-1","reviewed_by":"admin-a","reviewed_at":"2026-08-12T11:01:00Z"}`)
		case "POST:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand-new/review":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode confirm replacement: %v", err)
			}
			if body["action"] != "confirmed" || body["reason"] != "人工编辑后确认" {
				t.Fatalf("replacement review body = %#v", body)
			}
			writeTestResponse(t, w, `{"candidate_id":"cand-new","customer_uid":"cust_fixture_001","event_id":"evt-meeting-1","summary":"人工编辑后的摘要","status":"confirmed","evidence_content_hash":"sha256:meeting-1","reviewed_by":"admin-a","reviewed_at":"2026-08-12T11:02:00Z"}`)
		case "GET:/v1/customers/cust_fixture_001":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","display_name":"合成客户","manager_status":"confirmed","manager_name":"审核员","data_cutoff_at":"2026-08-12T12:00:00Z","source_freshness":"fresh","service_period":{"status":"unknown","source_status":"missing"}}`)
		default:
			t.Fatalf("unexpected request = %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient: %v", err)
	}
	result, err := client.ReviewMeetingSummary(context.Background(), RequestScope{TenantID: 7, UserID: 42}, request.ReviewMeetingSummaryRequest{
		CustomerUID: "cust_fixture_001", EventID: "evt-meeting-1", CandidateID: "cand-old",
		CandidateSummary: "旧候选摘要", Decision: "confirmed", Summary: "人工编辑后的摘要",
		Reason: "人工编辑后确认", ExpectedVersion: 1, EvidenceContentHash: "sha256:meeting-1",
	})
	if err != nil {
		t.Fatalf("ReviewMeetingSummary edited: %v", err)
	}
	if result.CandidateID != "cand-new" || result.Summary != "人工编辑后的摘要" || result.Status != model.MeetingSummaryConfirmed || result.Version != 2 {
		t.Fatalf("edited review result = %#v", result)
	}
}

func TestRemoteTimelineDropsSourcesWithoutExplicitFeishuIdentity(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestResponse(t, w, `{"items":[{"event_id":"other-1","event_type":"meeting","source_type":"other_meeting","title":"其他来源","evidence_id":"other-1","evidence_hash":"hash"},{"event_id":"feishu-1","event_type":"meeting","source_type":"feishu_minutes","title":"飞书妙记","evidence_id":"feishu-1","evidence_hash":"hash","meeting_summary_status":"missing"}]}`)
	}))
	defer server.Close()
	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient: %v", err)
	}
	result, err := client.GetCustomerTimeline(context.Background(), RequestScope{TenantID: 1, UserID: 2}, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerTimeline: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].EventID != "feishu-1" {
		t.Fatalf("filtered timeline = %#v", result.Items)
	}
}

func TestRemoteClientConsumesFeishuOnlyCandidateAndAIContextFields(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + ":" + r.URL.Path {
		case "GET:/v1/customers/cust_fixture_001":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","display_name":"正式字段客户","manager_status":"confirmed","manager_name":"正式经理","data_cutoff_at":"2026-08-12T12:00:00Z","source_freshness":"stale","service_period":{"status":"unknown","source_status":"missing"}}`)
		case "GET:/v1/customers/cust_fixture_001/manager":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","status":"confirmed","manager_uid":"mgr-1","manager_name":"正式经理","source_file":"fixture","rule_version":"v1"}`)
		case "GET:/v1/customers/cust_fixture_001/state":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","display_name":"正式字段客户","state":{"summary":"正式服务近况","risks":["资料过期"],"commitments":[],"action_items":[]},"data_cutoff_at":"2026-08-12T12:00:00Z","source_freshness":"stale","rebuilt_at":"2026-08-12T12:00:00Z"}`)
		case "GET:/v1/customers/cust_fixture_001/timeline":
			writeTestResponse(t, w, `{"items":[{"event_id":"evt-minutes-1","event_type":"meeting","source_type":"feishu_minutes","actor_role":"unknown","occurred_at":"2026-08-12T09:00:00Z","title":"飞书妙记","content":"会议原文","content_available":true,"meeting_summary_status":"pending","source_freshness":"fresh","evidence_id":"evt-minutes-1","evidence_hash":"sha256:minutes-1"}]}`)
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates":
			writeTestResponse(t, w, `{"items":[{"candidate_id":"cand-minutes-1","customer_uid":"cust_fixture_001","event_id":"evt-minutes-1","summary":"候选已被人工驳回","status":"rejected","evidence_content_hash":"sha256:minutes-1","generator_type":"rule","generator_ref":"fixture","rule_version":"v1","created_at":"2026-08-12T10:00:00Z","reviewed_by":"admin-a","reviewed_at":"2026-08-12T11:00:00Z","review_reason":"与原文不符"}]}`)
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates/cand-minutes-1/history":
			writeTestResponse(t, w, `{"candidate":{"candidate_id":"cand-minutes-1","customer_uid":"cust_fixture_001","event_id":"evt-minutes-1","summary":"候选已被人工驳回","status":"rejected","evidence_content_hash":"sha256:minutes-1","created_at":"2026-08-12T10:00:00Z"},"versions":[{"version_number":1,"action":"created","summary":"候选已被人工驳回","evidence_content_hash":"sha256:minutes-1","actor":"rule","created_at":"2026-08-12T10:00:00Z"},{"version_number":2,"action":"rejected","summary":"候选已被人工驳回","evidence_content_hash":"sha256:minutes-1","actor":"admin-a","created_at":"2026-08-12T11:00:00Z"}]}`)
		case "POST:/v1/customers/cust_fixture_001/evidence-search":
			writeTestResponse(t, w, `{"items":[{"event_id":"evt-chat-1","event_type":"chat_message","source_type":"feishu_chat","actor_role":"customer","occurred_at":"2026-08-12T08:00:00Z","summary":"客户确认试点","content":"客户确认先做试点","content_available":true,"source_freshness":"stale","evidence_id":"evt-chat-1","evidence_hash":"sha256:chat-1"},{"event_id":"evt-pending-2","event_type":"meeting","source_type":"feishu_meeting","actor_role":"unknown","occurred_at":"2026-08-12T07:00:00Z","content":"待审核会议","content_available":true,"meeting_summary_status":"pending","source_freshness":"fresh","evidence_id":"evt-pending-2","evidence_hash":"sha256:pending-2"}],"query":"试点"}`)
		case "GET:/v1/customers/cust_fixture_001/ai-context":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","data_cutoff_at":"2026-08-12T12:00:00Z","source_freshness":"stale","events":[{"event_id":"evt-chat-1","event_type":"chat_message","source_type":"feishu_chat","actor_role":"customer","occurred_at":"2026-08-12T08:00:00Z","summary":"客户确认试点","content":"客户确认先做试点","content_available":true,"source_freshness":"stale","evidence_id":"evt-chat-1","evidence_hash":"sha256:chat-1"}],"policy":"Only confirmed canonical evidence and confirmed meeting summaries are returned; pending candidates are excluded."}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient: %v", err)
	}
	scope := RequestScope{TenantID: 1, UserID: 2}
	detail, err := client.GetCustomerDetail(context.Background(), scope, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerDetail: %v", err)
	}
	meeting := detail.Timeline[0]
	if detail.State.Summary != "正式服务近况" || detail.State.UpdatedAt.IsZero() {
		t.Fatalf("formal nested state not normalized: %#v", detail.State)
	}
	if meeting.SourceSystem != model.SourceSystemFeishuMinutes || meeting.MeetingSummaryStatus != model.MeetingSummaryRejected || meeting.MeetingSummaryCandidate != "候选已被人工驳回" || meeting.MeetingSummaryReview == nil || meeting.MeetingSummaryReview.CandidateID != "cand-minutes-1" || meeting.MeetingSummaryReview.Version != 2 || meeting.MeetingSummaryReview.ReviewerName != "admin-a" {
		t.Fatalf("formal candidate fields not merged: %#v", meeting)
	}
	evidence, err := client.SearchEvidence(context.Background(), scope, "cust_fixture_001", "试点", 8)
	if err != nil {
		t.Fatalf("SearchEvidence: %v", err)
	}
	if len(evidence) != 1 || evidence[0].EventID != "evt-chat-1" || evidence[0].SourceSystem != model.SourceSystemFeishuChat || evidence[0].SourceFreshness != "stale" || evidence[0].DataAsOf.IsZero() {
		t.Fatalf("formal AI context intersection = %#v", evidence)
	}
}
