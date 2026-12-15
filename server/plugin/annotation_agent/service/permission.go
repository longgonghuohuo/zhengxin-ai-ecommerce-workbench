package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	"gorm.io/gorm"
)

// ErrProfileNotFound lets the read API return an empty setup state without
// hiding real database failures behind the same frontend screen.
var ErrProfileNotFound = errors.New("批注式智能体尚未创建")

// RequestScope is the tenant and organization identity passed down from the API layer.
type RequestScope struct {
	TenantID             uint
	UserID               uint
	OrgID                uint
	AuthorityID          uint
	IsSuperAdmin         bool
	CanManageProfile     bool
	CanManageAnnotations bool
	AccessibleOrgIDs     []uint
}

// Validate rejects legacy or incomplete tenant contexts.
func (s RequestScope) Validate() error {
	if s.TenantID == 0 || s.UserID == 0 || s.OrgID == 0 {
		return fmt.Errorf("企业租户上下文缺失")
	}
	return nil
}

// PermissionService centralizes tenant and maintainer checks.
type PermissionService struct{}

func (s *PermissionService) GetProfile(ctx context.Context, tenantID uint) (*annotationModel.Profile, error) {
	if tenantID == 0 {
		return nil, fmt.Errorf("企业租户上下文缺失")
	}
	var profile annotationModel.Profile
	err := global.GVA_DB.WithContext(ctx).Where("tenant_id = ?", tenantID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProfileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询批注式智能体配置失败: %w", err)
	}
	return &profile, nil
}

// GetProfileByID resolves one profile inside the current tenant boundary.
func (s *PermissionService) GetProfileByID(ctx context.Context, tenantID, profileID uint) (*annotationModel.Profile, error) {
	if tenantID == 0 || profileID == 0 {
		return nil, fmt.Errorf("企业租户或批注式智能体参数缺失")
	}
	var profile annotationModel.Profile
	err := global.GVA_DB.WithContext(ctx).Where("id = ? AND tenant_id = ?", profileID, tenantID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProfileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询批注式智能体配置失败: %w", err)
	}
	return &profile, nil
}

// GetProfileByAgentUUID resolves the profile owning one managed runtime agent.
func (s *PermissionService) GetProfileByAgentUUID(ctx context.Context, tenantID uint, agentUUID uuid.UUID) (*annotationModel.Profile, error) {
	if tenantID == 0 || agentUUID == uuid.Nil {
		return nil, fmt.Errorf("企业租户或智能体参数缺失")
	}
	var profile annotationModel.Profile
	err := global.GVA_DB.WithContext(ctx).
		Where("tenant_id = ? AND managed_agent_uuid = ?", tenantID, agentUUID).
		First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProfileNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("查询批注式智能体配置失败: %w", err)
	}
	return &profile, nil
}

func (s *PermissionService) IsMaintainer(ctx context.Context, profileID, tenantID, userID uint) (bool, error) {
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&annotationModel.Maintainer{}).
		Where("profile_id = ? AND tenant_id = ? AND user_id = ?", profileID, tenantID, userID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("查询提示词维护权限失败: %w", err)
	}
	return count > 0, nil
}

func (s *PermissionService) RequireMaintainer(ctx context.Context, scope RequestScope, profileID uint) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	if scope.IsSuperAdmin {
		return nil
	}
	ok, err := s.IsMaintainer(ctx, profileID, scope.TenantID, scope.UserID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("仅提示词版本维护者可执行此操作")
	}
	return nil
}

// CanManageProfile returns whether the caller can change prompt/access settings.
func (s *PermissionService) CanManageProfile(ctx context.Context, scope RequestScope, profile annotationModel.Profile) (bool, error) {
	if err := scope.Validate(); err != nil {
		return false, err
	}
	if profile.TenantID != scope.TenantID {
		return false, fmt.Errorf("批注式智能体不属于当前企业")
	}
	if profile.CreatedBy == scope.UserID || scope.IsSuperAdmin || scope.CanManageProfile {
		return true, nil
	}
	return s.IsMaintainer(ctx, profile.ID, scope.TenantID, scope.UserID)
}

// RequireProfileManager rejects writes from ordinary members.
func (s *PermissionService) RequireProfileManager(ctx context.Context, scope RequestScope, profile annotationModel.Profile) error {
	ok, err := s.CanManageProfile(ctx, scope, profile)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("仅智能体创建者或企业管理员可执行此操作")
	}
	return nil
}

// CanManageFeedback grants annotation-associated conversation access without
// turning private conversations into a general audit surface.
func (s *PermissionService) CanManageFeedback(ctx context.Context, scope RequestScope, profile annotationModel.Profile) (bool, error) {
	if err := scope.Validate(); err != nil {
		return false, err
	}
	if profile.TenantID != scope.TenantID {
		return false, fmt.Errorf("批注式智能体不属于当前企业")
	}
	if profile.CreatedBy == scope.UserID || scope.IsSuperAdmin || scope.CanManageAnnotations {
		return true, nil
	}
	return s.IsMaintainer(ctx, profile.ID, scope.TenantID, scope.UserID)
}

// CanUseProfile applies the simple all/selected member scope. The creator and
// enterprise managers retain access so the profile cannot lock out its owner.
func (s *PermissionService) CanUseProfile(ctx context.Context, scope RequestScope, profile annotationModel.Profile) (bool, error) {
	if err := scope.Validate(); err != nil {
		return false, err
	}
	if profile.TenantID != scope.TenantID || profile.DisabledAt != nil {
		return false, nil
	}
	if profile.CreatedBy == scope.UserID || scope.IsSuperAdmin || scope.CanManageProfile {
		return true, nil
	}
	db := global.GVA_DB.WithContext(ctx)
	var orgGrantCount int64
	if err := db.Model(&agentModel.AgentOrgGrant{}).
		Where("agent_uuid = ? AND org_id = ?", profile.ManagedAgentUUID, scope.OrgID).
		Count(&orgGrantCount).Error; err != nil {
		return false, fmt.Errorf("查询智能体组织使用权限失败: %w", err)
	}
	if orgGrantCount == 0 {
		return false, nil
	}
	var narrowed int64
	if err := db.Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ?", profile.ManagedAgentUUID, scope.OrgID).
		Count(&narrowed).Error; err != nil {
		return false, fmt.Errorf("查询智能体成员范围失败: %w", err)
	}
	if narrowed == 0 {
		return true, nil
	}
	var mine int64
	if err := db.Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", profile.ManagedAgentUUID, scope.OrgID, scope.UserID).
		Count(&mine).Error; err != nil {
		return false, fmt.Errorf("查询当前员工智能体权限失败: %w", err)
	}
	return mine > 0, nil
}

func uniqueUintValues(values []uint) []uint {
	seen := make(map[uint]struct{}, len(values))
	result := make([]uint, 0, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
