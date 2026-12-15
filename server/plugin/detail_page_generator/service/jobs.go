package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

const (
	GenerateTaskType = "detail-page-generator:generate"
	workerQueue      = "default"
)

type asyncPayload struct {
	ID      uint `json:"id"`
	Version int  `json:"version,omitempty"`
}

// Before this upgrade reference payloads only carried an ID. Accept those only
// if Asynq's own task ID proves that they belong to the current persisted version.
func matchesQueueVersion(task *model.Task, version int, queueID string) bool {
	if version > 0 {
		return task.QueueVersion == version
	}
	if version != 0 || normalizeMode(task.Mode) != model.ModeReference || task.OrgID == nil {
		return false
	}
	return queueID == fmt.Sprintf("%s:%d:%d:%d", GenerateTaskType, *task.OrgID, task.ID, task.QueueVersion)
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，详情页生成任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Task.HandleGenerateTask)
	return errors.Join(registerSellingPointsRecovery(), recoverQueuedTasks())
}

func enqueueTask(task *model.Task) error {
	if task == nil || task.ID == 0 || task.OrgID == nil {
		return fmt.Errorf("详情页生成任务标识无效")
	}
	payload, err := json.Marshal(asyncPayload{ID: task.ID, Version: task.QueueVersion})
	if err != nil {
		return fmt.Errorf("序列化详情页生成任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", GenerateTaskType, *task.OrgID, task.ID, task.QueueVersion)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(GenerateTaskType, payload),
		asynq.TaskID(taskID), asynq.Queue(workerQueue), asynq.MaxRetry(generationMaxRetries(task.Mode)),
		asynq.Timeout(45*time.Minute),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("详情页生成任务入队失败: taskId=%d: %w", task.ID, err)
	}
	return nil
}

func recoverQueuedTasks() error {
	tasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{model.StatusQueued, model.StatusProcessing}).Find(&tasks).Error; err != nil {
		return fmt.Errorf("查询待恢复详情页任务失败: %w", err)
	}
	recoveryErrors := make([]error, 0)
	for index := range tasks {
		if tasks[index].Status == model.StatusProcessing {
			cause := fmt.Errorf("服务重启导致生成中断；如存在待核对的费用预留，请联系管理员核对后再重试")
			if err := settleStructuredFailure(context.Background(), tasks[index].ID, cause); err != nil {
				recoveryErrors = append(recoveryErrors, err)
				continue
			}
			global.GVA_LOG.Warn("详情编排任务中断，停止自动付费恢复", zap.Error(cause), zap.Uint("taskId", tasks[index].ID))
			notifyTaskFailure("详情编排任务中断", fmt.Sprintf("taskId=%d error=%s", tasks[index].ID, safeError(cause)), fmt.Sprintf("detail-page-generator:recover:%d", tasks[index].ID))
			continue
		}
		if err := enqueueTask(&tasks[index]); err != nil {
			global.GVA_LOG.Error("恢复详情页生成任务入队失败", zap.Error(err), zap.Uint("taskId", tasks[index].ID))
			notifyTaskFailure("详情页生成任务恢复失败", fmt.Sprintf("taskId=%d error=%s", tasks[index].ID, safeError(err)), fmt.Sprintf("detail-page-generator:recover:%d", tasks[index].ID))
			recoveryErrors = append(recoveryErrors, err)
		}
	}
	return errors.Join(recoveryErrors...)
}

func decodeAsyncPayload(task *asynq.Task) (asyncPayload, error) {
	var payload asyncPayload
	if task == nil {
		return payload, fmt.Errorf("异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, fmt.Errorf("解析详情页生成任务 payload 失败: %w", err)
	}
	if payload.ID == 0 {
		return payload, fmt.Errorf("详情页生成任务 payload ID 无效")
	}
	return payload, nil
}

func markTaskEnqueueFailed(id, orgID uint, cause error) {
	if global.GVA_DB == nil {
		return
	}
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND org_id = ?", id, orgID).
		Updates(map[string]any{"status": model.StatusFailed, "error_message": safeError(cause)}).Error; err != nil {
		global.GVA_LOG.Error("记录详情页生成任务入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
}

func markTaskFailure(_ context.Context, task *model.Task, cause error) {
	id := task.ID
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := settleStructuredFailure(ctx, id, cause); err != nil {
		global.GVA_LOG.Error("保存详情页任务失败状态失败", zap.Error(err), zap.Uint("taskId", id))
	}
	global.GVA_LOG.Error("详情页任务已停止，失败槽位须显式重试", zap.Error(cause), zap.Uint("taskId", id))
	notifyTaskFailure("详情页任务失败", fmt.Sprintf("taskId=%d error=%s", id, safeError(cause)), fmt.Sprintf("detail-page-generator:generate:%d", id))
}

func notifyTaskFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送详情页生成告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	return trimText(err.Error(), 900)
}
