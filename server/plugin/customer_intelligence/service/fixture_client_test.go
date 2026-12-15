package service

import (
	"context"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

func TestFixtureClientPreservesManagerStatesAndEvidence(t *testing.T) {
	t.Parallel()

	client := NewFixtureClient()
	list, err := client.ListCustomers(context.Background(), RequestScope{TenantID: 1, UserID: 1}, request.CustomerListQuery{Page: 1, PageSize: 100})
	if err != nil {
		t.Fatalf("ListCustomers() error = %v", err)
	}

	wantStatuses := map[model.ManagerStatus]bool{
		model.ManagerStatusConfirmed:  false,
		model.ManagerStatusNoOwner:    false,
		model.ManagerStatusPending:    false,
		model.ManagerStatusHistorical: false,
	}
	for _, customer := range list.Items {
		if customer.CustomerUID == customer.DisplayName {
			t.Errorf("customer UID must not equal display name: %q", customer.CustomerUID)
		}
		if _, ok := wantStatuses[customer.Manager.Status]; ok {
			wantStatuses[customer.Manager.Status] = true
		}
		if customer.DataMode != model.DataModeFixture {
			t.Errorf("data mode = %q, want fixture", customer.DataMode)
		}
	}
	for status, seen := range wantStatuses {
		if !seen {
			t.Errorf("fixture missing manager status %q", status)
		}
	}

	detail, err := client.GetCustomerDetail(context.Background(), RequestScope{TenantID: 1, UserID: 1}, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerDetail() error = %v", err)
	}
	seenSourceTypes := map[model.SourceType]bool{}
	seenSummaryStatuses := map[model.MeetingSummaryStatus]bool{}
	for _, event := range detail.Timeline {
		seenSourceTypes[event.SourceType] = true
		if event.SourceType == model.SourceTypeMeeting {
			seenSummaryStatuses[event.MeetingSummaryStatus] = true
		}
		if event.EvidenceID == "" || event.RunID == "" || (event.MeetingSummaryStatus != model.MeetingSummaryMissing && event.EvidenceHash == "") {
			t.Errorf("timeline event lacks evidence traceability: %+v", event)
		}
		if !isAllowedCustomerEvidenceSource(event.SourceSystem) {
			t.Errorf("fixture contains non-Feishu source: %+v", event)
		}
	}
	if !seenSourceTypes[model.SourceTypeChat] || !seenSourceTypes[model.SourceTypeMeeting] {
		t.Errorf("timeline source types = %v, want chat and meeting", seenSourceTypes)
	}
	for _, status := range []model.MeetingSummaryStatus{model.MeetingSummaryPending, model.MeetingSummaryConfirmed, model.MeetingSummaryRejected, model.MeetingSummaryMissing} {
		if !seenSummaryStatuses[status] {
			t.Errorf("fixture missing meeting summary status %q", status)
		}
	}
	if len(detail.Timeline) == 0 {
		t.Fatal("fixture detail timeline is empty")
	}
	evidence, err := client.GetEvidence(context.Background(), RequestScope{TenantID: 1, UserID: 1}, detail.Customer.CustomerUID, detail.Timeline[0].EventID)
	if err != nil {
		t.Fatalf("GetEvidence(event_id) error = %v", err)
	}
	if evidence.EventID != detail.Timeline[0].EventID {
		t.Errorf("evidence event_id = %q, want %q", evidence.EventID, detail.Timeline[0].EventID)
	}
}
