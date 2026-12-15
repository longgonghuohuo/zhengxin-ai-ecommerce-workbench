package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	"gorm.io/gorm"
)

// WorkspaceService provides the safe two-level agent/conversation workspace.
type WorkspaceService struct{}

// ListAgents returns only profiles the caller can currently use. Prompt bodies
// and source-agent runtime details never cross this boundary.
func (s *WorkspaceService) ListAgents(ctx context.Context, scope RequestScope) ([]annotationResponse.WorkspaceAgent, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	profiles := make([]annotationModel.Profile, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("tenant_id = ? AND disabled_at IS NULL", scope.TenantID).
		Order("updated_at DESC, id DESC").Find(&profiles).Error; err != nil {
		return nil, fmt.Errorf("查询批注式智能体列表失败: %w", err)
	}
	items := make([]annotationResponse.WorkspaceAgent, 0, len(profiles))
	for _, profile := range profiles {
		canUse, err := Service.Permission.CanUseProfile(ctx, scope, profile)
		if err != nil {
			return nil, err
		}
		if !canUse {
			continue
		}
		var managed agentModel.Agent
		if err := global.GVA_DB.WithContext(ctx).Select("uuid", "name", "description", "avatar").
			Where("uuid = ?", profile.ManagedAgentUUID).First(&managed).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, fmt.Errorf("查询托管智能体失败: %w", err)
		}
		stableVersionNo := 0
		if profile.StableVersionID != nil {
			if err := global.GVA_DB.WithContext(ctx).Model(&annotationModel.PromptVersion{}).
				Where("id = ? AND tenant_id = ? AND profile_id = ?", *profile.StableVersionID, scope.TenantID, profile.ID).
				Pluck("version_no", &stableVersionNo).Error; err != nil {
				return nil, fmt.Errorf("查询正式提示词版本失败: %w", err)
			}
		}
		creatorName := ""
		if err := global.GVA_DB.WithContext(ctx).Table("sys_users").
			Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", profile.CreatedBy, scope.TenantID).
			Select("COALESCE(NULLIF(nick_name, ''), username)").Scan(&creatorName).Error; err != nil {
			return nil, fmt.Errorf("查询智能体创建人失败: %w", err)
		}
		canManage, err := Service.Permission.CanManageProfile(ctx, scope, profile)
		if err != nil {
			return nil, err
		}
		canManageFeedback, err := Service.Permission.CanManageFeedback(ctx, scope, profile)
		if err != nil {
			return nil, err
		}
		var pendingDeletion int64
		if err := global.GVA_DB.WithContext(ctx).Model(&annotationModel.DeletionRequest{}).
			Where("tenant_id = ? AND profile_id = ? AND status = ?", scope.TenantID, profile.ID, annotationModel.DeletionRequestStatusPending).
			Count(&pendingDeletion).Error; err != nil {
			return nil, fmt.Errorf("查询删除审核状态失败: %w", err)
		}
		items = append(items, annotationResponse.WorkspaceAgent{
			ProfileID: profile.ID, ManagedAgentUUID: profile.ManagedAgentUUID,
			Name: valueOrEmpty(managed.Name), Description: valueOrEmpty(managed.Description), Avatar: valueOrEmpty(managed.Avatar),
			StableVersionID: profile.StableVersionID, StableVersionNo: stableVersionNo,
			CreatedBy: profile.CreatedBy, CreatorName: creatorName, CanManage: canManage,
			CanManageFeedback: canManageFeedback, PendingDeletion: pendingDeletion > 0, DisabledAt: profile.DisabledAt,
		})
	}
	return items, nil
}

// ListSessions returns only conversations owned by the current user for one
// profile, with the immutable prompt version shown in the second-level menu.
func (s *WorkspaceService) ListSessions(ctx context.Context, scope RequestScope, profileID uint) ([]annotationResponse.WorkspaceSession, error) {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, profileID)
	if err != nil {
		return nil, err
	}
	canUse, err := Service.Permission.CanUseProfile(ctx, scope, *profile)
	if err != nil {
		return nil, err
	}
	if !canUse {
		return nil, fmt.Errorf("无权使用该批注式智能体")
	}
	items := make([]annotationResponse.WorkspaceSession, 0)
	err = global.GVA_DB.WithContext(ctx).Table("annotation_agent_session_bindings AS bindings").
		Select(`sessions.session_id, COALESCE(sessions.title, '') AS title,
			bindings.version_id, versions.version_no, bindings.visibility_scope,
			sessions.is_pinned, sessions.created_at, sessions.updated_at`).
		Joins("JOIN agent_sessions AS sessions ON sessions.session_id = bindings.session_id AND sessions.deleted_at IS NULL").
		Joins("JOIN annotation_agent_prompt_versions AS versions ON versions.id = bindings.version_id AND versions.deleted_at IS NULL").
		Where("bindings.tenant_id = ? AND bindings.profile_id = ? AND bindings.user_id = ? AND bindings.agent_uuid = ?",
			scope.TenantID, profile.ID, scope.UserID, profile.ManagedAgentUUID).
		Where("sessions.tenant_id = ? AND sessions.created_by = ? AND sessions.is_anonymous = ?", scope.TenantID, scope.UserID, false).
		Order("sessions.is_pinned DESC, sessions.updated_at DESC").Scan(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询智能体会话列表失败: %w", err)
	}
	for index := range items {
		if strings.TrimSpace(items[index].Title) == "" {
			items[index].Title = "新对话"
		}
		if items[index].VisibilityScope == "" {
			items[index].VisibilityScope = annotationModel.SessionVisibilityPrivate
		}
	}
	return items, nil
}

// GetPublishedSession opens one conversation only when its owner explicitly
// shared it with current members of the same annotation agent.
func (s *WorkspaceService) GetPublishedSession(ctx context.Context, scope RequestScope, sessionIDText string) (*annotationResponse.PublishedSession, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(sessionIDText))
	if err != nil {
		return nil, fmt.Errorf("sessionID非法: %w", err)
	}
	var binding annotationModel.SessionBinding
	if err := global.GVA_DB.WithContext(ctx).Where(
		"session_id = ? AND tenant_id = ? AND visibility_scope = ?",
		sessionID, scope.TenantID, annotationModel.SessionVisibilityAgentMembers,
	).First(&binding).Error; err != nil {
		return nil, fmt.Errorf("会话未公开或不存在: %w", err)
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, binding.ProfileID)
	if err != nil {
		return nil, err
	}
	canUse, err := Service.Permission.CanUseProfile(ctx, scope, *profile)
	if err != nil {
		return nil, err
	}
	if !canUse {
		return nil, fmt.Errorf("你已不在该智能体的可见范围内")
	}
	var session agentModel.AgentSession
	if err := global.GVA_DB.WithContext(ctx).Where(
		"session_id = ? AND tenant_id = ? AND agent_uuid = ? AND is_anonymous = ?",
		sessionID, scope.TenantID, profile.ManagedAgentUUID, false,
	).First(&session).Error; err != nil {
		return nil, fmt.Errorf("读取公开会话失败: %w", err)
	}
	var version annotationModel.PromptVersion
	if err := global.GVA_DB.WithContext(ctx).Select("id", "version_no").Where(
		"id = ? AND tenant_id = ? AND profile_id = ?", binding.VersionID, scope.TenantID, profile.ID,
	).First(&version).Error; err != nil {
		return nil, fmt.Errorf("读取会话提示词版本失败: %w", err)
	}
	ownerName := ""
	if session.CreatedBy != nil {
		if err := global.GVA_DB.WithContext(ctx).Table("sys_users").
			Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", *session.CreatedBy, scope.TenantID).
			Select("COALESCE(NULLIF(nick_name, ''), username)").Scan(&ownerName).Error; err != nil {
			return nil, fmt.Errorf("查询会话创建人失败: %w", err)
		}
	}
	messages := make([]agentModel.AgentMessage, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Select("message_id", "session_id", "role", "content", "created_at").
		Where("session_id = ? AND role IN ?", sessionID, []schema.RoleType{schema.User, schema.Assistant}).
		Order("created_at ASC, message_id ASC").Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("读取公开会话消息失败: %w", err)
	}
	visible := make([]annotationResponse.ExportConversationMessage, 0, len(messages))
	for _, message := range messages {
		visible = append(visible, annotationResponse.ExportConversationMessage{
			SessionID: sessionID, MessageID: message.MessageID, Role: string(message.Role),
			Content: visibleMessageText(message), CreatedAt: message.CreatedAt,
		})
	}
	title := "新对话"
	if session.Title != nil && strings.TrimSpace(*session.Title) != "" {
		title = *session.Title
	}
	return &annotationResponse.PublishedSession{
		SessionID: sessionID, ProfileID: profile.ID, VersionID: version.ID, VersionNo: version.VersionNo,
		Title: title, OwnerName: ownerName, Messages: visible,
	}, nil
}
