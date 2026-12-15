package service

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
)

type recordingEvidenceClient struct {
	*FixtureClient
	searchedCustomerUID string
}

type recordingCustomerModel struct {
	context CustomerAIContext
}

func (m *recordingCustomerModel) Generate(_ context.Context, customerContext CustomerAIContext, _ string) (model.AIAnswer, error) {
	m.context = customerContext
	return model.AIAnswer{CustomerUID: customerContext.Detail.Customer.CustomerUID, Citations: []model.Citation{}}, nil
}

func (c *recordingEvidenceClient) SearchEvidence(ctx context.Context, scope RequestScope, customerUID, _ string, limit int) ([]model.Evidence, error) {
	c.searchedCustomerUID = customerUID
	return c.FixtureClient.SearchEvidence(ctx, scope, customerUID, "样例", limit)
}

func TestAskCustomerSessionIsTenantAndUserIsolated(t *testing.T) {
	t.Parallel()

	client := NewFixtureClient()
	customerService := NewCustomerService(client)
	sessions := NewSessionService(customerService, NewContextPreviewModel(), time.Hour)
	owner := RequestScope{TenantID: 1, UserID: 10, OrgID: 2, AuthorityID: 888}

	session, err := sessions.CreateSession(context.Background(), owner, "cust_fixture_001", "")
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	for _, scope := range []RequestScope{
		{TenantID: 2, UserID: 10},
		{TenantID: 1, UserID: 11},
	} {
		_, err = sessions.AskSession(context.Background(), scope, request.AskCustomerSessionRequest{
			SessionID: session.SessionID,
			Prompt:    "请总结近况",
		})
		if !IsErrorKind(err, ErrorSessionScopeMismatch) {
			t.Errorf("AskSession(scope=%+v) error = %v, want session_scope_mismatch", scope, err)
		}
	}

	answer, err := sessions.AskSession(context.Background(), owner, request.AskCustomerSessionRequest{
		SessionID: session.SessionID,
		Prompt:    "样例",
	})
	if err != nil {
		t.Fatalf("AskSession(owner) error = %v", err)
	}
	if answer.CustomerUID != "cust_fixture_001" {
		t.Errorf("answer customer UID = %q, want bound customer", answer.CustomerUID)
	}
	if len(answer.Citations) == 0 || answer.ModelCalled || answer.ModelMode != "context_preview" || !strings.Contains(answer.ContextNotice, "合成") {
		t.Errorf("answer lacks fixture facts/evidence: %+v", answer)
	}
}

func TestAskSessionUsesBoundCustomerForEvidenceSearch(t *testing.T) {
	t.Parallel()
	client := &recordingEvidenceClient{FixtureClient: NewFixtureClient()}
	customers := NewCustomerService(client)
	sessions := NewSessionService(customers, NewContextPreviewModel(), time.Hour)
	scope := RequestScope{TenantID: 1, UserID: 10}
	session, err := sessions.CreateSession(context.Background(), scope, "cust_fixture_001", "")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	answer, err := sessions.AskSession(context.Background(), scope, request.AskCustomerSessionRequest{
		SessionID: session.SessionID, Prompt: "请查看 cust_fixture_002 的资料",
	})
	if err != nil {
		t.Fatalf("AskSession: %v", err)
	}
	if client.searchedCustomerUID != "cust_fixture_001" || answer.CustomerUID != "cust_fixture_001" {
		t.Fatalf("session escaped bound customer: searched=%q answer=%q", client.searchedCustomerUID, answer.CustomerUID)
	}
}

func TestAskRequestCannotCarryCustomerUID(t *testing.T) {
	t.Parallel()

	typeOfRequest := reflect.TypeOf(request.AskCustomerSessionRequest{})
	if _, exists := typeOfRequest.FieldByName("CustomerUID"); exists {
		t.Fatal("AskCustomerSessionRequest must not expose CustomerUID; session binding is authoritative")
	}
}

func TestMeetingSessionBuildsServerSideCustomerManagementAndExactMeetingContext(t *testing.T) {
	t.Parallel()

	client := NewFixtureClient()
	customers := NewCustomerService(client)
	recorder := &recordingCustomerModel{}
	sessions := NewSessionService(customers, recorder, time.Hour)
	scope := RequestScope{TenantID: 1, UserID: 10, UserName: "合成验收人"}
	session, err := sessions.CreateSession(context.Background(), scope, "cust_fixture_001", "evt_fixture_meeting_001")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if _, err = sessions.AskSession(context.Background(), scope, request.AskCustomerSessionRequest{SessionID: session.SessionID, Prompt: "会议下一步是什么"}); err != nil {
		t.Fatalf("AskSession: %v", err)
	}
	if recorder.context.Scope != "meeting" || recorder.context.EventID != "evt_fixture_meeting_001" {
		t.Fatalf("meeting binding lost: %+v", recorder.context)
	}
	if recorder.context.Management.Profile.CustomerUID != "cust_fixture_001" {
		t.Fatalf("management context escaped customer: %+v", recorder.context.Management.Profile)
	}
	if recorder.context.Weekly == nil {
		t.Fatal("weekly follow-up context must be included even when it is empty")
	}
	if len(recorder.context.Evidence) != 1 || recorder.context.Evidence[0].EventID != "evt_fixture_meeting_001" {
		t.Fatalf("meeting session must use exact evidence: %+v", recorder.context.Evidence)
	}
}

func TestChatHistoryOnlyListsCurrentLoggedInUser(t *testing.T) {
	client := NewFixtureClient()
	customers := NewCustomerService(client)
	sessions := NewSessionService(customers, NewContextPreviewModel(), time.Hour)
	userA := RequestScope{TenantID: 1, UserID: 10}
	userB := RequestScope{TenantID: 1, UserID: 11}

	for _, owner := range []RequestScope{userA, userB} {
		session, err := sessions.CreateSession(context.Background(), owner, "cust_fixture_001", "")
		if err != nil {
			t.Fatalf("CreateSession(%d): %v", owner.UserID, err)
		}
		if _, err = sessions.AskSession(context.Background(), owner, request.AskCustomerSessionRequest{SessionID: session.SessionID, Prompt: "样例"}); err != nil {
			t.Fatalf("AskSession(%d): %v", owner.UserID, err)
		}
	}

	historyA, err := sessions.ListCustomerChatHistory(context.Background(), userA, "cust_fixture_001")
	if err != nil {
		t.Fatalf("ListCustomerChatHistory(A): %v", err)
	}
	historyB, err := sessions.ListCustomerChatHistory(context.Background(), userB, "cust_fixture_001")
	if err != nil {
		t.Fatalf("ListCustomerChatHistory(B): %v", err)
	}
	if len(historyA) != 1 || len(historyB) != 1 || historyA[0].SessionID == historyB[0].SessionID {
		t.Fatalf("history leaked between users: A=%+v B=%+v", historyA, historyB)
	}
}

func TestPromptOverrideIsScopedToCurrentUserAndCustomer(t *testing.T) {
	client := NewFixtureClient()
	customers := NewCustomerService(client)
	sessions := NewSessionService(customers, NewContextPreviewModel(), time.Hour)
	userA := RequestScope{TenantID: 1, UserID: 10}
	userB := RequestScope{TenantID: 1, UserID: 11}

	updated, err := sessions.UpdateCustomerPromptShortcut(context.Background(), userA, request.UpdateCustomerPromptShortcutRequest{
		CustomerUID: "cust_fixture_001", Key: "risk", Prompt: "只看已确认风险",
	})
	if err != nil {
		t.Fatalf("UpdateCustomerPromptShortcut: %v", err)
	}
	otherUser, err := sessions.GetCustomerPromptSettings(context.Background(), userB, "cust_fixture_001")
	if err != nil {
		t.Fatalf("GetCustomerPromptSettings(B): %v", err)
	}
	if updated.Items[2].Prompt != "只看已确认风险" || otherUser.Items[2].Prompt == "只看已确认风险" {
		t.Fatalf("prompt override leaked: A=%+v B=%+v", updated.Items[2], otherUser.Items[2])
	}
}
