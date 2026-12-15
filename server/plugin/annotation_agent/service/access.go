package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"gorm.io/gorm"
)

// AccessService atomically maintains org assignment and member narrowing for
// the dedicated managed agent.
type AccessService struct{}

func (s *AccessService) SetMembers(ctx context.Context, scope RequestScope, req annotationRequest.SetMemberAccessRequest) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	userIDs := uniqueUintValues(req.UserIDs)
	if req.OrgNodeID == 0 {
		return fmt.Errorf("组织节点不能为空")
	}
	if req.VisibilityScope != annotationRequest.ProfileVisibilityAll && req.VisibilityScope != annotationRequest.ProfileVisibilitySelected {
		return fmt.Errorf("可见范围只能是全员或指定成员")
	}
	if req.VisibilityScope == annotationRequest.ProfileVisibilitySelected && len(userIDs) == 0 {
		return fmt.Errorf("指定成员时至少勾选一名员工")
	}
	// 平台管理员也只能操作当前登录企业的组织范围，避免切换企业时
	// 通过手工 org ID 把托管智能体授权到别的租户。
	if !containsUint(scope.AccessibleOrgIDs, req.OrgNodeID) {
		return fmt.Errorf("无权管理该组织的智能体使用权限")
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := restoreOrCreateOrgGrant(tx, profile.ManagedAgentUUID, req.OrgNodeID, scope.UserID); err != nil {
			return err
		}
		if req.VisibilityScope == annotationRequest.ProfileVisibilityAll {
			if err := tx.Where("agent_uuid = ? AND org_node_id = ?", profile.ManagedAgentUUID, req.OrgNodeID).
				Delete(&agentModel.AgentMemberGrant{}).Error; err != nil {
				return fmt.Errorf("恢复全员使用权失败: %w", err)
			}
			return nil
		}
		var memberCount int64
		if err := tx.Model(&orgModel.OrgOrganizationalUser{}).
			Where("org_id = ? AND user_id IN ?", req.OrgNodeID, userIDs).Distinct("user_id").Count(&memberCount).Error; err != nil {
			return fmt.Errorf("校验组织成员失败: %w", err)
		}
		if int(memberCount) != len(userIDs) {
			return fmt.Errorf("勾选名单中存在不属于该组织的员工")
		}
		if err := tx.Where("agent_uuid = ? AND org_node_id = ? AND user_id NOT IN ?", profile.ManagedAgentUUID, req.OrgNodeID, userIDs).
			Delete(&agentModel.AgentMemberGrant{}).Error; err != nil {
			return fmt.Errorf("收回未勾选员工权限失败: %w", err)
		}
		for _, userID := range userIDs {
			if err := restoreOrCreateMemberGrant(tx, profile.ManagedAgentUUID, req.OrgNodeID, userID, scope.UserID); err != nil {
				return err
			}
		}
		return nil
	})
}

// GetAccess returns the two-state all/selected permission model. In the core
// agent grant model, an active org grant with no member rows means all members.
func (s *AccessService) GetAccess(ctx context.Context, scope RequestScope, req annotationRequest.ProfileAccessRequest) (*annotationResponse.ProfileAccessSummary, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if !containsUint(scope.AccessibleOrgIDs, req.OrgNodeID) {
		return nil, fmt.Errorf("无权查看该组织的智能体使用权限")
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return nil, err
	}
	result := &annotationResponse.ProfileAccessSummary{
		ProfileID: profile.ID, OrgNodeID: req.OrgNodeID, VisibilityScope: annotationRequest.ProfileVisibilityAll, UserIDs: make([]uint, 0),
	}
	if err := global.GVA_DB.WithContext(ctx).Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ?", profile.ManagedAgentUUID, req.OrgNodeID).
		Order("user_id ASC").Pluck("user_id", &result.UserIDs).Error; err != nil {
		return nil, fmt.Errorf("查询智能体成员范围失败: %w", err)
	}
	if len(result.UserIDs) > 0 {
		result.VisibilityScope = annotationRequest.ProfileVisibilitySelected
	}
	return result, nil
}

func restoreOrCreateOrgGrant(tx *gorm.DB, agentUUID uuid.UUID, orgID, operatorID uint) error {
	var existing agentModel.AgentOrgGrant
	err := tx.Unscoped().Where("agent_uuid = ? AND org_id = ?", agentUUID, orgID).First(&existing).Error
	if err == nil {
		if existing.DeletedAt.Valid {
			if err := tx.Unscoped().Model(&existing).Updates(map[string]interface{}{"deleted_at": nil, "created_by": operatorID}).Error; err != nil {
				return fmt.Errorf("恢复组织使用权限失败: %w", err)
			}
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询组织使用权限失败: %w", err)
	}
	grant := agentModel.AgentOrgGrant{AgentUUID: agentUUID, OrgID: orgID, CreatedBy: operatorID}
	if err := tx.Create(&grant).Error; err != nil {
		return fmt.Errorf("分配智能体到组织失败: %w", err)
	}
	return nil
}

func restoreOrCreateMemberGrant(tx *gorm.DB, agentUUID uuid.UUID, orgID, userID, operatorID uint) error {
	var existing agentModel.AgentMemberGrant
	err := tx.Unscoped().Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", agentUUID, orgID, userID).First(&existing).Error
	if err == nil {
		if existing.DeletedAt.Valid {
			if err := tx.Unscoped().Model(&existing).Updates(map[string]interface{}{"deleted_at": nil, "created_by": operatorID}).Error; err != nil {
				return fmt.Errorf("恢复员工使用权限失败: %w", err)
			}
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询员工使用权限失败: %w", err)
	}
	if err := tx.Create(&agentModel.AgentMemberGrant{AgentUUID: agentUUID, OrgNodeID: orgID, UserID: userID, CreatedBy: operatorID}).Error; err != nil {
		return fmt.Errorf("授予员工使用权限失败: %w", err)
	}
	return nil
}
