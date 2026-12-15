package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	"github.com/xuri/excelize/v2"
	"gorm.io/datatypes"
)

const maxExportAnnotations = 5000

// ExportService builds sanitized Excel and JSON feedback exports.
type ExportService struct{}

// ExportResult contains an in-memory download and never writes business data.
type ExportResult struct {
	Data     []byte
	Filename string
	MIME     string
}

type exportConversation struct {
	SessionID uuid.UUID                                      `json:"sessionID"`
	Messages  []annotationResponse.ExportConversationMessage `json:"messages"`
}

type exportPayload struct {
	ExportedAt    time.Time                             `json:"exportedAt"`
	Scope         string                                `json:"scope"`
	Annotations   []annotationResponse.AnnotationRecord `json:"annotations"`
	Conversations []exportConversation                  `json:"conversations,omitempty"`
}

// Build exports only visible user/assistant text and annotation records. Prompt
// content, reasoning, tool calls and model configuration are never selected.
func (s *ExportService) Build(ctx context.Context, scope RequestScope, req annotationRequest.ExportAnnotationsRequest) (*ExportResult, error) {
	format := strings.ToLower(strings.TrimSpace(req.Format))
	exportScope := strings.ToLower(strings.TrimSpace(req.Scope))
	if format != annotationRequest.ExportFormatJSON && format != annotationRequest.ExportFormatExcel {
		return nil, fmt.Errorf("导出格式仅支持excel或json")
	}
	if exportScope != annotationRequest.ExportScopeTurn && exportScope != annotationRequest.ExportScopeFull {
		return nil, fmt.Errorf("导出范围仅支持批注轮次或完整会话")
	}
	annotations, total, err := Service.MessageAnnotation.ListAdmin(ctx, scope, req.AdminAnnotationSearch, maxExportAnnotations)
	if err != nil {
		return nil, err
	}
	if total > maxExportAnnotations {
		return nil, fmt.Errorf("批注数量为%d，单次最多导出%d条，请缩小筛选范围", total, maxExportAnnotations)
	}
	conversations := make([]exportConversation, 0)
	if exportScope == annotationRequest.ExportScopeFull {
		conversations, err = s.loadConversations(ctx, annotations)
		if err != nil {
			return nil, err
		}
	}
	payload := exportPayload{
		ExportedAt: time.Now(), Scope: exportScope, Annotations: annotations, Conversations: conversations,
	}
	stamp := time.Now().Format("20060102-150405")
	var result *ExportResult
	if format == annotationRequest.ExportFormatJSON {
		data, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("生成JSON导出失败: %w", err)
		}
		result = &ExportResult{Data: data, Filename: "批注式智能体-批注-" + stamp + ".json", MIME: "application/json"}
	} else {
		data, err := buildAnnotationWorkbook(payload)
		if err != nil {
			return nil, err
		}
		result = &ExportResult{
			Data: data, Filename: "批注式智能体-批注-" + stamp + ".xlsx",
			MIME: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		}
	}
	if err := s.recordExportEvent(ctx, scope, req, total); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *ExportService) recordExportEvent(ctx context.Context, scope RequestScope, req annotationRequest.ExportAnnotationsRequest, total int64) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	filterJSON, err := json.Marshal(map[string]any{
		"versionID": req.VersionID, "userID": req.UserID, "orgID": req.OrgID,
		"startCreatedAt": req.StartCreatedAt, "endCreatedAt": req.EndCreatedAt,
		"hasKeyword": strings.TrimSpace(req.Keyword) != "",
	})
	if err != nil {
		return fmt.Errorf("序列化导出审计范围失败: %w", err)
	}
	event := annotationModel.ExportEvent{
		TenantID: scope.TenantID, ProfileID: profile.ID, OperatorID: scope.UserID,
		Format: strings.ToLower(strings.TrimSpace(req.Format)), Scope: strings.ToLower(strings.TrimSpace(req.Scope)),
		AnnotationCount: int(total), FilterSnapshot: datatypes.JSON(filterJSON),
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&event).Error; err != nil {
		return fmt.Errorf("记录导出审计事件失败: %w", err)
	}
	return nil
}

func (s *ExportService) loadConversations(ctx context.Context, annotations []annotationResponse.AnnotationRecord) ([]exportConversation, error) {
	sessionSet := make(map[uuid.UUID]struct{}, len(annotations))
	for _, item := range annotations {
		sessionSet[item.SessionID] = struct{}{}
	}
	if len(sessionSet) == 0 {
		return []exportConversation{}, nil
	}
	sessionIDs := make([]uuid.UUID, 0, len(sessionSet))
	for sessionID := range sessionSet {
		sessionIDs = append(sessionIDs, sessionID)
	}
	messages := make([]agentModel.AgentMessage, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Select("message_id", "session_id", "role", "content", "created_at").
		Where("session_id IN ? AND role IN ?", sessionIDs, []schema.RoleType{schema.User, schema.Assistant}).
		Order("session_id ASC, created_at ASC, message_id ASC").Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("读取批注会话失败: %w", err)
	}
	grouped := make(map[uuid.UUID][]annotationResponse.ExportConversationMessage, len(sessionIDs))
	for _, message := range messages {
		if message.SessionID == nil {
			continue
		}
		grouped[*message.SessionID] = append(grouped[*message.SessionID], annotationResponse.ExportConversationMessage{
			SessionID: *message.SessionID, MessageID: message.MessageID, Role: string(message.Role),
			Content: visibleMessageText(message), CreatedAt: message.CreatedAt,
		})
	}
	sort.Slice(sessionIDs, func(i, j int) bool { return sessionIDs[i].String() < sessionIDs[j].String() })
	result := make([]exportConversation, 0, len(sessionIDs))
	for _, sessionID := range sessionIDs {
		result = append(result, exportConversation{SessionID: sessionID, Messages: grouped[sessionID]})
	}
	return result, nil
}

func buildAnnotationWorkbook(payload exportPayload) ([]byte, error) {
	book := excelize.NewFile()
	defaultSheet := book.GetSheetName(0)
	if err := book.SetSheetName(defaultSheet, "批注明细"); err != nil {
		return nil, fmt.Errorf("创建批注明细工作表失败: %w", err)
	}
	annotationHeaders := []string{
		"批注ID", "提交时间", "组织ID", "员工ID", "员工姓名", "员工账号", "提示词版本", "会话ID",
		"AI消息ID", "同轮用户问题", "AI回复", "选中原文", "批注内容",
	}
	for col, header := range annotationHeaders {
		if err := setWorkbookCell(book, "批注明细", col+1, 1, header); err != nil {
			return nil, err
		}
	}
	for rowIndex, item := range payload.Annotations {
		values := []any{
			item.ID, item.CreatedAt.Format(time.RFC3339), item.OrgID, item.UserID, item.Nickname, item.Username,
			fmt.Sprintf("v%d", item.VersionNo), item.SessionID.String(), item.MessageID.String(), item.UserSnapshot,
			item.AssistantSnapshot, item.Quote, item.Note,
		}
		for col, value := range values {
			if err := setWorkbookCell(book, "批注明细", col+1, rowIndex+2, value); err != nil {
				return nil, err
			}
		}
	}
	if err := book.SetColWidth("批注明细", "A", "I", 20); err != nil {
		return nil, fmt.Errorf("设置批注明细列宽失败: %w", err)
	}
	if err := book.SetColWidth("批注明细", "J", "M", 42); err != nil {
		return nil, fmt.Errorf("设置批注正文列宽失败: %w", err)
	}
	if payload.Scope == annotationRequest.ExportScopeFull {
		if _, err := book.NewSheet("会话消息"); err != nil {
			return nil, fmt.Errorf("创建会话消息工作表失败: %w", err)
		}
		messageHeaders := []string{"会话ID", "消息ID", "时间", "角色", "可见正文"}
		for col, header := range messageHeaders {
			if err := setWorkbookCell(book, "会话消息", col+1, 1, header); err != nil {
				return nil, err
			}
		}
		row := 2
		for _, conversation := range payload.Conversations {
			for _, message := range conversation.Messages {
				values := []any{message.SessionID.String(), message.MessageID.String(), message.CreatedAt.Format(time.RFC3339), message.Role, message.Content}
				for col, value := range values {
					if err := setWorkbookCell(book, "会话消息", col+1, row, value); err != nil {
						return nil, err
					}
				}
				row++
			}
		}
		if err := book.SetColWidth("会话消息", "A", "D", 24); err != nil {
			return nil, fmt.Errorf("设置会话消息标识列宽失败: %w", err)
		}
		if err := book.SetColWidth("会话消息", "E", "E", 60); err != nil {
			return nil, fmt.Errorf("设置会话消息正文列宽失败: %w", err)
		}
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("生成Excel导出失败: %w", err)
	}
	if err := book.Close(); err != nil {
		return nil, fmt.Errorf("关闭Excel导出失败: %w", err)
	}
	return buffer.Bytes(), nil
}

func setWorkbookCell(book *excelize.File, sheet string, column, row int, value any) error {
	cell, err := excelize.CoordinatesToCellName(column, row)
	if err != nil {
		return fmt.Errorf("计算%s单元格位置失败: %w", sheet, err)
	}
	if err := book.SetCellValue(sheet, cell, value); err != nil {
		return fmt.Errorf("写入%s单元格%s失败: %w", sheet, cell, err)
	}
	return nil
}
