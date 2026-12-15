package service

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	"github.com/xuri/excelize/v2"
)

func prepareExportFixture(t *testing.T) (annotationFixture, RequestScope) {
	t.Helper()
	fixture := setupMessageAnnotationFixture(t)
	if err := fixture.db.AutoMigrate(&annotationModel.ExportEvent{}); err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Exec(`
		CREATE TABLE sys_users (
			id INTEGER PRIMARY KEY,
			tenant_id integer,
			nick_name text,
			username text,
			deleted_at datetime
		)
	`).Error; err != nil {
		t.Fatal(err)
	}
	if err := fixture.db.Exec("INSERT INTO sys_users (id, tenant_id, nick_name, username) VALUES (?, ?, ?, ?)", fixture.scope.UserID, fixture.scope.TenantID, "员工甲", "employee-a").Error; err != nil {
		t.Fatal(err)
	}
	var assistant agentModel.AgentMessage
	if err := fixture.db.Where("message_id = ?", fixture.aiMessage).First(&assistant).Error; err != nil {
		t.Fatal(err)
	}
	reasoning := "NEVER_EXPORT_REASONING"
	toolCalls := agentModel.ToolCalls{{Function: schema.FunctionCall{Name: "secret_tool", Arguments: "NEVER_EXPORT_TOOL_ARGS"}}}
	if err := fixture.db.Model(&assistant).Updates(map[string]any{
		"reasoning_content": reasoning,
		"tool_calls":        toolCalls,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := (&MessageAnnotationService{}).Create(context.Background(), fixture.scope, annotationRequest.CreateMessageAnnotationRequest{
		SessionID: fixture.sessionID.String(), MessageID: fixture.aiMessage.String(),
		Quote: "第二段需要修改", Note: "请给出具体步骤",
	}); err != nil {
		t.Fatal(err)
	}
	manager := RequestScope{
		TenantID: fixture.scope.TenantID, OrgID: fixture.scope.OrgID, UserID: 88,
		CanManageAnnotations: true, AccessibleOrgIDs: []uint{fixture.scope.OrgID},
	}
	return fixture, manager
}

func TestExportJSONFullConversationIsSanitized(t *testing.T) {
	fixture, manager := prepareExportFixture(t)
	result, err := (&ExportService{}).Build(context.Background(), manager, annotationRequest.ExportAnnotationsRequest{
		AdminAnnotationSearch: annotationRequest.AdminAnnotationSearch{ProfileID: fixture.profile.ID},
		Format:                annotationRequest.ExportFormatJSON, Scope: annotationRequest.ExportScopeFull,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.MIME != "application/json" || !strings.HasSuffix(result.Filename, ".json") {
		t.Fatalf("json export metadata = %+v", result)
	}
	text := string(result.Data)
	for _, forbidden := range []string{"stable prompt", "NEVER_EXPORT_REASONING", "NEVER_EXPORT_TOOL_ARGS", "systemPrompt", "reasoningContent", "toolCalls"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("json export leaked forbidden data %q: %s", forbidden, text)
		}
	}
	var payload struct {
		Annotations   []json.RawMessage `json:"annotations"`
		Conversations []struct {
			SessionID string `json:"sessionID"`
			Messages  []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		} `json:"conversations"`
	}
	if err := json.Unmarshal(result.Data, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Annotations) != 1 || len(payload.Conversations) != 1 || payload.Conversations[0].SessionID != fixture.sessionID.String() {
		t.Fatalf("json export shape = %+v", payload)
	}
	if len(payload.Conversations[0].Messages) != 2 || payload.Conversations[0].Messages[0].Role != "user" || payload.Conversations[0].Messages[1].Role != "assistant" {
		t.Fatalf("sanitized messages = %+v", payload.Conversations[0].Messages)
	}
	var events []annotationModel.ExportEvent
	if err := fixture.db.Find(&events).Error; err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].OperatorID != manager.UserID || events[0].AnnotationCount != 1 || len(events[0].FilterSnapshot) == 0 {
		t.Fatalf("export audit events = %+v", events)
	}
}

func TestExportExcelContainsFeedbackAndSanitizedConversation(t *testing.T) {
	fixture, manager := prepareExportFixture(t)
	result, err := (&ExportService{}).Build(context.Background(), manager, annotationRequest.ExportAnnotationsRequest{
		AdminAnnotationSearch: annotationRequest.AdminAnnotationSearch{ProfileID: fixture.profile.ID},
		Format:                annotationRequest.ExportFormatExcel, Scope: annotationRequest.ExportScopeFull,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.MIME != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" || !strings.HasSuffix(result.Filename, ".xlsx") {
		t.Fatalf("excel export metadata = %+v", result)
	}
	book, err := excelize.OpenReader(bytes.NewReader(result.Data))
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	if got := book.GetSheetList(); len(got) != 2 || got[0] != "批注明细" || got[1] != "会话消息" {
		t.Fatalf("sheet list = %v", got)
	}
	rows, err := book.GetRows("批注明细")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || !strings.Contains(strings.Join(rows[1], "|"), "请给出具体步骤") {
		t.Fatalf("annotation rows = %v", rows)
	}
	for _, sheet := range book.GetSheetList() {
		rows, err := book.GetRows(sheet)
		if err != nil {
			t.Fatal(err)
		}
		flat, _ := json.Marshal(rows)
		for _, forbidden := range []string{"stable prompt", "NEVER_EXPORT_REASONING", "NEVER_EXPORT_TOOL_ARGS"} {
			if bytes.Contains(flat, []byte(forbidden)) {
				t.Fatalf("excel export leaked %q", forbidden)
			}
		}
	}
}
