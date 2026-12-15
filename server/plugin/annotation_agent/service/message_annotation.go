package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	"gorm.io/gorm"
)

// MessageAnnotationService manages employee-owned annotations and manager-safe views.
type MessageAnnotationService struct{}

func (s *MessageAnnotationService) Create(ctx context.Context, scope RequestScope, req annotationRequest.CreateMessageAnnotationRequest) (*annotationModel.MessageAnnotation, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	note, quote, err := validateAnnotationText(req.Note, req.Quote)
	if err != nil {
		return nil, err
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(req.SessionID))
	if err != nil {
		return nil, fmt.Errorf("sessionID非法: %w", err)
	}
	messageID, err := uuid.Parse(strings.TrimSpace(req.MessageID))
	if err != nil {
		return nil, fmt.Errorf("messageID非法: %w", err)
	}

	db := global.GVA_DB.WithContext(ctx)
	var session agentModel.AgentSession
	if err := db.Where(
		"session_id = ? AND tenant_id = ? AND org_id = ? AND created_by = ? AND is_anonymous = ?",
		sessionID, scope.TenantID, scope.OrgID, scope.UserID, false,
	).First(&session).Error; err != nil {
		return nil, fmt.Errorf("会话不存在或无权批注: %w", err)
	}
	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return nil, fmt.Errorf("会话未关联智能体")
	}
	var profile annotationModel.Profile
	if err := db.Where(
		"tenant_id = ? AND managed_agent_uuid = ? AND disabled_at IS NULL",
		scope.TenantID, *session.AgentUUID,
	).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("只有批注式智能体的消息可以批注")
		}
		return nil, fmt.Errorf("查询批注式智能体配置失败: %w", err)
	}
	var binding annotationModel.SessionBinding
	if err := db.Where(
		"session_id = ? AND tenant_id = ? AND profile_id = ? AND user_id = ? AND agent_uuid = ?",
		sessionID, scope.TenantID, profile.ID, scope.UserID, *session.AgentUUID,
	).First(&binding).Error; err != nil {
		return nil, fmt.Errorf("会话尚未绑定提示词版本: %w", err)
	}

	var assistant agentModel.AgentMessage
	if err := db.Where(
		"message_id = ? AND session_id = ? AND role = ?",
		messageID, sessionID, schema.Assistant,
	).First(&assistant).Error; err != nil {
		return nil, fmt.Errorf("只能批注该会话中已完成的AI消息: %w", err)
	}
	assistantSnapshot := visibleMessageText(assistant)
	if quote != "" && !strings.Contains(assistantSnapshot, quote) {
		return nil, fmt.Errorf("选中的文字不在该AI消息原文中")
	}

	var userMessage agentModel.AgentMessage
	var userMessageID *uuid.UUID
	userSnapshot := ""
	userErr := db.Where(
		"session_id = ? AND role = ? AND created_at <= ?",
		sessionID, schema.User, assistant.CreatedAt,
	).Order("created_at DESC").First(&userMessage).Error
	if userErr == nil {
		uid := userMessage.MessageID
		userMessageID = &uid
		userSnapshot = visibleMessageText(userMessage)
	} else if !errors.Is(userErr, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询同轮用户消息失败: %w", userErr)
	}

	annotation := annotationModel.MessageAnnotation{
		TenantID: scope.TenantID, OrgID: scope.OrgID, ProfileID: profile.ID, VersionID: binding.VersionID,
		SessionID: sessionID, MessageID: messageID, UserMessageID: userMessageID,
		Quote: quote, Note: note, AssistantSnapshot: assistantSnapshot, UserSnapshot: userSnapshot,
		CreatedBy: scope.UserID, UpdatedBy: scope.UserID,
	}
	if err := db.Create(&annotation).Error; err != nil {
		return nil, fmt.Errorf("保存批注失败: %w", err)
	}
	return &annotation, nil
}

func (s *MessageAnnotationService) Update(ctx context.Context, scope RequestScope, req annotationRequest.UpdateMessageAnnotationRequest) (*annotationModel.MessageAnnotation, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	note, quote, err := validateAnnotationText(req.Note, req.Quote)
	if err != nil {
		return nil, err
	}
	var annotation annotationModel.MessageAnnotation
	db := global.GVA_DB.WithContext(ctx)
	if err := db.Where("id = ? AND tenant_id = ? AND created_by = ?", req.ID, scope.TenantID, scope.UserID).First(&annotation).Error; err != nil {
		return nil, fmt.Errorf("批注不存在或无权修改: %w", err)
	}
	if quote != "" && !strings.Contains(annotation.AssistantSnapshot, quote) {
		return nil, fmt.Errorf("选中的文字不在该AI消息原文中")
	}
	result := db.Model(&annotation).Where("id = ? AND tenant_id = ? AND created_by = ?", req.ID, scope.TenantID, scope.UserID).
		Updates(map[string]interface{}{"quote": quote, "note": note, "updated_by": scope.UserID})
	if result.Error != nil {
		return nil, fmt.Errorf("更新批注失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("批注不存在或无权修改")
	}
	if err := db.Where("id = ? AND tenant_id = ? AND created_by = ?", req.ID, scope.TenantID, scope.UserID).First(&annotation).Error; err != nil {
		return nil, fmt.Errorf("回读批注失败: %w", err)
	}
	return &annotation, nil
}

func (s *MessageAnnotationService) Delete(ctx context.Context, scope RequestScope, req annotationRequest.DeleteMessageAnnotationRequest) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	result := global.GVA_DB.WithContext(ctx).Where("id = ? AND tenant_id = ? AND created_by = ?", req.ID, scope.TenantID, scope.UserID).
		Delete(&annotationModel.MessageAnnotation{})
	if result.Error != nil {
		return fmt.Errorf("删除批注失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("批注不存在或无权删除")
	}
	return nil
}

func (s *MessageAnnotationService) ListOwn(ctx context.Context, scope RequestScope, req annotationRequest.OwnAnnotationSearch) ([]annotationModel.MessageAnnotation, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&annotationModel.MessageAnnotation{}).
		Where("tenant_id = ? AND created_by = ?", scope.TenantID, scope.UserID)
	if strings.TrimSpace(req.SessionID) != "" {
		sessionID, err := uuid.Parse(strings.TrimSpace(req.SessionID))
		if err != nil {
			return nil, fmt.Errorf("sessionID非法: %w", err)
		}
		db = db.Where("session_id = ?", sessionID)
	}
	if strings.TrimSpace(req.MessageID) != "" {
		messageID, err := uuid.Parse(strings.TrimSpace(req.MessageID))
		if err != nil {
			return nil, fmt.Errorf("messageID非法: %w", err)
		}
		db = db.Where("message_id = ?", messageID)
	}
	if strings.TrimSpace(req.SessionID) == "" && strings.TrimSpace(req.MessageID) == "" {
		return nil, fmt.Errorf("sessionID与messageID不能同时为空")
	}
	list := make([]annotationModel.MessageAnnotation, 0)
	if err := db.Order("created_at ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询我的批注失败: %w", err)
	}
	return list, nil
}

func (s *MessageAnnotationService) ListAdmin(ctx context.Context, scope RequestScope, req annotationRequest.AdminAnnotationSearch, maxRows int) ([]annotationResponse.AnnotationRecord, int64, error) {
	if err := scope.Validate(); err != nil {
		return nil, 0, err
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, 0, err
	}
	canManage, err := Service.Permission.CanManageFeedback(ctx, scope, *profile)
	if err != nil {
		return nil, 0, err
	}
	if !canManage {
		return nil, 0, fmt.Errorf("无权查看员工批注")
	}
	orgIDs := uniqueUintValues(scope.AccessibleOrgIDs)
	if len(orgIDs) == 0 {
		return nil, 0, fmt.Errorf("没有可查看的组织范围")
	}
	if req.OrgID != nil && !containsUint(orgIDs, *req.OrgID) {
		return nil, 0, fmt.Errorf("无权查看该组织的批注")
	}

	db := global.GVA_DB.WithContext(ctx).Table("annotation_agent_message_annotations AS annotations").
		Where("annotations.deleted_at IS NULL AND annotations.tenant_id = ? AND annotations.profile_id = ?", scope.TenantID, profile.ID).
		Where("annotations.org_id IN ?", orgIDs)
	if req.VersionID != nil {
		db = db.Where("annotations.version_id = ?", *req.VersionID)
	}
	if req.UserID != nil {
		db = db.Where("annotations.created_by = ?", *req.UserID)
	}
	if req.OrgID != nil {
		db = db.Where("annotations.org_id = ?", *req.OrgID)
	}
	if req.StartCreatedAt != nil {
		db = db.Where("annotations.created_at >= ?", *req.StartCreatedAt)
	}
	if req.EndCreatedAt != nil {
		db = db.Where("annotations.created_at <= ?", *req.EndCreatedAt)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("annotations.note LIKE ? OR annotations.quote LIKE ? OR annotations.assistant_snapshot LIKE ? OR annotations.user_snapshot LIKE ?", like, like, like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计批注数量失败: %w", err)
	}
	list := make([]annotationResponse.AnnotationRecord, 0)
	query := db.Select(`
		annotations.id, annotations.created_at, annotations.updated_at,
		annotations.org_id, annotations.created_by AS user_id,
		COALESCE(sys_users.nick_name, '') AS nickname, COALESCE(sys_users.username, '') AS username,
		annotations.version_id, versions.version_no,
		annotations.session_id, annotations.message_id, annotations.user_message_id,
		annotations.quote, annotations.note, annotations.assistant_snapshot, annotations.user_snapshot`).
		Joins("LEFT JOIN sys_users ON sys_users.id = annotations.created_by AND sys_users.tenant_id = annotations.tenant_id AND sys_users.deleted_at IS NULL").
		Joins("LEFT JOIN annotation_agent_prompt_versions AS versions ON versions.id = annotations.version_id AND versions.deleted_at IS NULL").
		Order("annotations.created_at DESC, annotations.id DESC")
	if maxRows > 0 {
		if maxRows > 5000 {
			maxRows = 5000
		}
		query = query.Limit(maxRows)
	} else {
		query = query.Scopes(req.Paginate())
	}
	if err := query.Scan(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询批注明细失败: %w", err)
	}
	return list, total, nil
}

// ListVersionFeedback shares feedback text among current members of the same
// agent/version. Conversation snapshots remain hidden unless the conversation
// owner explicitly published that conversation to agent members.
func (s *MessageAnnotationService) ListVersionFeedback(ctx context.Context, scope RequestScope, req annotationRequest.VersionFeedbackSearch) ([]annotationResponse.VersionFeedbackRecord, int64, error) {
	if err := scope.Validate(); err != nil {
		return nil, 0, err
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, 0, err
	}
	canUse, err := Service.Permission.CanUseProfile(ctx, scope, *profile)
	if err != nil {
		return nil, 0, err
	}
	if !canUse {
		return nil, 0, fmt.Errorf("无权查看该智能体的版本反馈")
	}
	var version annotationModel.PromptVersion
	if err := global.GVA_DB.WithContext(ctx).Select("id", "version_no").Where(
		"id = ? AND tenant_id = ? AND profile_id = ?", req.VersionID, scope.TenantID, profile.ID,
	).First(&version).Error; err != nil {
		return nil, 0, fmt.Errorf("提示词版本不存在: %w", err)
	}
	db := global.GVA_DB.WithContext(ctx).Table("annotation_agent_message_annotations AS annotations").
		Where("annotations.deleted_at IS NULL AND annotations.tenant_id = ? AND annotations.profile_id = ? AND annotations.version_id = ?",
			scope.TenantID, profile.ID, version.ID)
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计版本反馈失败: %w", err)
	}
	type feedbackRow struct {
		ID                uint
		CreatedAt         time.Time
		UserID            uint
		Nickname          string
		Username          string
		ProfileID         uint
		VersionID         uint
		VersionNo         int
		Note              string
		VisibilityScope   string
		SessionID         uuid.UUID
		MessageID         uuid.UUID
		Quote             string
		AssistantSnapshot string
		UserSnapshot      string
	}
	rows := make([]feedbackRow, 0)
	query := db.Select(`annotations.id, annotations.created_at, annotations.created_by AS user_id,
		COALESCE(sys_users.nick_name, '') AS nickname, COALESCE(sys_users.username, '') AS username,
		annotations.profile_id, annotations.version_id, versions.version_no, annotations.note,
		COALESCE(bindings.visibility_scope, 'private') AS visibility_scope,
		annotations.session_id, annotations.message_id, annotations.quote,
		annotations.assistant_snapshot, annotations.user_snapshot`).
		Joins("LEFT JOIN sys_users ON sys_users.id = annotations.created_by AND sys_users.tenant_id = annotations.tenant_id AND sys_users.deleted_at IS NULL").
		Joins("JOIN annotation_agent_prompt_versions AS versions ON versions.id = annotations.version_id AND versions.deleted_at IS NULL").
		Joins("LEFT JOIN annotation_agent_session_bindings AS bindings ON bindings.session_id = annotations.session_id AND bindings.tenant_id = annotations.tenant_id").
		Order("annotations.created_at DESC, annotations.id DESC").Scopes(req.Paginate())
	if err := query.Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("查询版本反馈失败: %w", err)
	}
	items := make([]annotationResponse.VersionFeedbackRecord, 0, len(rows))
	for _, row := range rows {
		item := annotationResponse.VersionFeedbackRecord{
			ID: row.ID, CreatedAt: row.CreatedAt, UserID: row.UserID, Nickname: row.Nickname, Username: row.Username,
			ProfileID: row.ProfileID, VersionID: row.VersionID, VersionNo: row.VersionNo, Note: row.Note,
			ConversationPublic: row.VisibilityScope == annotationModel.SessionVisibilityAgentMembers,
		}
		if item.ConversationPublic {
			sessionID, messageID := row.SessionID, row.MessageID
			quote, assistantSnapshot, userSnapshot := row.Quote, row.AssistantSnapshot, row.UserSnapshot
			item.SessionID, item.MessageID = &sessionID, &messageID
			item.Quote, item.AssistantSnapshot, item.UserSnapshot = &quote, &assistantSnapshot, &userSnapshot
		}
		items = append(items, item)
	}
	return items, total, nil
}

func validateAnnotationText(noteInput, quoteInput string) (string, string, error) {
	note := strings.TrimSpace(noteInput)
	quote := strings.TrimSpace(quoteInput)
	if note == "" {
		return "", "", fmt.Errorf("批注内容不能为空")
	}
	if utf8.RuneCountInString(note) > 4000 {
		return "", "", fmt.Errorf("批注内容不能超过4000字")
	}
	if utf8.RuneCountInString(quote) > 2000 {
		return "", "", fmt.Errorf("选中原文不能超过2000字")
	}
	return note, quote, nil
}

func visibleMessageText(message agentModel.AgentMessage) string {
	if message.Content == nil {
		return "[非文本消息]"
	}
	parts := make([]string, 0)
	for _, part := range *message.Content {
		if part.Type == schema.ChatMessagePartTypeText && strings.TrimSpace(part.Text) != "" {
			parts = append(parts, part.Text)
		}
	}
	if len(parts) == 0 {
		return "[非文本消息]"
	}
	return strings.Join(parts, "\n")
}

func containsUint(values []uint, target uint) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
