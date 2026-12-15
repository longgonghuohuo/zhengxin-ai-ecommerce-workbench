package service

import (
	"context"
	"encoding/json"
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
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const managedAgentPlaceholderPrompt = "此智能体的系统提示词由批注式智能体插件按会话版本安全注入。若运行时未完成版本绑定，必须中止回答。"

// ProfileService creates and manages the tenant's dedicated annotation agent.
type ProfileService struct{}

// CreateProfileInput contains an already-authorized source agent snapshot.
type CreateProfileInput struct {
	Scope           RequestScope
	Source          *agentModel.Agent
	Name            string
	Description     string
	PromptContent   string
	VisibilityScope string
	OrgNodeID       uint
	UserIDs         []uint
}

// CreateProfile copies the source configuration without modifying the source agent.
func (s *ProfileService) CreateProfile(ctx context.Context, input CreateProfileInput) (*annotationModel.Profile, *annotationModel.PromptVersion, error) {
	if err := input.Scope.Validate(); err != nil {
		return nil, nil, err
	}
	if input.Source == nil || input.Source.UUID == uuid.Nil {
		return nil, nil, fmt.Errorf("来源智能体不能为空")
	}
	if input.Source.LlmID == nil || *input.Source.LlmID == 0 {
		return nil, nil, fmt.Errorf("来源智能体没有可用模型")
	}
	name := strings.TrimSpace(input.Name)
	prompt := strings.TrimSpace(input.PromptContent)
	if name == "" || prompt == "" {
		return nil, nil, fmt.Errorf("智能体名称和提示词不能为空")
	}
	if input.OrgNodeID == 0 || !containsUint(input.Scope.AccessibleOrgIDs, input.OrgNodeID) {
		return nil, nil, fmt.Errorf("无权在该组织创建批注式智能体")
	}
	visibilityScope := strings.TrimSpace(input.VisibilityScope)
	if visibilityScope == "" {
		visibilityScope = annotationRequest.ProfileVisibilityAll
	}
	if visibilityScope != annotationRequest.ProfileVisibilityAll && visibilityScope != annotationRequest.ProfileVisibilitySelected {
		return nil, nil, fmt.Errorf("可见范围只能是全员或指定成员")
	}
	userIDs := uniqueUintValues(input.UserIDs)
	if visibilityScope == annotationRequest.ProfileVisibilitySelected && len(userIDs) == 0 {
		return nil, nil, fmt.Errorf("指定成员时至少勾选一名员工")
	}

	now := time.Now()
	managedUUID := uuid.New()
	description := strings.TrimSpace(input.Description)
	placeholder := managedAgentPlaceholderPrompt
	status := 1
	enableUI := input.Source.EnableUI
	enableSandbox := input.Source.EnableSandbox
	enableBrowser := input.Source.EnableBrowser
	managedAgent := agentModel.Agent{
		UUID: managedUUID, Name: &name, Description: &description, Avatar: input.Source.Avatar,
		SystemPrompt: &placeholder, Capability: input.Source.Capability, OpeningRemark: input.Source.OpeningRemark,
		Status: &status, LlmID: input.Source.LlmID, ImageGenLLMID: input.Source.ImageGenLLMID,
		ContextConfig: append(datatypes.JSON(nil), input.Source.ContextConfig...),
		SkillNames:    append([]string(nil), input.Source.SkillNames...), WorkflowIDs: append([]uint(nil), input.Source.WorkflowIDs...),
		SubAgentUUIDs: append([]string(nil), input.Source.SubAgentUUIDs...), Variables: append([]agentModel.AgentVariable(nil), input.Source.Variables...),
		EnableUI: enableUI, EnableSandbox: enableSandbox, EnableBrowser: enableBrowser,
		OrgID: &input.OrgNodeID, CreatedBy: input.Scope.UserID, UpdatedBy: input.Scope.UserID,
		VisibilityScope: "organization", IsPublic: false, ShowInWorkbench: true,
	}
	profile := annotationModel.Profile{
		TenantID: input.Scope.TenantID, OrgID: input.OrgNodeID, ManagedAgentUUID: managedUUID,
		SourceAgentUUID: input.Source.UUID, CreatedBy: input.Scope.UserID, UpdatedBy: input.Scope.UserID,
		ActivatedAt: now,
	}
	version := annotationModel.PromptVersion{
		TenantID: input.Scope.TenantID, VersionNo: 1, PromptContent: prompt,
		Status: annotationModel.PromptVersionStatusStable, ChangeReason: "从来源智能体导入 v1",
		CreatedBy: input.Scope.UserID, UpdatedBy: input.Scope.UserID, FrozenAt: &now, PublishedAt: &now,
	}

	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if visibilityScope == annotationRequest.ProfileVisibilitySelected {
			var memberCount int64
			if err := tx.Table("org_organizational_user").
				Where("org_id = ? AND user_id IN ?", input.OrgNodeID, userIDs).
				Distinct("user_id").Count(&memberCount).Error; err != nil {
				return fmt.Errorf("校验智能体可见成员失败: %w", err)
			}
			if int(memberCount) != len(userIDs) {
				return fmt.Errorf("勾选名单中存在不属于该组织的员工")
			}
		}
		if err := tx.Create(&managedAgent).Error; err != nil {
			return fmt.Errorf("创建托管智能体失败: %w", err)
		}
		if input.Source.KBs != nil && len(*input.Source.KBs) > 0 {
			if err := tx.Model(&managedAgent).Association("KBs").Replace(*input.Source.KBs); err != nil {
				return fmt.Errorf("复制知识库关联失败: %w", err)
			}
		}
		if input.Source.McpServers != nil && len(*input.Source.McpServers) > 0 {
			if err := tx.Model(&managedAgent).Association("McpServers").Replace(*input.Source.McpServers); err != nil {
				return fmt.Errorf("复制MCP关联失败: %w", err)
			}
		}
		if input.Source.Tags != nil && len(*input.Source.Tags) > 0 {
			if err := tx.Model(&managedAgent).Association("Tags").Replace(*input.Source.Tags); err != nil {
				return fmt.Errorf("复制标签关联失败: %w", err)
			}
		}
		if err := tx.Create(&profile).Error; err != nil {
			return fmt.Errorf("创建批注式智能体配置失败: %w", err)
		}
		version.ProfileID = profile.ID
		if err := tx.Create(&version).Error; err != nil {
			return fmt.Errorf("创建v1提示词版本失败: %w", err)
		}
		if err := tx.Model(&annotationModel.Profile{}).
			Where("id = ? AND tenant_id = ?", profile.ID, input.Scope.TenantID).
			Updates(map[string]interface{}{"stable_version_id": version.ID, "updated_by": input.Scope.UserID}).Error; err != nil {
			return fmt.Errorf("设置正式提示词版本失败: %w", err)
		}
		profile.StableVersionID = &version.ID
		if err := tx.Create(&agentModel.AgentOrgGrant{
			OrgID: input.OrgNodeID, AgentUUID: managedUUID, CreatedBy: input.Scope.UserID,
		}).Error; err != nil {
			return fmt.Errorf("分配批注式智能体到创建组织失败: %w", err)
		}
		if visibilityScope == annotationRequest.ProfileVisibilitySelected {
			for _, userID := range userIDs {
				if err := tx.Create(&agentModel.AgentMemberGrant{
					OrgNodeID: input.OrgNodeID, UserID: userID, AgentUUID: managedUUID, CreatedBy: input.Scope.UserID,
				}).Error; err != nil {
					return fmt.Errorf("设置智能体成员使用权失败: %w", err)
				}
			}
		}
		scopeJSON, err := json.Marshal(map[string]interface{}{"sourceAgentUUID": input.Source.UUID.String()})
		if err != nil {
			return fmt.Errorf("序列化创建事件失败: %w", err)
		}
		if err := tx.Create(&annotationModel.VersionEvent{
			TenantID: input.Scope.TenantID, ProfileID: profile.ID, VersionID: version.ID,
			Action: annotationModel.PromptVersionActionPublish, Reason: version.ChangeReason,
			OperatorID: input.Scope.UserID, ToVersionID: &version.ID, ScopeSnapshot: scopeJSON,
		}).Error; err != nil {
			return fmt.Errorf("记录v1发布事件失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &profile, &version, nil
}

func (s *ProfileService) GetSummary(ctx context.Context, scope RequestScope, profileID uint) (*annotationResponse.ProfileSummary, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, profileID)
	if err != nil {
		return nil, err
	}
	canUse, err := Service.Permission.CanUseProfile(ctx, scope, *profile)
	if err != nil {
		return nil, err
	}
	if !canUse {
		return nil, fmt.Errorf("无权查看该批注式智能体")
	}
	canManage, err := Service.Permission.CanManageProfile(ctx, scope, *profile)
	if err != nil {
		return nil, err
	}
	canManageFeedback, err := Service.Permission.CanManageFeedback(ctx, scope, *profile)
	if err != nil {
		return nil, err
	}
	var managed agentModel.Agent
	if err := global.GVA_DB.WithContext(ctx).Select("name", "description", "avatar").
		Where("uuid = ?", profile.ManagedAgentUUID).First(&managed).Error; err != nil {
		return nil, fmt.Errorf("查询托管智能体失败: %w", err)
	}
	return &annotationResponse.ProfileSummary{
		ID: profile.ID, ManagedAgentUUID: profile.ManagedAgentUUID, SourceAgentUUID: profile.SourceAgentUUID,
		StableVersionID: profile.StableVersionID, GrayVersionID: profile.GrayVersionID,
		Name: valueOrEmpty(managed.Name), Description: valueOrEmpty(managed.Description), Avatar: valueOrEmpty(managed.Avatar),
		ActivatedAt: profile.ActivatedAt, DisabledAt: profile.DisabledAt, IsMaintainer: canManage,
		CanManage: canManage, CanManageFeedback: canManageFeedback, CreatedBy: profile.CreatedBy,
	}, nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// GetEntryContext is the compatibility entry used by older clients. In the
// multi-agent workspace it selects the first profile the caller can currently
// use; new clients should call ListAgents instead.
func (s *ProfileService) GetEntryContext(ctx context.Context, scope RequestScope) (*annotationResponse.EntryContext, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	result := &annotationResponse.EntryContext{CanManage: scope.IsSuperAdmin || scope.CanManageProfile}
	profiles := make([]annotationModel.Profile, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("tenant_id = ? AND disabled_at IS NULL", scope.TenantID).
		Order("updated_at DESC, id DESC").Find(&profiles).Error; err != nil {
		return nil, fmt.Errorf("查询批注式智能体入口失败: %w", err)
	}
	if len(profiles) == 0 {
		return result, nil
	}
	result.Configured = true
	for _, profile := range profiles {
		canUse, err := Service.Permission.CanUseProfile(ctx, scope, profile)
		if err != nil {
			return nil, err
		}
		if canUse {
			result.Authorized = true
			managedUUID := profile.ManagedAgentUUID
			result.ManagedAgentUUID = &managedUUID
			return result, nil
		}
	}
	return result, nil
}

func (s *ProfileService) ListMaintainers(ctx context.Context, scope RequestScope, profileID uint) ([]annotationResponse.MaintainerItem, error) {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, profileID)
	if err != nil {
		return nil, err
	}
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if !scope.CanManageProfile && !scope.IsSuperAdmin {
		return nil, fmt.Errorf("仅企业管理员可查看提示词维护者名单")
	}
	items := make([]annotationResponse.MaintainerItem, 0)
	err = global.GVA_DB.WithContext(ctx).Model(&annotationModel.Maintainer{}).
		Select("annotation_agent_maintainers.user_id, sys_users.nick_name AS nickname, sys_users.username").
		Joins("LEFT JOIN sys_users ON sys_users.id = annotation_agent_maintainers.user_id AND sys_users.tenant_id = annotation_agent_maintainers.tenant_id AND sys_users.deleted_at IS NULL").
		Where("annotation_agent_maintainers.profile_id = ? AND annotation_agent_maintainers.tenant_id = ?", profile.ID, scope.TenantID).
		Order("annotation_agent_maintainers.created_at ASC").Scan(&items).Error
	if err != nil {
		return nil, fmt.Errorf("查询提示词维护者失败: %w", err)
	}
	return items, nil
}

func (s *ProfileService) SetMaintainers(ctx context.Context, scope RequestScope, profileID uint, userIDs []uint) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, profileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	userIDs = uniqueUintValues(userIDs)
	if len(userIDs) == 0 {
		return fmt.Errorf("至少保留一名提示词维护者")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var users int64
		if err := tx.Model(&struct {
			ID uint
		}{}).Table("sys_users AS users").
			Joins("JOIN org_organizational_user AS memberships ON memberships.user_id = users.id AND memberships.authority_id = ?", 8881).
			Where("users.id IN ? AND users.tenant_id = ? AND users.deleted_at IS NULL", userIDs, scope.TenantID).
			Distinct("users.id").Count(&users).Error; err != nil {
			return fmt.Errorf("校验维护者失败: %w", err)
		}
		if int(users) != len(userIDs) {
			return fmt.Errorf("维护者必须是当前企业的团队负责人账号")
		}
		del := tx.Where("profile_id = ? AND tenant_id = ?", profile.ID, scope.TenantID)
		if len(userIDs) > 0 {
			del = del.Where("user_id NOT IN ?", userIDs)
		}
		if err := del.Delete(&annotationModel.Maintainer{}).Error; err != nil {
			return fmt.Errorf("撤销维护者失败: %w", err)
		}
		for _, userID := range userIDs {
			var existing annotationModel.Maintainer
			err := tx.Unscoped().Where("profile_id = ? AND tenant_id = ? AND user_id = ?", profile.ID, scope.TenantID, userID).First(&existing).Error
			if err == nil {
				if existing.DeletedAt.Valid {
					if err := tx.Unscoped().Model(&existing).Updates(map[string]interface{}{"deleted_at": nil, "created_by": scope.UserID}).Error; err != nil {
						return fmt.Errorf("恢复维护者失败: %w", err)
					}
				}
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("查询维护者失败: %w", err)
			}
			if err := tx.Create(&annotationModel.Maintainer{TenantID: scope.TenantID, ProfileID: profile.ID, UserID: userID, CreatedBy: scope.UserID}).Error; err != nil {
				return fmt.Errorf("新增维护者失败: %w", err)
			}
		}
		return nil
	})
}
