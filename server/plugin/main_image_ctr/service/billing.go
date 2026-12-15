package service

import (
	"context"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	analysisTransactionType   = "main_image_ctr:analysis"
	generationTransactionType = "main_image_ctr:generation"
)

// chargeAnalysisTask 结算诊断积分。
// 扣费失败的 billing_failed 状态必须在事务提交之后单独落库:
// 若在事务内更新后 return error,整个事务回滚,状态更新丢失,任务会永久卡在 processing。
func chargeAnalysisTask(ctx context.Context, id uint) error {
	var billingErr error
	txErr := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("锁定诊断计费任务失败: %w", err)
		}
		if task.BillingStatus == model.BillingCharged {
			return markTaskCharged(tx, &task)
		}
		orderID := fmt.Sprintf("main-image-ctr-analysis-%d", task.ID)
		charged, err := hasPointTransaction(tx, *task.OrgID, orderID)
		if err != nil {
			return err
		}
		if !charged {
			err = orgService.PointTransactionService.DeductPoints(ctx, orgRequest.PointsRequest{
				OrgNodeId: *task.OrgID, Points: task.AnalysisPoints,
				TransactionType: analysisTransactionType, Remarks: fmt.Sprintf("主图 CTR 诊断 %d 张", task.ImageCount),
				OperatorID: task.OwnerID, OperatorType: "user", Source: "主图 CTR 诊断",
				RelatedOrderId: orderID, ModelName: task.ModelName, Quantity: float64(task.ImageCount), Unit: "image",
			})
			if err != nil {
				billingErr = err
				return nil // 提交事务,失败状态在事务外落库
			}
		}
		return markTaskCharged(tx, &task)
	})
	if txErr != nil {
		return txErr
	}
	if billingErr != nil {
		if err := global.GVA_DB.Model(&model.Task{}).Where("id = ?", id).Updates(map[string]any{
			"status": model.StatusBillingFailed, "billing_status": model.BillingFailed,
			"error_message": trimText("诊断已完成，积分扣除失败: "+safeError(billingErr), 900),
		}).Error; err != nil {
			global.GVA_LOG.Error("记录诊断计费失败状态失败", zap.Error(err), zap.Uint("taskId", id))
		}
		return fmt.Errorf("诊断积分扣除失败: %w", billingErr)
	}
	return nil
}

// chargeGeneration 结算生图积分,失败状态同样在事务提交后落库。
func chargeGeneration(ctx context.Context, id uint) error {
	var billingErr error
	txErr := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var generation model.Generation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&generation).Error; err != nil {
			return fmt.Errorf("锁定生图计费任务失败: %w", err)
		}
		if generation.BillingStatus == model.BillingCharged {
			return markGenerationCharged(tx, &generation)
		}
		if generation.GeneratedAssetID == nil {
			return fmt.Errorf("生图结果尚未保存，不能计费")
		}
		orderID := fmt.Sprintf("main-image-ctr-generation-%d", generation.ID)
		charged, err := hasPointTransaction(tx, *generation.OrgID, orderID)
		if err != nil {
			return err
		}
		if !charged {
			err = orgService.PointTransactionService.DeductPoints(ctx, orgRequest.PointsRequest{
				OrgNodeId: *generation.OrgID, Points: generation.Points,
				TransactionType: generationTransactionType, Remarks: "主图 CTR 优化生图",
				OperatorID: generation.OwnerID, OperatorType: "user", Source: "主图 CTR 诊断",
				RelatedOrderId: orderID, ModelName: generation.ModelName, Quantity: 1, Unit: "image",
			})
			if err != nil {
				billingErr = err
				return nil
			}
		}
		return markGenerationCharged(tx, &generation)
	})
	if txErr != nil {
		return txErr
	}
	if billingErr != nil {
		if err := global.GVA_DB.Model(&model.Generation{}).Where("id = ?", id).Updates(map[string]any{
			"status": model.StatusBillingFailed, "billing_status": model.BillingFailed,
			"error_message": trimText("图片已生成，积分扣除失败: "+safeError(billingErr), 900),
		}).Error; err != nil {
			global.GVA_LOG.Error("记录生图计费失败状态失败", zap.Error(err), zap.Uint("generationId", id))
		}
		return fmt.Errorf("生图积分扣除失败: %w", billingErr)
	}
	return nil
}

func hasPointTransaction(tx *gorm.DB, orgID uint, orderID string) (bool, error) {
	var count int64
	if err := tx.Model(&orgModel.PointTransaction{}).
		Where("org_node_id = ? AND related_order_id = ?", orgID, orderID).Count(&count).Error; err != nil {
		return false, fmt.Errorf("查询积分幂等流水失败: %w", err)
	}
	return count > 0, nil
}

func markTaskCharged(tx *gorm.DB, task *model.Task) error {
	now := time.Now()
	return tx.Model(task).Updates(map[string]any{
		"status": model.StatusSucceeded, "billing_status": model.BillingCharged,
		"error_message": "", "finished_at": &now,
	}).Error
}

func markGenerationCharged(tx *gorm.DB, generation *model.Generation) error {
	now := time.Now()
	return tx.Model(generation).Updates(map[string]any{
		"status": model.StatusSucceeded, "billing_status": model.BillingCharged,
		"error_message": "", "finished_at": &now,
	}).Error
}
