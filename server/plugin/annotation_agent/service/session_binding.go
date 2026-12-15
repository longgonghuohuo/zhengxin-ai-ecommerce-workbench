package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RuntimePromptInput is the trusted identity/session context received from the Agent chat path.
type RuntimePromptInput struct {
	SessionID string
	AgentUUID string
	TenantID  uint
	UserID    uint
	OrgID     uint
}

// RuntimePromptResolution is safe for the Agent integration layer.
type RuntimePromptResolution struct {
	Matched   bool
	Prompt    string
	VersionID uint
	VersionNo int
}

// SessionBindingService resolves and immutably binds prompt versions per conversation.
type SessionBindingService struct{}

// GetSessionContext exposes only the annotation capability flag and bound
// version identity. The prompt body deliberately never crosses this boundary.
func (s *SessionBindingService) GetSessionContext(ctx context.Context, scope RequestScope, sessionIDText string) (*annotationResponse.SessionContext, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(sessionIDText))
	if err != nil {
		return nil, fmt.Errorf("sessionID非法: %w", err)
	}
	db := global.GVA_DB.WithContext(ctx)
	var session agentModel.AgentSession
	if err := db.Where(
		"session_id = ? AND tenant_id = ? AND org_id = ? AND created_by = ? AND is_anonymous = ?",
		sessionID, scope.TenantID, scope.OrgID, scope.UserID, false,
	).First(&session).Error; err != nil {
		return nil, fmt.Errorf("会话不存在或无权查看: %w", err)
	}
	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return &annotationResponse.SessionContext{Enabled: false, SessionID: sessionID}, nil
	}
	var profile annotationModel.Profile
	if err := db.Where(
		"tenant_id = ? AND managed_agent_uuid = ? AND disabled_at IS NULL",
		scope.TenantID, *session.AgentUUID,
	).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &annotationResponse.SessionContext{Enabled: false, SessionID: sessionID}, nil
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
	var version annotationModel.PromptVersion
	if err := db.Select("id", "version_no").Where(
		"id = ? AND tenant_id = ? AND profile_id = ?", binding.VersionID, scope.TenantID, profile.ID,
	).First(&version).Error; err != nil {
		return nil, fmt.Errorf("查询会话提示词版本失败: %w", err)
	}
	visibilityScope := binding.VisibilityScope
	if visibilityScope == "" {
		visibilityScope = annotationModel.SessionVisibilityPrivate
	}
	canEditPrompt, err := Service.Permission.CanManageProfile(ctx, scope, profile)
	if err != nil {
		return nil, err
	}
	return &annotationResponse.SessionContext{
		Enabled: true, ProfileID: profile.ID, ManagedAgentUUID: profile.ManagedAgentUUID, SessionID: sessionID,
		VersionID: version.ID, VersionNo: version.VersionNo, VisibilityScope: visibilityScope,
		CanEditVisibility: true, CanEditPrompt: canEditPrompt,
	}, nil
}

// UpdateVisibility changes only the current user's own conversation. Neither
// profile creators nor administrators may publish on the owner's behalf.
func (s *SessionBindingService) UpdateVisibility(ctx context.Context, scope RequestScope, req annotationRequest.UpdateSessionVisibilityRequest) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(req.SessionID))
	if err != nil {
		return fmt.Errorf("sessionID非法: %w", err)
	}
	visibilityScope := strings.TrimSpace(req.VisibilityScope)
	if visibilityScope != annotationModel.SessionVisibilityPrivate && visibilityScope != annotationModel.SessionVisibilityAgentMembers {
		return fmt.Errorf("会话可见范围只能是仅自己或智能体成员")
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var session agentModel.AgentSession
		if err := tx.Where(
			"session_id = ? AND tenant_id = ? AND org_id = ? AND created_by = ? AND is_anonymous = ?",
			sessionID, scope.TenantID, scope.OrgID, scope.UserID, false,
		).First(&session).Error; err != nil {
			return fmt.Errorf("会话不存在或不是你创建的: %w", err)
		}
		result := tx.Model(&annotationModel.SessionBinding{}).
			Where("session_id = ? AND tenant_id = ? AND user_id = ?", sessionID, scope.TenantID, scope.UserID).
			Updates(map[string]interface{}{
				"visibility_scope": visibilityScope, "visibility_updated_at": now, "visibility_updated_by": scope.UserID,
			})
		if result.Error != nil {
			return fmt.Errorf("更新会话可见范围失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("会话尚未绑定提示词版本")
		}
		return nil
	})
}

// ResolveRuntimePrompt returns no match for ordinary agents.
func (s *SessionBindingService) ResolveRuntimePrompt(ctx context.Context, input RuntimePromptInput) (RuntimePromptResolution, error) {
	// 女娲的通用助手允许请求不携带 agentUUID。它不是批注式智能体，
	// 必须保持严格 no-op，不能因为插件启用而影响普通对话。
	if strings.TrimSpace(input.AgentUUID) == "" {
		return RuntimePromptResolution{}, nil
	}
	if global.GVA_DB == nil {
		return RuntimePromptResolution{}, fmt.Errorf("数据库未初始化")
	}
	if input.TenantID == 0 || input.UserID == 0 || input.OrgID == 0 {
		return RuntimePromptResolution{}, fmt.Errorf("企业会话身份不完整")
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(input.SessionID))
	if err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("sessionID非法: %w", err)
	}
	agentUUID, err := uuid.Parse(strings.TrimSpace(input.AgentUUID))
	if err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("agentUUID非法: %w", err)
	}

	db := global.GVA_DB.WithContext(ctx)
	var profile annotationModel.Profile
	err = db.Where("tenant_id = ? AND managed_agent_uuid = ? AND disabled_at IS NULL", input.TenantID, agentUUID).
		First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return RuntimePromptResolution{}, nil
	}
	if err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("查询批注式智能体配置失败: %w", err)
	}

	var session agentModel.AgentSession
	err = db.Where(
		"session_id = ? AND tenant_id = ? AND created_by = ? AND org_id = ? AND agent_uuid = ? AND is_anonymous = ?",
		sessionID, input.TenantID, input.UserID, input.OrgID, agentUUID, false,
	).First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return RuntimePromptResolution{}, fmt.Errorf("批注式智能体会话不存在或身份不匹配")
	}
	if err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("校验批注式智能体会话失败: %w", err)
	}

	var binding annotationModel.SessionBinding
	err = db.Where("session_id = ?", sessionID).First(&binding).Error
	if err == nil {
		return s.resolutionForBinding(db, profile, binding, input)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return RuntimePromptResolution{}, fmt.Errorf("查询会话提示词绑定失败: %w", err)
	}

	versionID, err := s.selectVersionID(db, profile, input.UserID)
	if err != nil {
		return RuntimePromptResolution{}, err
	}
	binding = annotationModel.SessionBinding{
		SessionID:       sessionID,
		TenantID:        input.TenantID,
		ProfileID:       profile.ID,
		VersionID:       versionID,
		UserID:          input.UserID,
		AgentUUID:       agentUUID,
		BoundAt:         time.Now(),
		VisibilityScope: annotationModel.SessionVisibilityPrivate,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&binding).Error; err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("创建会话提示词绑定失败: %w", err)
	}
	if err := db.Where("session_id = ?", sessionID).First(&binding).Error; err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("回读会话提示词绑定失败: %w", err)
	}
	return s.resolutionForBinding(db, profile, binding, input)
}

func (s *SessionBindingService) selectVersionID(db *gorm.DB, profile annotationModel.Profile, userID uint) (uint, error) {
	if profile.GrayVersionID != nil && *profile.GrayVersionID > 0 {
		var assignment annotationModel.GrayAssignment
		err := db.Where(
			"tenant_id = ? AND profile_id = ? AND version_id = ? AND user_id = ?",
			profile.TenantID, profile.ID, *profile.GrayVersionID, userID,
		).First(&assignment).Error
		if err == nil {
			return assignment.VersionID, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("查询灰度员工分配失败: %w", err)
		}
	}
	if profile.StableVersionID == nil || *profile.StableVersionID == 0 {
		return 0, fmt.Errorf("批注式智能体当前没有正式提示词版本")
	}
	return *profile.StableVersionID, nil
}

func (s *SessionBindingService) resolutionForBinding(db *gorm.DB, profile annotationModel.Profile, binding annotationModel.SessionBinding, input RuntimePromptInput) (RuntimePromptResolution, error) {
	if binding.TenantID != input.TenantID || binding.ProfileID != profile.ID || binding.UserID != input.UserID || binding.AgentUUID.String() != input.AgentUUID {
		return RuntimePromptResolution{}, fmt.Errorf("会话提示词绑定归属不匹配")
	}
	var version annotationModel.PromptVersion
	if err := db.Where(
		"id = ? AND tenant_id = ? AND profile_id = ?",
		binding.VersionID, input.TenantID, profile.ID,
	).First(&version).Error; err != nil {
		return RuntimePromptResolution{}, fmt.Errorf("读取会话提示词版本失败: %w", err)
	}
	if PromptVersionContentEditable(version.Status) {
		return RuntimePromptResolution{}, fmt.Errorf("会话不能绑定仍可编辑的草稿版本")
	}
	if strings.TrimSpace(version.PromptContent) == "" {
		return RuntimePromptResolution{}, fmt.Errorf("会话提示词版本正文为空")
	}
	return RuntimePromptResolution{
		Matched: true, Prompt: version.PromptContent, VersionID: version.ID, VersionNo: version.VersionNo,
	}, nil
}
