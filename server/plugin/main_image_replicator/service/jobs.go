package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	PlanTaskType     = "main-image-replicator:plan"
	GenerateTaskType = "main-image-replicator:generate"
	workerQueue      = "default"

	// 外部模型超时后的供应商状态不确定，自动重放可能重复调用或重复扣费。
	externalModelMaxRetry        = 0
	paidGenerationMaxRetry       = 0
	externalRecoveryStaleAfter   = 15 * time.Minute
	generationRecoveryStaleAfter = 20 * time.Minute
)

type asyncPayload struct {
	ID      uint `json:"id"`
	Version int  `json:"version"`
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，main_image_replicator 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(PlanTaskType, Service.Task.HandlePlanTask)
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Task.HandleResultTask)
	return recoverQueuedJobs()
}

func enqueuePlanTask(task *model.Task) error {
	if task == nil || task.ID == 0 || task.OrgID == nil {
		return fmt.Errorf("主图规划任务标识无效")
	}
	return enqueueAsync(PlanTaskType, task.ID, task.QueueVersion, *task.OrgID, externalModelMaxRetry, 8*time.Minute)
}

func enqueueResultTask(result *model.Result, orgID uint) error {
	if result == nil || result.ID == 0 || orgID == 0 {
		return fmt.Errorf("主图结果任务标识无效")
	}
	return enqueueAsync(GenerateTaskType, result.ID, result.QueueVersion, orgID, paidGenerationMaxRetry, 8*time.Minute)
}

func enqueueAsync(taskType string, id uint, version int, orgID uint, maxRetry int, timeout time.Duration) error {
	payload, err := json.Marshal(asyncPayload{ID: id, Version: version})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, id, version)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(taskType, payload), asynq.TaskID(taskID), asynq.Queue(workerQueue),
		asynq.MaxRetry(maxRetry), asynq.Timeout(timeout),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

func recoverQueuedJobs() error {
	errorsFound := make([]error, 0)
	now := time.Now()
	if err := markInterruptedPlanTasks(now); err != nil {
		errorsFound = append(errorsFound, err)
	}
	interruptedTaskIDs, err := markInterruptedResultTasks(now)
	if err != nil {
		errorsFound = append(errorsFound, err)
	}
	for _, taskID := range interruptedTaskIDs {
		if err := refreshTaskState(context.Background(), taskID); err != nil {
			errorsFound = append(errorsFound, fmt.Errorf("汇总中断的付费生成任务 %d 失败: %w", taskID, err))
		}
	}
	planTasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status = ? OR (status = ? AND started_at IS NULL)", model.TaskStatusQueued, model.TaskStatusPlanning).Find(&planTasks).Error; err != nil {
		return fmt.Errorf("恢复主图规划任务查询失败: %w", err)
	}
	for index := range planTasks {
		if err := enqueuePlanTask(&planTasks[index]); err != nil {
			global.GVA_LOG.Error("恢复主图规划任务入队失败", zap.Error(err), zap.Uint("taskId", planTasks[index].ID))
			notifyFailure("主图规划任务恢复失败", fmt.Sprintf("taskId=%d error=%s", planTasks[index].ID, safeError(err)), fmt.Sprintf("main-image-replicator:recover-plan:%d", planTasks[index].ID))
			errorsFound = append(errorsFound, err)
		}
	}
	generatingTasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status = ?", model.TaskStatusGenerating).Find(&generatingTasks).Error; err != nil {
		return fmt.Errorf("恢复主图生成任务查询失败: %w", err)
	}
	for _, task := range generatingTasks {
		if task.OrgID == nil {
			err := fmt.Errorf("任务 %d 缺少组织标识", task.ID)
			global.GVA_LOG.Error("恢复主图结果任务失败", zap.Error(err), zap.Uint("taskId", task.ID))
			errorsFound = append(errorsFound, err)
			continue
		}
		results := make([]model.Result, 0, model.OutputCount)
		if err := global.GVA_DB.Where("task_id = ? AND status = ?", task.ID, model.ResultStatusQueued).Find(&results).Error; err != nil {
			errorsFound = append(errorsFound, fmt.Errorf("查询任务 %d 待恢复结果失败: %w", task.ID, err))
			continue
		}
		for index := range results {
			if err := enqueueResultTask(&results[index], *task.OrgID); err != nil {
				global.GVA_LOG.Error("恢复主图结果任务入队失败", zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("resultId", results[index].ID))
				notifyFailure("主图结果任务恢复失败", fmt.Sprintf("taskId=%d resultId=%d error=%s", task.ID, results[index].ID, safeError(err)), fmt.Sprintf("main-image-replicator:recover-result:%d", results[index].ID))
				errorsFound = append(errorsFound, err)
			}
		}
		if err := refreshTaskState(context.Background(), task.ID); err != nil {
			errorsFound = append(errorsFound, fmt.Errorf("汇总恢复任务 %d 失败: %w", task.ID, err))
		}
	}
	return errors.Join(errorsFound...)
}

func markInterruptedPlanTasks(now time.Time) error {
	cutoff := now.Add(-externalRecoveryStaleAfter)
	message := "服务重启时检测到视觉规划调用被中断，供应商结果不确定；请显式重试该任务"
	taskIDs := make([]uint, 0)
	if err := global.GVA_DB.Model(&model.Task{}).Where("status = ? AND started_at < ?", model.TaskStatusPlanning, cutoff).Pluck("id", &taskIDs).Error; err != nil {
		return fmt.Errorf("查询中断的主图规划任务失败: %w", err)
	}
	if len(taskIDs) == 0 {
		return nil
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Task{}).Where("id IN ?", taskIDs).Updates(map[string]any{
			"status": model.TaskStatusFailed, "error_message": message, "finished_at": &now,
		}).Error; err != nil {
			return fmt.Errorf("标记中断的主图规划任务失败: %w", err)
		}
		if err := tx.Model(&model.Result{}).Where("task_id IN ? AND status = ?", taskIDs, model.ResultStatusQueued).Updates(map[string]any{
			"status": model.ResultStatusFailed, "error_message": message, "finished_at": &now,
		}).Error; err != nil {
			return fmt.Errorf("标记中断规划的结果槽位失败: %w", err)
		}
		return nil
	})
}

func markInterruptedResultTasks(now time.Time) ([]uint, error) {
	cutoff := now.Add(-generationRecoveryStaleAfter)
	taskIDs := make([]uint, 0)
	query := global.GVA_DB.Model(&model.Result{}).Where("status = ? AND started_at < ?", model.ResultStatusProcessing, cutoff)
	if err := query.Distinct("task_id").Pluck("task_id", &taskIDs).Error; err != nil {
		return taskIDs, fmt.Errorf("查询中断的付费生图结果失败: %w", err)
	}
	if len(taskIDs) == 0 {
		return taskIDs, nil
	}
	if err := global.GVA_DB.Model(&model.Result{}).Where("status = ? AND started_at < ?", model.ResultStatusProcessing, cutoff).Updates(map[string]any{
		"status":        model.ResultStatusFailed,
		"error_message": "服务重启时检测到付费生图被中断，供应商结果不确定；请先检查企业素材库和供应商账单，再决定是否显式重试",
		"finished_at":   &now,
	}).Error; err != nil {
		return taskIDs, fmt.Errorf("标记中断的付费生图结果失败: %w", err)
	}
	return taskIDs, nil
}

func decodeAsyncPayload(task *asynq.Task) (asyncPayload, error) {
	var payload asyncPayload
	if task == nil {
		return payload, fmt.Errorf("异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, fmt.Errorf("解析异步任务 payload 失败: %w", err)
	}
	if payload.ID == 0 || payload.Version <= 0 {
		return payload, fmt.Errorf("异步任务 payload ID 无效")
	}
	return payload, nil
}

func markPlanEnqueueFailed(id, orgID uint, cause error) {
	now := time.Now()
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND org_id = ?", id, orgID).Updates(map[string]any{
		"status": model.TaskStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录主图规划入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
	if err := global.GVA_DB.Model(&model.Result{}).Where("task_id = ?", id).Updates(map[string]any{
		"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录主图结果入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
	notifyFailure("主图视觉复刻任务入队失败", fmt.Sprintf("taskId=%d error=%s", id, safeError(cause)), fmt.Sprintf("main-image-replicator:enqueue:%d", id))
}

func markResultEnqueueFailed(resultID, taskID uint, cause error) {
	now := time.Now()
	if err := global.GVA_DB.Model(&model.Result{}).Where("id = ? AND task_id = ?", resultID, taskID).Updates(map[string]any{
		"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录主图结果入队失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	if err := refreshTaskState(context.Background(), taskID); err != nil {
		global.GVA_LOG.Error("聚合主图结果入队失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	notifyFailure("主图结果任务入队失败", fmt.Sprintf("taskId=%d resultId=%d error=%s", taskID, resultID, safeError(cause)), fmt.Sprintf("main-image-replicator:enqueue-result:%d", resultID))
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	return trimText(err.Error(), 900)
}

func notifyFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送 main_image_replicator 告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
