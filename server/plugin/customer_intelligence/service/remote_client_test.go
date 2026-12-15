package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

func TestRemoteClientCustomerManagementUsesAuditedRESTContract(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Actor-Name"); got != "%E6%B5%8B%E8%AF%95%E7%AE%A1%E7%90%86%E5%91%98" {
			t.Errorf("X-Actor-Name = %q", got)
		}
		switch r.Method + ":" + r.URL.Path {
		case "GET:/v1/customers/cust_fixture_001/management":
			writeTestResponse(t, w, `{"profile":{"customer_uid":"cust_fixture_001","version":0,"updated_at":"2026-08-13T00:00:00Z","updated_by_name":"数据清洗"},"managers":[],"audit_logs":[]}`)
		case "POST:/v1/customers/cust_fixture_001/managers":
			writeTestResponse(t, w, `{"manager_uid":"mgr-new","manager_name":"新经理","source":"manual","active":true}`)
		case "PUT:/v1/customers/cust_fixture_001/management":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["manager_uid"] != "mgr-new" || body["expected_version"] != float64(0) {
				t.Fatalf("unexpected management payload: %#v", body)
			}
			writeTestResponse(t, w, `{"profile":{"customer_uid":"cust_fixture_001","manager_uid":"mgr-new","manager_name":"新经理","version":1,"updated_at":"2026-08-13T00:01:00Z","updated_by_name":"测试管理员"},"managers":[],"audit_logs":[]}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	scope := RequestScope{TenantID: 1, UserID: 2, UserName: "测试管理员"}
	if _, err := client.GetCustomerManagement(context.Background(), scope, "cust_fixture_001"); err != nil {
		t.Fatal(err)
	}
	manager, err := client.CreateCustomerManager(context.Background(), scope, request.CreateCustomerManagerRequest{CustomerUID: "cust_fixture_001", ManagerName: "新经理"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.UpdateCustomerManagement(context.Background(), scope, request.UpdateCustomerManagementRequest{
		CustomerUID: "cust_fixture_001", ManagerUID: manager.ManagerUID,
		ManagerName: manager.ManagerName, ExpectedVersion: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Profile.Version != 1 || result.Profile.ManagerName != "新经理" {
		t.Fatalf("unexpected readback: %#v", result.Profile)
	}
}

func TestRemoteClientCreatesManualCustomerThroughSharedService(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/customers" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["display_name"] != "新增客户甲" || body["manager_uid"] != "mgr-target" {
			t.Fatalf("unexpected create payload: %#v", body)
		}
		writeTestResponse(t, w, `{"customer_uid":"cust_manual_001","display_name":"新增客户甲","manager":{"status":"confirmed","manager_uid":"mgr-target","manager_name":"目标经理"},"data_as_of":"2026-08-13T13:00:00Z","source_status":"healthy","data_mode":"remote","roster_status":"active","service_period":{"status":"active","source_status":"confirmed"},"achievements":[],"landed_skills":[],"dashboard_projection_status":"missing"}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	created, err := client.CreateCustomer(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.CreateCustomerRequest{
		DisplayName: "新增客户甲", RosterStatus: model.CustomerRosterStatusActive, ManagerUID: "mgr-target",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.CustomerUID != "cust_manual_001" || created.DisplayName != "新增客户甲" {
		t.Fatalf("unexpected create readback: %#v", created)
	}
}

func TestRemoteClientUserTokenMapDoesNotFallbackToAdminToken(t *testing.T) {
	t.Parallel()
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if got := r.Header.Get("Authorization"); got != "Bearer manager-token" {
			t.Fatalf("Authorization = %q, want mapped manager token", got)
		}
		writeTestResponse(t, w, `{"items":[],"total":0,"data_mode":"remote"}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{
		BaseURL: server.URL, Token: "admin-token", TokenByUser: map[uint]string{42: "manager-token"}, HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 42}, request.CustomerListQuery{}); err != nil {
		t.Fatal(err)
	}
	if _, err = client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 43}, request.CustomerListQuery{}); !IsErrorKind(err, ErrorPermissionDenied) {
		t.Fatalf("unmapped user error = %v, want permission denied", err)
	}
	if requestCount != 1 {
		t.Fatalf("request count = %d, unmapped user must not reach data service", requestCount)
	}
}

func TestRemoteClientListCustomersForwardsScopeAndQuery(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/customers" {
			t.Errorf("path = %q, want /v1/customers", r.URL.Path)
		}
		checks := map[string]string{
			"page": "2", "page_size": "25", "keyword": "示例", "manager_status": "pending",
		}
		for key, want := range checks {
			if got := r.URL.Query().Get(key); got != want {
				t.Errorf("query %s = %q, want %q", key, got, want)
			}
		}
		headers := map[string]string{
			"X-Tenant-ID": "7", "X-Nuwa-User-ID": "42", "X-Nuwa-Org-ID": "9",
			"X-Nuwa-Authority-ID": "888", "X-Request-ID": "req-test", "Authorization": "Bearer test-token",
		}
		for key, want := range headers {
			if got := r.Header.Get(key); got != want {
				t.Errorf("header %s = %q, want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_fixture_001","display_name":"合成客户甲","manager":{"status":"pending"},"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"stale","data_mode":"remote"}],"total":1,"page":2,"page_size":25,"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"stale","data_mode":"remote"}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{
		BaseURL:    server.URL,
		Token:      "test-token",
		HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}

	got, err := client.ListCustomers(context.Background(), RequestScope{
		TenantID: 7, UserID: 42, OrgID: 9, AuthorityID: 888, RequestID: "req-test",
	}, request.CustomerListQuery{Page: 2, PageSize: 25, Keyword: "示例", ManagerStatus: model.ManagerStatusPending})
	if err != nil {
		t.Fatalf("ListCustomers() error = %v", err)
	}
	if got.Items == nil {
		t.Fatal("ListCustomers().Items is nil, want non-nil empty-safe slice")
	}
	if got.Total != 1 || len(got.Items) != 1 {
		t.Fatalf("ListCustomers() total/items = %d/%d, want 1/1", got.Total, len(got.Items))
	}
	if got.Items[0].Manager.Status != model.ManagerStatusPending {
		t.Errorf("manager status = %q, want pending", got.Items[0].Manager.Status)
	}
	if got.Items[0].ServicePeriod != nil {
		t.Fatalf("legacy customer unexpectedly received service period: %#v", got.Items[0].ServicePeriod)
	}
}

func TestRemoteClientPreservesDashboardProjectionFromSharedService(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("service_status"); got != "active" {
			t.Errorf("service_status = %q, want active", got)
		}
		if got := r.URL.Query().Get("limit"); got != "100" {
			t.Errorf("limit = %q, want 100", got)
		}
		writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_fixture_001","display_name":"合成客户甲","status":"active","manager_status":"confirmed","manager_name":"合成经理","data_cutoff_at":"2026-08-10T12:00:00Z","source_freshness":"fresh","service_period":{"status":"active","started_at":"2026-01-01T00:00:00Z","ends_at":"2026-12-31T00:00:00Z","source_status":"confirmed"},"last_customer_message_at":"2026-08-10T11:00:00Z","last_meeting_at":"2026-08-09T11:00:00Z","achievements":[{"text":"完成合成里程碑","evidence_event_ids":["evt-1"]}],"landed_skills":[{"text":"合成 Skill","evidence_event_ids":["evt-1"]}],"current_step":{"text":"试运行","evidence_event_ids":["evt-1"]},"next_step":{"text":"收集反馈","evidence_event_ids":["evt-1"]},"needs_follow_up":true,"dashboard_projection_status":"confirmed"}],"next_cursor":null}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	got, err := client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.CustomerListQuery{Page: 1, PageSize: 20, ServiceStatus: model.ServicePeriodStatusActive})
	if err != nil {
		t.Fatalf("ListCustomers() error = %v", err)
	}
	item := got.Items[0]
	if item.Manager.Status != model.ManagerStatusConfirmed || item.Manager.ManagerName != "合成经理" {
		t.Fatalf("manager = %#v, want normalized confirmed manager", item.Manager)
	}
	if item.ServicePeriod == nil || item.ServicePeriod.Status != model.ServicePeriodStatusActive || item.DashboardProjectionStatus != model.DashboardProjectionStatusConfirmed {
		t.Fatalf("dashboard projection was not preserved: %#v", item)
	}
	if len(item.Achievements) != 1 || item.Achievements[0].Text != "完成合成里程碑" {
		t.Fatalf("achievements = %#v, want one evidence-backed achievement", item.Achievements)
	}
}

func TestRemoteClientKeepsCustomerWithoutEvidenceCutoff(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_without_evidence","display_name":"合成无记录客户","manager_status":"no_owner","data_cutoff_at":null,"source_freshness":"missing","service_period":{"status":"active","source_status":"confirmed"},"achievements":[],"landed_skills":[],"dashboard_projection_status":"missing"}],"next_cursor":null}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	got, err := client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.CustomerListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListCustomers() error = %v", err)
	}
	if len(got.Items) != 1 || !got.Items[0].DataAsOf.IsZero() {
		t.Fatalf("items = %#v, want one customer with unknown cutoff", got.Items)
	}
}

func TestRemoteClientFollowsNativeCustomerCursorWithoutDroppingRows(t *testing.T) {
	t.Parallel()

	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		cursor := r.URL.Query().Get("cursor")
		switch cursor {
		case "":
			writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_001","display_name":"合成客户一","manager_status":"pending","data_cutoff_at":"2026-08-10T12:00:00Z","source_freshness":"fresh","service_period":{"status":"unknown","source_status":"pending"},"achievements":[],"landed_skills":[],"dashboard_projection_status":"pending"}],"next_cursor":"cust_001"}`)
		case "cust_001":
			writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_002","display_name":"合成客户二","manager_status":"no_owner","data_cutoff_at":"2026-08-10T12:00:00Z","source_freshness":"fresh","service_period":{"status":"expired","ends_at":"2026-08-01T00:00:00Z","source_status":"confirmed"},"achievements":[],"landed_skills":[],"dashboard_projection_status":"missing"}],"next_cursor":null}`)
		default:
			t.Fatalf("unexpected cursor %q", cursor)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	got, err := client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.CustomerListQuery{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListCustomers() error = %v", err)
	}
	if calls != 2 || len(got.Items) != 2 || got.Total != 2 {
		t.Fatalf("calls/items/total = %d/%d/%d, want 2/2/2", calls, len(got.Items), got.Total)
	}
}

func TestRemoteClientNormalizesSharedTimelineContentAndMeetingSummary(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestResponse(t, w, `{"items":[{"event_id":"meeting-1","event_type":"meeting","occurred_at":"2026-08-12T09:00:00Z","source_type":"feishu_meeting","title":"项目推进会","summary":"项目推进会","meeting_summary":"确认本周完成试运行。","meeting_summary_status":"confirmed","content":"会议原文","content_available":true,"evidence_id":"meeting-1","evidence_hash":"hash-meeting","cleaning_run_id":"run-1"},{"event_id":"chat-1","event_type":"chat_message","occurred_at":"2026-08-12T10:00:00Z","source_type":"feishu_chat","summary":"收到，我们今天测试","content":"收到，我们今天测试","actor_role":"customer","evidence_id":"chat-1","evidence_hash":"hash-chat","cleaning_run_id":"run-1"}]}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	got, err := client.GetCustomerTimeline(context.Background(), RequestScope{TenantID: 1, UserID: 2}, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerTimeline() error = %v", err)
	}
	if got.Items[0].SourceType != model.SourceTypeMeeting || got.Items[0].SourceSystem != model.SourceSystemFeishuMeeting || got.Items[0].Title != "项目推进会" || got.Items[0].MeetingSummary != "确认本周完成试运行。" || got.Items[0].Content != "会议原文" || got.Items[0].RunID != "run-1" {
		t.Fatalf("meeting was not normalized: %#v", got.Items[0])
	}
	if got.Items[1].SourceType != model.SourceTypeChat || got.Items[1].Title != "客户消息" || got.Items[1].Content != "收到，我们今天测试" || got.Items[1].ActorRole != "customer" {
		t.Fatalf("chat was not normalized: %#v", got.Items[1])
	}
}

func TestRemoteClientMapsContractErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
		wantKind   ErrorKind
	}{
		{name: "permission", statusCode: http.StatusForbidden, body: `{"error":{"code":"permission_denied","message":"denied"}}`, wantKind: ErrorPermissionDenied},
		{name: "not found", statusCode: http.StatusNotFound, body: `{"error":{"code":"not_found","message":"missing"}}`, wantKind: ErrorNotFound},
		{name: "pending", statusCode: http.StatusConflict, body: `{"error":{"code":"pending","message":"review"}}`, wantKind: ErrorPending},
		{name: "stale", statusCode: http.StatusPreconditionFailed, body: `{"error":{"code":"stale","message":"old"}}`, wantKind: ErrorStale},
		{name: "source missing", statusCode: http.StatusFailedDependency, body: `{"error":{"code":"source_missing","message":"no source"}}`, wantKind: ErrorSourceMissing},
		{name: "unavailable", statusCode: http.StatusServiceUnavailable, body: `{"error":{"code":"service_unavailable","message":"down"}}`, wantKind: ErrorServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.statusCode)
				writeTestResponse(t, w, tt.body)
			}))
			defer server.Close()

			client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
			if err != nil {
				t.Fatalf("NewRemoteClient() error = %v", err)
			}
			_, err = client.GetCustomer(context.Background(), RequestScope{TenantID: 1, UserID: 2}, "cust_fixture_001")
			if !IsErrorKind(err, tt.wantKind) {
				t.Fatalf("GetCustomer() error = %v, want kind %q", err, tt.wantKind)
			}
		})
	}
}

func TestRemoteClientRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestResponse(t, w, `not-json`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	_, err = client.GetSourceHealth(context.Background(), RequestScope{TenantID: 1, UserID: 2})
	if !IsErrorKind(err, ErrorInvalidResponse) {
		t.Fatalf("GetSourceHealth() error = %v, want invalid_response", err)
	}
}

func TestRemoteClientPreservesFormalSourceHealthFields(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/source-health" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		writeTestResponse(t, w, `{"items":[{"source_name":"wechat-archive","source_type":"wechat_chat","status":"error","last_record_at":"2026-08-13T06:40:27Z","last_checked_at":"2026-08-16T16:00:04Z","record_count":34609,"error_code":"source_stale","metadata":{"raw_status":"degraded","capture_scope":"at_me_only"},"last_success_at":"2026-08-13T06:40:27Z","data_as_of":"2026-08-13T06:40:27Z","message":"source_stale","pending_count":0,"failed_item_count":0}]}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.GetSourceHealth(context.Background(), RequestScope{TenantID: 1, UserID: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(result.Items))
	}
	item := result.Items[0]
	if item.SourceName != "wechat-archive" || item.RecordCount != 34609 || item.ErrorCode != "source_stale" {
		t.Fatalf("formal source fields lost: %#v", item)
	}
	if item.LastRecordAt == nil || item.LastCheckedAt == nil || item.Metadata["capture_scope"] != "at_me_only" {
		t.Fatalf("source timestamps or metadata lost: %#v", item)
	}
}

func TestRemoteClientRejectsUnknownManagerStatus(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestResponse(t, w, `{"items":[{"customer_uid":"cust_fixture_001","display_name":"合成客户甲","manager":{"status":"unmatched"},"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"healthy"}],"total":1,"page":1,"page_size":20,"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"healthy"}`)
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	_, err = client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 2}, request.CustomerListQuery{Page: 1, PageSize: 20})
	if !IsErrorKind(err, ErrorInvalidResponse) {
		t.Fatalf("ListCustomers() error = %v, want invalid_response for unmatched manager", err)
	}
}

func TestRemoteClientRejectsUnsafePathIDs(t *testing.T) {
	t.Parallel()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: "https://example.invalid"})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	scope := RequestScope{TenantID: 1, UserID: 2}
	if _, err := client.GetEvidence(context.Background(), scope, "cust_fixture_001", "../event"); !IsErrorKind(err, ErrorInvalidRequest) {
		t.Fatalf("GetEvidence() error = %v, want invalid_request", err)
	}
	if _, err := client.GetCleaningRun(context.Background(), scope, "run/other"); !IsErrorKind(err, ErrorInvalidRequest) {
		t.Fatalf("GetCleaningRun() error = %v, want invalid_request", err)
	}
}

func TestRemoteClientUsesFrozenRESTV1Paths(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	seen := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.Method+":"+r.URL.Path]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + ":" + r.URL.Path {
		case "GET:/v1/customers/cust_fixture_001":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","display_name":"合成客户甲","manager":{"status":"confirmed","manager_name":"合成经理"},"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"healthy"}`)
		case "GET:/v1/customers/cust_fixture_001/manager":
			writeTestResponse(t, w, `{"status":"confirmed","manager_name":"合成经理"}`)
		case "GET:/v1/customers/cust_fixture_001/state":
			writeTestResponse(t, w, `{"summary":"合成近况","risks":[],"commitments":[],"action_items":[],"updated_at":"2026-08-10T12:00:00+08:00"}`)
		case "GET:/v1/customers/cust_fixture_001/timeline":
			writeTestResponse(t, w, `{"items":[],"data_as_of":"2026-08-10T12:00:00+08:00","source_status":"healthy"}`)
		case "GET:/v1/customers/cust_fixture_001/meeting-summary-candidates":
			writeTestResponse(t, w, `{"items":[]}`)
		case "GET:/v1/customers/cust_fixture_001/evidence/evt_fixture_001":
			writeTestResponse(t, w, `{"event_id":"evt_fixture_001","customer_uid":"cust_fixture_001","source_type":"feishu_minutes","external_object_type":"feishu_minutes_transcript","external_id":"fixture","content":"fixture","content_hash":"sha256:fixture","captured_at":"2026-08-10T12:00:00+08:00","run_id":"run_fixture","data_as_of":"2026-08-10T12:00:00+08:00"}`)
		case "POST:/v1/customers/cust_fixture_001/evidence-search":
			writeTestResponse(t, w, `{"items":[]}`)
		case "GET:/v1/customers/cust_fixture_001/ai-context":
			writeTestResponse(t, w, `{"customer_uid":"cust_fixture_001","data_cutoff_at":"2026-08-10T12:00:00+08:00","source_freshness":"fresh","events":[]}`)
		case "GET:/v1/source-health":
			writeTestResponse(t, w, `{"items":[]}`)
		case "GET:/v1/cleaning/runs":
			writeTestResponse(t, w, `{"items":[],"total":0,"page":1,"page_size":20}`)
		case "GET:/v1/pending-reviews":
			writeTestResponse(t, w, `{"total":0,"by_type":{}}`)
		case "GET:/v1/cleaning/runs/run_fixture":
			writeTestResponse(t, w, `{"run_id":"run_fixture","status":"succeeded","started_at":"2026-08-10T12:00:00+08:00","rule_version":"fixture-v1","input_count":0,"confirmed_count":0,"pending_count":0,"failed_count":0}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewRemoteClient(RemoteClientConfig{BaseURL: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewRemoteClient() error = %v", err)
	}
	scope := RequestScope{TenantID: 1, UserID: 2}
	if _, err := client.GetCustomerDetail(context.Background(), scope, "cust_fixture_001"); err != nil {
		t.Fatalf("GetCustomerDetail() error = %v", err)
	}
	if _, err := client.GetEvidence(context.Background(), scope, "cust_fixture_001", "evt_fixture_001"); err != nil {
		t.Fatalf("GetEvidence() error = %v", err)
	}
	if _, err := client.SearchEvidence(context.Background(), scope, "cust_fixture_001", "样例", 8); err != nil {
		t.Fatalf("SearchEvidence() error = %v", err)
	}
	if _, err := client.GetSourceHealth(context.Background(), scope); err != nil {
		t.Fatalf("GetSourceHealth() error = %v", err)
	}
	if _, err := client.GetCleaningSummary(context.Background(), scope, request.CleaningSummaryQuery{Page: 1, PageSize: 20}); err != nil {
		t.Fatalf("GetCleaningSummary() error = %v", err)
	}
	if _, err := client.GetCleaningRun(context.Background(), scope, "run_fixture"); err != nil {
		t.Fatalf("GetCleaningRun() error = %v", err)
	}

	want := []string{
		"GET:/v1/customers/cust_fixture_001",
		"GET:/v1/customers/cust_fixture_001/manager",
		"GET:/v1/customers/cust_fixture_001/state",
		"GET:/v1/customers/cust_fixture_001/timeline",
		"GET:/v1/customers/cust_fixture_001/meeting-summary-candidates",
		"GET:/v1/customers/cust_fixture_001/evidence/evt_fixture_001",
		"POST:/v1/customers/cust_fixture_001/evidence-search",
		"GET:/v1/customers/cust_fixture_001/ai-context",
		"GET:/v1/source-health",
		"GET:/v1/cleaning/runs",
		"GET:/v1/pending-reviews",
		"GET:/v1/cleaning/runs/run_fixture",
	}
	mu.Lock()
	defer mu.Unlock()
	for _, key := range want {
		if seen[key] != 1 {
			t.Errorf("endpoint %s calls = %d, want 1", key, seen[key])
		}
	}
}

func writeTestResponse(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := w.Write([]byte(body)); err != nil {
		t.Errorf("write test response: %v", err)
	}
}
