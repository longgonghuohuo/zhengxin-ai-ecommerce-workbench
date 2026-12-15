package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	annotationModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DeletionRequestService keeps deletion recoverable and reviewable.
type DeletionRequestService struct{}

func (s *DeletionRequestService) Request(ctx context.Context, scope RequestScope, req annotationRequest.RequestProfileDeletionRequest) (*annotationModel.DeletionRequest, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, fmt.Errorf("请填写删除原因")
	}
	profile, err := Service.Permission.GetProfileByID(ctx, scope.TenantID, req.ProfileID)
	if err != nil {
		return nil, err
	}
	if profile.CreatedBy != scope.UserID {
		return nil, fmt.Errorf("只有智能体创建者可以申请删除")
	}
	if profile.DisabledAt != nil {
		return nil, fmt.Errorf("该智能体已停用")
	}
	item := annotationModel.DeletionRequest{
		TenantID: scope.TenantID, ProfileID: profile.ID, Status: annotationModel.DeletionRequestStatusPending,
		Reason: reason, RequestedBy: scope.UserID,
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked annotationModel.Profile
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"id = ? AND tenant_id = ?", profile.ID, scope.TenantID,
		).First(&locked).Error; err != nil {
			return fmt.Errorf("锁定批注式智能体失败: %w", err)
		}
		if locked.DisabledAt != nil {
			return fmt.Errorf("该智能体已停用")
		}
		var pending int64
		if err := tx.Model(&annotationModel.DeletionRequest{}).
			Where("tenant_id = ? AND profile_id = ? AND status = ?", scope.TenantID, profile.ID, annotationModel.DeletionRequestStatusPending).
			Count(&pending).Error; err != nil {
			return fmt.Errorf("查询待审核删除申请失败: %w", err)
		}
		if pending > 0 {
			return fmt.Errorf("该智能体已有待审核的删除申请")
		}
		if err := tx.Create(&item).Error; err != nil {
			return fmt.Errorf("提交删除申请失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *DeletionRequestService) List(ctx context.Context, scope RequestScope, req annotationRequest.DeletionRequestSearch) ([]annotationResponse.DeletionRequestRecord, int64, error) {
	if err := scope.Validate(); err != nil {
		return nil, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Table("annotation_agent_deletion_requests AS requests").
		Where("requests.deleted_at IS NULL AND requests.tenant_id = ?", scope.TenantID)
	if !scope.IsSuperAdmin {
		db = db.Where("requests.requested_by = ?", scope.UserID)
	}
	if req.ProfileID != nil {
		db = db.Where("requests.profile_id = ?", *req.ProfileID)
	}
	if status := strings.TrimSpace(req.Status); status != "" {
		db = db.Where("requests.status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计删除申请失败: %w", err)
	}
	items := make([]annotationResponse.DeletionRequestRecord, 0)
	err := db.Select(`requests.id, requests.created_at, requests.profile_id,
		COALESCE(agents.name, '') AS profile_name, requests.status, requests.reason,
		requests.requested_by, COALESCE(NULLIF(requesters.nick_name, ''), requesters.username, '') AS requester_name,
		requests.reviewed_by, COALESCE(NULLIF(reviewers.nick_name, ''), reviewers.username, '') AS reviewer_name,
		requests.review_note, requests.reviewed_at`).
		Joins("JOIN annotation_agent_profiles AS profiles ON profiles.id = requests.profile_id AND profiles.tenant_id = requests.tenant_id").
		Joins("LEFT JOIN agents ON agents.uuid = profiles.managed_agent_uuid").
		Joins("LEFT JOIN sys_users AS requesters ON requesters.id = requests.requested_by AND requesters.tenant_id = requests.tenant_id AND requesters.deleted_at IS NULL").
		Joins("LEFT JOIN sys_users AS reviewers ON reviewers.id = requests.reviewed_by AND reviewers.tenant_id = requests.tenant_id AND reviewers.deleted_at IS NULL").
		Order("requests.created_at DESC, requests.id DESC").Scopes(req.Paginate()).Scan(&items).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询删除申请失败: %w", err)
	}
	return items, total, nil
}

func (s *DeletionRequestService) Review(ctx context.Context, scope RequestScope, req annotationRequest.ReviewProfileDeletionRequest) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	if !scope.IsSuperAdmin {
		return fmt.Errorf("仅超级管理员可审核删除申请")
	}
	decision := strings.TrimSpace(req.Decision)
	if decision != annotationRequest.DeletionDecisionApprove && decision != annotationRequest.DeletionDecisionReject {
		return fmt.Errorf("审核结果只能是通过或驳回")
	}
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item annotationModel.DeletionRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"id = ? AND tenant_id = ?", req.RequestID, scope.TenantID,
		).First(&item).Error; err != nil {
			return fmt.Errorf("删除申请不存在: %w", err)
		}
		if item.Status != annotationModel.DeletionRequestStatusPending {
			return fmt.Errorf("该删除申请已处理")
		}
		status := annotationModel.DeletionRequestStatusRejected
		if decision == annotationRequest.DeletionDecisionApprove {
			status = annotationModel.DeletionRequestStatusApproved
		}
		result := tx.Model(&annotationModel.DeletionRequest{}).
			Where("id = ? AND tenant_id = ? AND status = ?", item.ID, scope.TenantID, annotationModel.DeletionRequestStatusPending).
			Updates(map[string]interface{}{
				"status": status, "reviewed_by": scope.UserID, "review_note": strings.TrimSpace(req.ReviewNote), "reviewed_at": now,
			})
		if result.Error != nil {
			return fmt.Errorf("保存删除审核结果失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("该删除申请已被其他管理员处理")
		}
		if decision != annotationRequest.DeletionDecisionApprove {
			return nil
		}
		var profile annotationModel.Profile
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"id = ? AND tenant_id = ?", item.ProfileID, scope.TenantID,
		).First(&profile).Error; err != nil {
			return fmt.Errorf("批注式智能体不存在: %w", err)
		}
		if profile.DisabledAt != nil {
			return nil
		}
		if err := tx.Model(&annotationModel.Profile{}).Where("id = ? AND tenant_id = ?", profile.ID, scope.TenantID).
			Updates(map[string]interface{}{"disabled_at": now, "updated_by": scope.UserID}).Error; err != nil {
			return fmt.Errorf("停用批注式智能体失败: %w", err)
		}
		result = tx.Model(&agentModel.Agent{}).Where("uuid = ?", profile.ManagedAgentUUID).
			Updates(map[string]interface{}{"status": 0, "show_in_workbench": false, "updated_by": scope.UserID})
		if result.Error != nil {
			return fmt.Errorf("停用托管智能体失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return errors.New("托管智能体不存在")
		}
		return nil
	})
}
