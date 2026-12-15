package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

const (
	GenerateTaskType = "buyer-show-photographer:generate"
	workerQueue      = "default"
	maxWorkerRetries = 3
)

type asyncPayload struct {
	ID uint `json:"id"`
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，buyer_show_photographer 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Task.HandleResultTask)
	return recoverQueuedJobs()
}

func enqueueResultTask(result *model.Result, orgID uint) error {
	if result == nil || result.ID == 0 || orgID == 0 {
		return fmt.Errorf("买家秀结果任务标识无效")
	}
	return enqueueAsync(GenerateTaskType, result.ID, result.QueueVersion, orgID, 8*time.Minute)
}

func enqueueAsync(taskType string, id uint, version int, orgID uint, timeout time.Duration) error {
	payload, err := json.Marshal(asyncPayload{ID: id})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, id, version)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(taskType, payload), asynq.TaskID(taskID), asynq.Queue(workerQueue),
		asynq.MaxRetry(maxWorkerRetries), asynq.Timeout(timeout),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

// recoverQueuedJobs 在启动时把仍未落地的槽位重新入队；
// 只有 Redis 里的任务丢了才需要它，重复入队由 asynq.TaskID 幂等吸收。
func recoverQueuedJobs() error {
	errorsFound := make([]error, 0)
	activeTasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{model.TaskStatusQueued, model.TaskStatusGenerating}).Find(&activeTasks).Error; err != nil {
		return fmt.Errorf("恢复买家秀任务查询失败: %w", err)
	}
	for _, task := range activeTasks {
		if task.OrgID == nil {
			err := fmt.Errorf("任务 %d 缺少组织标识", task.ID)
			global.GVA_LOG.Error("恢复买家秀结果任务失败", zap.Error(err), zap.Uint("taskId", task.ID))
			errorsFound = append(errorsFound, err)
			continue
		}
		results := make([]model.Result, 0, model.OutputCount)
		if err := global.GVA_DB.Where("task_id = ? AND status IN ?", task.ID, []string{model.ResultStatusQueued, model.ResultStatusProcessing}).Find(&results).Error; err != nil {
			errorsFound = append(errorsFound, fmt.Errorf("查询任务 %d 待恢复结果失败: %w", task.ID, err))
			continue
		}
		for index := range results {
			if err := enqueueResultTask(&results[index], *task.OrgID); err != nil {
				global.GVA_LOG.Error("恢复买家秀结果任务入队失败", zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("resultId", results[index].ID), zap.Uint("orgId", *task.OrgID))
				notifyFailure("买家秀结果任务恢复失败", fmt.Sprintf("taskId=%d resultId=%d orgId=%d error=%s", task.ID, results[index].ID, *task.OrgID, safeError(err)), fmt.Sprintf("buyer-show-photographer:recover-result:%d", results[index].ID))
				errorsFound = append(errorsFound, err)
			}
		}
	}
	return errors.Join(errorsFound...)
}

func decodeAsyncPayload(task *asynq.Task) (asyncPayload, error) {
	var payload asyncPayload
	if task == nil {
		return payload, fmt.Errorf("异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, fmt.Errorf("解析异步任务 payload 失败: %w", err)
	}
	if payload.ID == 0 {
		return payload, fmt.Errorf("异步任务 payload ID 无效")
	}
	return payload, nil
}

func shouldRetry(ctx context.Context) bool {
	retryCount, okRetry := asynq.GetRetryCount(ctx)
	maxRetry, okMax := asynq.GetMaxRetry(ctx)
	return !okRetry || !okMax || retryCount < maxRetry
}

func markResultEnqueueFailed(resultID, taskID uint, cause error) {
	now := time.Now()
	if err := global.GVA_DB.Model(&model.Result{}).Where("id = ? AND task_id = ?", resultID, taskID).Updates(map[string]any{
		"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录买家秀结果入队失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	if err := refreshTaskState(context.Background(), taskID); err != nil {
		global.GVA_LOG.Error("聚合买家秀结果入队失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	notifyFailure("买家秀结果任务入队失败", fmt.Sprintf("taskId=%d resultId=%d error=%s", taskID, resultID, safeError(cause)), fmt.Sprintf("buyer-show-photographer:enqueue-result:%d", resultID))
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
			global.GVA_LOG.Error("发送 buyer_show_photographer 告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
