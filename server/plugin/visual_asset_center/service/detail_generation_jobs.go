package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	ctrService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	"go.uber.org/zap"
)

const detailGenerationTaskType = "visual-asset-center:detail-generate"

type detailGenerationPayload struct {
	ID uint `json:"id"`
}

func RegisterDetailGenerationJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或Redis/Asynq未初始化，详情图生成处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(detailGenerationTaskType, Service.Generation.Handle)
	return recoverDetailGenerations()
}

func enqueueDetailGeneration(task *vacModel.DetailGeneration) error {
	if task == nil || task.ID == 0 || task.OrgID == nil {
		return fmt.Errorf("详情图生成任务标识无效")
	}
	payload, err := json.Marshal(detailGenerationPayload{ID: task.ID})
	if err != nil {
		return fmt.Errorf("序列化详情图生成任务失败: %w", err)
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", detailGenerationTaskType, *task.OrgID, task.ID, task.QueueVersion)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(detailGenerationTaskType, payload),
		asynq.TaskID(taskID), asynq.Queue("default"), asynq.MaxRetry(2), asynq.Timeout(45*time.Minute),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		global.GVA_LOG.Info("详情图生成任务已存在，跳过重复入队", zap.String("asynqTaskId", taskID))
		return nil
	}
	if err != nil {
		return fmt.Errorf("详情图生成任务入队失败: taskId=%d: %w", task.ID, err)
	}
	return nil
}

func decodeDetailGenerationPayload(task *asynq.Task) (detailGenerationPayload, error) {
	var payload detailGenerationPayload
	if task == nil {
		return payload, fmt.Errorf("详情图异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, fmt.Errorf("解析详情图任务payload失败: %w", err)
	}
	if payload.ID == 0 {
		return payload, fmt.Errorf("详情图任务payload ID无效")
	}
	return payload, nil
}

func recoverDetailGenerations() error {
	tasks := make([]vacModel.DetailGeneration, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{vacModel.GenerationStatusQueued, vacModel.GenerationStatusProcessing}).Find(&tasks).Error; err != nil {
		return fmt.Errorf("查询待恢复详情图任务失败: %w", err)
	}
	recoveryErrors := make([]error, 0)
	for index := range tasks {
		if tasks[index].Status == vacModel.GenerationStatusProcessing {
			if err := global.GVA_DB.Model(&tasks[index]).Updates(map[string]any{
				"status": vacModel.GenerationStatusQueued, "queue_version": tasks[index].QueueVersion + 1,
			}).Error; err != nil {
				recoveryErrors = append(recoveryErrors, fmt.Errorf("重置详情图处理中任务失败: taskId=%d: %w", tasks[index].ID, err))
				continue
			}
			tasks[index].Status = vacModel.GenerationStatusQueued
			tasks[index].QueueVersion++
		}
		if err := enqueueDetailGeneration(&tasks[index]); err != nil {
			global.GVA_LOG.Error("恢复详情图生成任务入队失败", zap.Error(err), zap.Uint("taskId", tasks[index].ID))
			notifyDetailGenerationFailure("详情图生成任务恢复失败", tasks[index].ID, err)
			recoveryErrors = append(recoveryErrors, err)
		}
	}
	return errors.Join(recoveryErrors...)
}

func markDetailGenerationEnqueueFailed(id, orgID uint, cause error) {
	if err := global.GVA_DB.Model(&vacModel.DetailGeneration{}).Where("id = ? AND org_id = ?", id, orgID).
		Updates(map[string]any{"status": vacModel.GenerationStatusFailed, "error_message": detailGenerationSafeError(cause)}).Error; err != nil {
		global.GVA_LOG.Error("记录详情图任务入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
}

func markDetailGenerationFailure(ctx context.Context, id uint, cause error) {
	status := vacModel.GenerationStatusFailed
	updates := map[string]any{"status": status, "error_message": detailGenerationSafeError(cause)}
	retryCount, hasRetry := asynq.GetRetryCount(ctx)
	maxRetry, hasMax := asynq.GetMaxRetry(ctx)
	if !hasRetry || !hasMax || retryCount < maxRetry {
		status = vacModel.GenerationStatusQueued
		updates["status"] = status
		updates["finished_at"] = nil
	} else {
		now := time.Now()
		updates["finished_at"] = &now
	}
	if err := global.GVA_DB.Model(&vacModel.DetailGeneration{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录详情图生成失败状态失败", zap.Error(err), zap.Uint("taskId", id))
	}
	if status == vacModel.GenerationStatusFailed {
		notifyDetailGenerationFailure("企业详情图生成失败", id, cause)
	}
}

func notifyDetailGenerationFailure(title string, taskID uint, cause error) {
	go func() {
		key := fmt.Sprintf("visual-asset-center:detail-generation:%d", taskID)
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: fmt.Sprintf("taskId=%d error=%s", taskID, detailGenerationSafeError(cause)),
			Level: notify.LevelError, DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送详情图生成告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}

func detailGenerationSafeError(err error) string {
	if err == nil {
		return ""
	}
	return ctrService.SanitizeError(err)
}
