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
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PromptVersionService manages human-authored prompt drafts and deployments.
type PromptVersionService struct{}

func (s *PromptVersionService) ListVersions(ctx context.Context, scope RequestScope, profileID uint) ([]annotationModel.PromptVersion, error) {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, profileID)
	if err != nil {
		return nil, err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return nil, err
	}
	versions := make([]annotationModel.PromptVersion, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("tenant_id = ? AND profile_id = ?", scope.TenantID, profile.ID).
		Order("version_no DESC").Find(&versions).Error; err != nil {
		return nil, fmt.Errorf("查询提示词版本失败: %w", err)
	}
	return versions, nil
}

func (s *PromptVersionService) CreateDraft(ctx context.Context, scope RequestScope, req annotationRequest.CreatePromptDraftRequest) (*annotationModel.PromptVersion, error) {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.PromptContent)
	if prompt == "" {
		return nil, fmt.Errorf("提示词正文不能为空")
	}
	var created annotationModel.PromptVersion
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.ParentVersionID != nil {
			var parent annotationModel.PromptVersion
			if err := tx.Where("id = ? AND tenant_id = ? AND profile_id = ?", *req.ParentVersionID, scope.TenantID, profile.ID).First(&parent).Error; err != nil {
				return fmt.Errorf("来源提示词版本不存在: %w", err)
			}
		}
		var maxVersion int
		if err := tx.Model(&annotationModel.PromptVersion{}).Where("tenant_id = ? AND profile_id = ?", scope.TenantID, profile.ID).
			Select("COALESCE(MAX(version_no), 0)").Scan(&maxVersion).Error; err != nil {
			return fmt.Errorf("计算下一版本号失败: %w", err)
		}
		created = annotationModel.PromptVersion{
			TenantID: scope.TenantID, ProfileID: profile.ID, VersionNo: maxVersion + 1,
			ParentVersionID: req.ParentVersionID, PromptContent: prompt,
			Status: annotationModel.PromptVersionStatusDraft, ChangeReason: strings.TrimSpace(req.ChangeReason),
			CreatedBy: scope.UserID, UpdatedBy: scope.UserID,
		}
		if err := tx.Create(&created).Error; err != nil {
			return fmt.Errorf("创建提示词草稿失败: %w", err)
		}
		return s.createVersionEvent(tx, scope, profile.ID, created.ID, annotationModel.PromptVersionActionCreate, created.ChangeReason, req.ParentVersionID, &created.ID, nil)
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func (s *PromptVersionService) UpdateDraft(ctx context.Context, scope RequestScope, req annotationRequest.UpdatePromptDraftRequest) (*annotationModel.PromptVersion, error) {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return nil, err
	}
	prompt := strings.TrimSpace(req.PromptContent)
	if prompt == "" {
		return nil, fmt.Errorf("提示词正文不能为空")
	}
	var version annotationModel.PromptVersion
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND profile_id = ?", req.ID, scope.TenantID, profile.ID).First(&version).Error; err != nil {
			return fmt.Errorf("提示词版本不存在: %w", err)
		}
		if !PromptVersionContentEditable(version.Status) {
			return fmt.Errorf("提示词版本已冻结，修改请新建草稿")
		}
		updates := map[string]interface{}{
			"prompt_content": prompt, "change_reason": strings.TrimSpace(req.ChangeReason), "updated_by": scope.UserID,
		}
		result := tx.Model(&annotationModel.PromptVersion{}).
			Where("id = ? AND tenant_id = ? AND profile_id = ? AND status = ?", version.ID, scope.TenantID, profile.ID, annotationModel.PromptVersionStatusDraft).
			Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("更新提示词草稿失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("提示词版本已冻结或无权修改")
		}
		if err := s.createVersionEvent(tx, scope, profile.ID, version.ID, annotationModel.PromptVersionActionUpdateDraft, strings.TrimSpace(req.ChangeReason), &version.ID, &version.ID, nil); err != nil {
			return err
		}
		return tx.Where("id = ?", version.ID).First(&version).Error
	})
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (s *PromptVersionService) StartGray(ctx context.Context, scope RequestScope, req annotationRequest.StartPromptGrayRequest) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	if len(req.Members) == 0 {
		return fmt.Errorf("灰度员工不能为空")
	}
	memberKey := make(map[uint]struct{}, len(req.Members))
	for _, member := range req.Members {
		if member.OrgNodeID == 0 || member.UserID == 0 {
			return fmt.Errorf("灰度员工信息不完整")
		}
		if !containsUint(scope.AccessibleOrgIDs, member.OrgNodeID) {
			return fmt.Errorf("无权把组织 %d 的员工加入灰度", member.OrgNodeID)
		}
		if _, exists := memberKey[member.UserID]; exists {
			return fmt.Errorf("灰度员工重复: userID=%d", member.UserID)
		}
		memberKey[member.UserID] = struct{}{}
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).First(profile).Error; err != nil {
			return fmt.Errorf("锁定批注式智能体配置失败: %w", err)
		}
		if profile.GrayVersionID != nil && *profile.GrayVersionID > 0 {
			return fmt.Errorf("已有提示词版本正在灰度")
		}
		var version annotationModel.PromptVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND profile_id = ?", req.VersionID, scope.TenantID, profile.ID).First(&version).Error; err != nil {
			return fmt.Errorf("提示词草稿不存在: %w", err)
		}
		next, err := NextPromptVersionStatus(version.Status, annotationModel.PromptVersionActionStartGray)
		if err != nil {
			return err
		}
		for _, member := range req.Members {
			allowed, err := canUseProfileInOrg(tx, profile.ManagedAgentUUID, member.OrgNodeID, member.UserID)
			if err != nil {
				return err
			}
			if !allowed {
				return fmt.Errorf("用户 %d 尚未获得批注式智能体使用权限", member.UserID)
			}
			if err := s.upsertGrayAssignment(tx, scope, profile.ID, version.ID, member); err != nil {
				return err
			}
		}
		if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND status = ?", version.ID, annotationModel.PromptVersionStatusDraft).
			Updates(map[string]interface{}{"status": next, "frozen_at": now, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("冻结灰度提示词失败: %w", err)
		}
		if err := tx.Model(&annotationModel.Profile{}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).
			Updates(map[string]interface{}{"gray_version_id": version.ID, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("设置灰度提示词失败: %w", err)
		}
		snapshot := map[string]interface{}{"memberCount": len(req.Members)}
		return s.createVersionEvent(tx, scope, profile.ID, version.ID, annotationModel.PromptVersionActionStartGray, strings.TrimSpace(req.Reason), nil, &version.ID, snapshot)
	})
}

func canUseProfileInOrg(tx *gorm.DB, agentUUID uuid.UUID, orgID, userID uint) (bool, error) {
	var orgGrants int64
	if err := tx.Model(&agentModel.AgentOrgGrant{}).
		Where("agent_uuid = ? AND org_id = ?", agentUUID, orgID).Count(&orgGrants).Error; err != nil {
		return false, fmt.Errorf("校验智能体组织权限失败: %w", err)
	}
	if orgGrants == 0 {
		return false, nil
	}
	var narrowed int64
	if err := tx.Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ?", agentUUID, orgID).Count(&narrowed).Error; err != nil {
		return false, fmt.Errorf("校验智能体成员范围失败: %w", err)
	}
	if narrowed == 0 {
		return true, nil
	}
	var mine int64
	if err := tx.Model(&agentModel.AgentMemberGrant{}).
		Where("agent_uuid = ? AND org_node_id = ? AND user_id = ?", agentUUID, orgID, userID).Count(&mine).Error; err != nil {
		return false, fmt.Errorf("校验灰度员工使用权限失败: %w", err)
	}
	return mine > 0, nil
}

func (s *PromptVersionService) Publish(ctx context.Context, scope RequestScope, req annotationRequest.PromptVersionActionRequest) error {
	return s.finishGray(ctx, scope, req, true)
}

func (s *PromptVersionService) StopGray(ctx context.Context, scope RequestScope, req annotationRequest.PromptVersionActionRequest) error {
	return s.finishGray(ctx, scope, req, false)
}

func (s *PromptVersionService) finishGray(ctx context.Context, scope RequestScope, req annotationRequest.PromptVersionActionRequest, publish bool) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).First(profile).Error; err != nil {
			return fmt.Errorf("锁定批注式智能体配置失败: %w", err)
		}
		if profile.GrayVersionID == nil || *profile.GrayVersionID != req.VersionID {
			return fmt.Errorf("该版本不是当前灰度版本")
		}
		var version annotationModel.PromptVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND profile_id = ?", req.VersionID, scope.TenantID, profile.ID).First(&version).Error; err != nil {
			return fmt.Errorf("灰度提示词版本不存在: %w", err)
		}
		action := annotationModel.PromptVersionActionStopGray
		if publish {
			action = annotationModel.PromptVersionActionPublish
		}
		next, err := NextPromptVersionStatus(version.Status, action)
		if err != nil {
			return err
		}
		updates := map[string]interface{}{"status": next, "updated_by": scope.UserID}
		profileUpdates := map[string]interface{}{"gray_version_id": nil, "updated_by": scope.UserID}
		fromVersionID := profile.StableVersionID
		if publish {
			updates["published_at"] = now
			profileUpdates["stable_version_id"] = version.ID
			if profile.StableVersionID != nil && *profile.StableVersionID > 0 && *profile.StableVersionID != version.ID {
				if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND tenant_id = ? AND profile_id = ?", *profile.StableVersionID, scope.TenantID, profile.ID).
					Updates(map[string]interface{}{"status": annotationModel.PromptVersionStatusRetired, "retired_at": now, "updated_by": scope.UserID}).Error; err != nil {
					return fmt.Errorf("停用原正式提示词失败: %w", err)
				}
			}
		} else {
			updates["retired_at"] = now
			fromVersionID = &version.ID
		}
		if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND status = ?", version.ID, annotationModel.PromptVersionStatusGray).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新灰度提示词状态失败: %w", err)
		}
		if err := tx.Model(&annotationModel.Profile{}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).Updates(profileUpdates).Error; err != nil {
			return fmt.Errorf("更新部署版本指针失败: %w", err)
		}
		if err := tx.Where("profile_id = ? AND tenant_id = ? AND version_id = ?", profile.ID, scope.TenantID, version.ID).Delete(&annotationModel.GrayAssignment{}).Error; err != nil {
			return fmt.Errorf("清理灰度员工失败: %w", err)
		}
		toVersionID := &version.ID
		if !publish {
			toVersionID = profile.StableVersionID
		}
		return s.createVersionEvent(tx, scope, profile.ID, version.ID, action, strings.TrimSpace(req.Reason), fromVersionID, toVersionID, nil)
	})
}

func (s *PromptVersionService) Rollback(ctx context.Context, scope RequestScope, req annotationRequest.PromptVersionActionRequest) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).First(profile).Error; err != nil {
			return fmt.Errorf("锁定批注式智能体配置失败: %w", err)
		}
		var target annotationModel.PromptVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND profile_id = ?", req.VersionID, scope.TenantID, profile.ID).First(&target).Error; err != nil {
			return fmt.Errorf("回滚目标版本不存在: %w", err)
		}
		next, err := NextPromptVersionStatus(target.Status, annotationModel.PromptVersionActionRollback)
		if err != nil {
			return err
		}
		fromVersionID := profile.StableVersionID
		if profile.StableVersionID != nil && *profile.StableVersionID > 0 && *profile.StableVersionID != target.ID {
			if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND tenant_id = ? AND profile_id = ?", *profile.StableVersionID, scope.TenantID, profile.ID).
				Updates(map[string]interface{}{"status": annotationModel.PromptVersionStatusRetired, "retired_at": now, "updated_by": scope.UserID}).Error; err != nil {
				return fmt.Errorf("停用当前正式提示词失败: %w", err)
			}
		}
		if profile.GrayVersionID != nil && *profile.GrayVersionID > 0 {
			if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND tenant_id = ? AND profile_id = ?", *profile.GrayVersionID, scope.TenantID, profile.ID).
				Updates(map[string]interface{}{"status": annotationModel.PromptVersionStatusRetired, "retired_at": now, "updated_by": scope.UserID}).Error; err != nil {
				return fmt.Errorf("停止当前灰度提示词失败: %w", err)
			}
			if err := tx.Where("profile_id = ? AND tenant_id = ?", profile.ID, scope.TenantID).Delete(&annotationModel.GrayAssignment{}).Error; err != nil {
				return fmt.Errorf("清理灰度员工失败: %w", err)
			}
		}
		if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND status = ?", target.ID, annotationModel.PromptVersionStatusRetired).
			Updates(map[string]interface{}{"status": next, "published_at": now, "retired_at": nil, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("恢复历史提示词失败: %w", err)
		}
		if err := tx.Model(&annotationModel.Profile{}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).
			Updates(map[string]interface{}{"stable_version_id": target.ID, "gray_version_id": nil, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("更新回滚版本指针失败: %w", err)
		}
		return s.createVersionEvent(tx, scope, profile.ID, target.ID, annotationModel.PromptVersionActionRollback, strings.TrimSpace(req.Reason), fromVersionID, &target.ID, nil)
	})
}

func (s *PromptVersionService) Retire(ctx context.Context, scope RequestScope, req annotationRequest.PromptVersionActionRequest) error {
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return err
	}
	if err := Service.Permission.RequireProfileManager(ctx, scope, *profile); err != nil {
		return err
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var version annotationModel.PromptVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND tenant_id = ? AND profile_id = ?", req.VersionID, scope.TenantID, profile.ID).First(&version).Error; err != nil {
			return fmt.Errorf("提示词版本不存在: %w", err)
		}
		if version.Status == annotationModel.PromptVersionStatusGray {
			return fmt.Errorf("灰度版本请使用停止灰度")
		}
		if profile.StableVersionID != nil && *profile.StableVersionID == version.ID {
			return fmt.Errorf("当前正式版本不能直接停用，请发布新版或回滚历史版本")
		}
		next, err := NextPromptVersionStatus(version.Status, annotationModel.PromptVersionActionRetire)
		if err != nil {
			return err
		}
		if err := tx.Model(&annotationModel.PromptVersion{}).Where("id = ? AND tenant_id = ? AND profile_id = ? AND status = ?", version.ID, scope.TenantID, profile.ID, version.Status).
			Updates(map[string]interface{}{"status": next, "retired_at": now, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("停用提示词版本失败: %w", err)
		}
		return s.createVersionEvent(tx, scope, profile.ID, version.ID, annotationModel.PromptVersionActionRetire, strings.TrimSpace(req.Reason), &version.ID, nil, nil)
	})
}

func (s *PromptVersionService) upsertGrayAssignment(tx *gorm.DB, scope RequestScope, profileID, versionID uint, member annotationRequest.GrayMember) error {
	var existing annotationModel.GrayAssignment
	err := tx.Unscoped().Where("profile_id = ? AND user_id = ?", profileID, member.UserID).First(&existing).Error
	if err == nil {
		updates := map[string]interface{}{
			"deleted_at": nil, "tenant_id": scope.TenantID, "version_id": versionID,
			"org_node_id": member.OrgNodeID, "created_by": scope.UserID,
		}
		if err := tx.Unscoped().Model(&existing).Updates(updates).Error; err != nil {
			return fmt.Errorf("恢复灰度员工失败: %w", err)
		}
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("查询灰度员工失败: %w", err)
	}
	assignment := annotationModel.GrayAssignment{
		TenantID: scope.TenantID, ProfileID: profileID, VersionID: versionID,
		OrgNodeID: member.OrgNodeID, UserID: member.UserID, CreatedBy: scope.UserID,
	}
	if err := tx.Create(&assignment).Error; err != nil {
		return fmt.Errorf("创建灰度员工失败: %w", err)
	}
	return nil
}

func (s *PromptVersionService) createVersionEvent(tx *gorm.DB, scope RequestScope, profileID, versionID uint, action, reason string, fromVersionID, toVersionID *uint, snapshot map[string]interface{}) error {
	if snapshot == nil {
		snapshot = map[string]interface{}{}
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("序列化版本事件范围失败: %w", err)
	}
	event := annotationModel.VersionEvent{
		TenantID: scope.TenantID, ProfileID: profileID, VersionID: versionID,
		Action: action, Reason: reason, OperatorID: scope.UserID,
		FromVersionID: fromVersionID, ToVersionID: toVersionID, ScopeSnapshot: datatypes.JSON(raw),
	}
	if err := tx.Create(&event).Error; err != nil {
		return fmt.Errorf("记录提示词版本事件失败: %w", err)
	}
	return nil
}
