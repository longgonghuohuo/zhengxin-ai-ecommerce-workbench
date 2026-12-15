package service

import (
	"context"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func isStructuredMode(mode string) bool {
	return mode == model.ModeModule || mode == model.ModeProductSet
}

// Every image call is paid. A refunded/uncertain attempt must not silently
// create another provider call; explicit retries receive a new queue version.
func generationMaxRetries(_ string) int { return 0 }

// Settling a failed/uncertain structured batch never re-arms any failed slot.
// Only an explicit retry operation may turn a chosen failed row back to queued.
func settleStructuredFailure(ctx context.Context, taskID uint, cause error) error {
	now := time.Now()
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, taskID).Error; err != nil {
			return fmt.Errorf("锁定详情编排父任务失败: %w", err)
		}
		if err := tx.Model(&model.Result{}).Where("task_id = ? AND status IN ?", taskID, []string{model.StatusQueued, model.StatusProcessing}).
			Updates(map[string]any{"status": model.StatusFailed, "error_message": safeError(cause), "finished_at": now}).Error; err != nil {
			return fmt.Errorf("停止未完成的详情编排槽位失败: %w", err)
		}
		var succeeded int64
		if err := tx.Model(&model.Result{}).Where("task_id = ? AND status = ?", taskID, model.StatusSucceeded).Count(&succeeded).Error; err != nil {
			return err
		}
		var total int64
		if err := tx.Model(&model.Result{}).Where("task_id = ?", taskID).Count(&total).Error; err != nil {
			return err
		}
		status, message := model.StatusFailed, safeError(cause)
		// The last image and charge may have committed after the worker deadline.
		// Reconcile from durable children instead of downgrading a complete task.
		if expected := expectedResultCount(&task); expected > 0 && total == int64(expected) && succeeded == total {
			status, message = model.StatusSucceeded, ""
		}
		if err := tx.Model(&task).
			Updates(map[string]any{"status": status, "result_count": succeeded, "error_message": message, "finished_at": now}).Error; err != nil {
			return fmt.Errorf("保存详情编排任务终态失败: %w", err)
		}
		return nil
	})
}
