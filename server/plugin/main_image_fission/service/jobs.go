package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

const (
	AnalyzeTaskType  = "main-image-fission:analyze"
	PlanTaskType     = "main-image-fission:plan"
	GenerateTaskType = "main-image-fission:generate"
	workerQueue      = "default"

	// Analyze and plan expansion both call an external model. A timeout can be
	// ambiguous, so replaying either call automatically is unsafe.
	externalModelMaxRetry = 0

	// The queue never replays ambiguous paid calls. One confirmed layout conflict
	// may be corrected inside the same worker run, with a separate reviewed result.
	paidGenerationMaxRetry = 0

	// Recovery is global DB maintenance and can run while another deployment
	// instance is healthy. Only records older than the worker timeout plus a
	// generous rolling-deploy grace period are considered abandoned.
	externalRecoveryStaleAfter = 20 * time.Minute
	imageRecoveryStaleAfter    = 20 * time.Minute
)

type asyncPayload struct {
	ID      uint `json:"id"`
	Version int  `json:"version"`
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，主图裂变任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(AnalyzeTaskType, Service.Worker.HandleAnalyzeTask)
	global.GVA_ASYNQ_MUX.HandleFunc(PlanTaskType, Service.Worker.HandlePlanTask)
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Worker.HandleGenerateTask)
	return recoverQueuedJobs()
}

func enqueueTaskStage(taskType string, task *model.Task) error {
	if task == nil || task.ID == 0 || task.OrgID == nil {
		return fmt.Errorf("主图裂变任务标识无效")
	}
	timeout := 6 * time.Minute
	if taskType == PlanTaskType {
		// Legacy expansion may first analyze the reference (4m), then plan (10m).
		timeout = 16 * time.Minute
	}
	return enqueueAsync(taskType, task.ID, task.QueueVersion, *task.OrgID, externalModelMaxRetry, timeout)
}

func enqueuePlanGeneration(plan *model.Plan) error {
	if plan == nil || plan.ID == 0 || plan.OrgID == nil {
		return fmt.Errorf("主图方案标识无效")
	}
	return enqueueAsync(GenerateTaskType, plan.ID, plan.QueueVersion, *plan.OrgID, paidGenerationMaxRetry, 15*time.Minute)
}

func enqueueAsync(taskType string, id uint, version int, orgID uint, maxRetry int, timeout time.Duration) error {
	payload, err := json.Marshal(asyncPayload{ID: id, Version: version})
	if err != nil {
		return fmt.Errorf("序列化主图裂变异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, id, version)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(asynq.NewTask(taskType, payload), asynq.TaskID(taskID), asynq.Queue(workerQueue), asynq.MaxRetry(maxRetry), asynq.Timeout(timeout))
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		global.GVA_LOG.Info("主图裂变任务已存在，跳过重复入队", zap.String("asynqTaskId", taskID))
		return nil
	}
	if err != nil {
		return fmt.Errorf("主图裂变任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

func decodeAsyncPayload(task *asynq.Task) (asyncPayload, error) {
	var payload asyncPayload
	if task == nil {
		return payload, fmt.Errorf("异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, fmt.Errorf("解析主图裂变任务 payload 失败: %w", err)
	}
	if payload.ID == 0 || payload.Version <= 0 {
		return payload, fmt.Errorf("主图裂变任务 payload ID 无效")
	}
	return payload, nil
}

func markTaskEnqueueFailed(id, orgID uint, cause error) {
	if global.GVA_DB == nil {
		return
	}
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND org_id = ?", id, orgID).Updates(map[string]any{
		"status": model.TaskStatusFailed, "error_message": safeError(cause),
	}).Error; err != nil {
		global.GVA_LOG.Error("记录主图裂变任务入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
}

func markPlanEnqueueFailed(id, orgID uint, cause error) {
	now := time.Now()
	var plan model.Plan
	if err := global.GVA_DB.Where("id = ? AND org_id = ?", id, orgID).First(&plan).Error; err != nil {
		global.GVA_LOG.Error("查询入队失败主图方案失败", zap.Error(err), zap.Uint("planId", id), zap.Uint("orgId", orgID))
		return
	}
	if err := global.GVA_DB.Model(&plan).Updates(map[string]any{
		"status": model.PlanStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录主图方案入队失败状态失败", zap.Error(err), zap.Uint("planId", id), zap.Uint("orgId", orgID))
		return
	}
	if err := reconcileTaskStatus(context.Background(), plan.TaskID); err != nil {
		global.GVA_LOG.Error("回写主图任务入队失败状态失败", zap.Error(err), zap.Uint("taskId", plan.TaskID), zap.Uint("planId", id))
	}
}

func recoverQueuedJobs() error {
	recoveryErrors := make([]error, 0)
	now := time.Now()
	if err := markInterruptedExternalModelTasks(now); err != nil {
		recoveryErrors = append(recoveryErrors, err)
	}
	tasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status = ? OR (status = ? AND started_at IS NULL)", model.TaskStatusAnalysisQueued, model.TaskStatusPlanning).Find(&tasks).Error; err != nil {
		return fmt.Errorf("查询待恢复主图任务失败: %w", err)
	}
	for index := range tasks {
		taskType := AnalyzeTaskType
		if tasks[index].Status == model.TaskStatusPlanning {
			taskType = PlanTaskType
		}
		if err := enqueueTaskStage(taskType, &tasks[index]); err != nil {
			recoveryErrors = append(recoveryErrors, err)
			global.GVA_LOG.Error("恢复主图任务入队失败", zap.Error(err), zap.Uint("taskId", tasks[index].ID))
		}
	}
	interruptedPlans := make([]model.Plan, 0)
	imageCutoff := now.Add(-imageRecoveryStaleAfter)
	if err := global.GVA_DB.Where("status = ? AND started_at < ?", model.PlanStatusProcessing, imageCutoff).Find(&interruptedPlans).Error; err != nil {
		recoveryErrors = append(recoveryErrors, fmt.Errorf("查询中断的付费生成方案失败: %w", err))
	}
	// Never automatically replay a paid request after a process restart. The
	// provider might have completed and charged the request before the local
	// result was persisted, so replaying a processing plan can double-charge.
	if err := global.GVA_DB.Model(&model.Plan{}).Where("status = ? AND started_at < ?", model.PlanStatusProcessing, imageCutoff).
		Updates(interruptedPaidGenerationUpdates()).Error; err != nil {
		recoveryErrors = append(recoveryErrors, fmt.Errorf("标记中断的付费生成方案失败: %w", err))
	}
	interruptedTaskIDs := make(map[uint]struct{}, len(interruptedPlans))
	for _, plan := range interruptedPlans {
		interruptedTaskIDs[plan.TaskID] = struct{}{}
	}
	for taskID := range interruptedTaskIDs {
		if err := reconcileTaskStatus(context.Background(), taskID); err != nil {
			recoveryErrors = append(recoveryErrors, fmt.Errorf("汇总中断的付费生成任务 %d 失败: %w", taskID, err))
		}
	}
	if err := reconcileGeneratingTasks(); err != nil {
		recoveryErrors = append(recoveryErrors, err)
	}
	plans := make([]model.Plan, 0)
	if err := global.GVA_DB.Where("status = ?", model.PlanStatusQueued).Find(&plans).Error; err != nil {
		return fmt.Errorf("查询待恢复主图方案失败: %w", err)
	}
	for index := range plans {
		if err := enqueuePlanGeneration(&plans[index]); err != nil {
			recoveryErrors = append(recoveryErrors, err)
			global.GVA_LOG.Error("恢复主图方案入队失败", zap.Error(err), zap.Uint("planId", plans[index].ID))
		}
	}
	return errors.Join(recoveryErrors...)
}

func markInterruptedExternalModelTasks(now time.Time) error {
	cutoff := now.Add(-externalRecoveryStaleAfter)
	message := "服务重启时检测到外部模型调用被中断，供应商是否完成请求不确定；请显式重试该任务"
	if err := global.GVA_DB.Model(&model.Task{}).Where("status = ? AND started_at < ?", model.TaskStatusAnalyzing, cutoff).Updates(map[string]any{
		"status": model.TaskStatusFailed, "error_message": message, "finished_at": &now,
	}).Error; err != nil {
		return fmt.Errorf("标记中断的分析任务失败: %w", err)
	}
	if err := global.GVA_DB.Model(&model.Task{}).Where("status = ? AND started_at < ?", model.TaskStatusPlanning, cutoff).Updates(map[string]any{
		"status": model.TaskStatusFailed, "error_message": message, "finished_at": &now,
	}).Error; err != nil {
		return fmt.Errorf("标记中断的方案扩展任务失败: %w", err)
	}
	return nil
}

func reconcileGeneratingTasks() error {
	var taskIDs []uint
	if err := global.GVA_DB.Model(&model.Task{}).Where("status = ?", model.TaskStatusGenerating).Pluck("id", &taskIDs).Error; err != nil {
		return fmt.Errorf("查询待汇总生成任务失败: %w", err)
	}
	errs := make([]error, 0)
	for _, taskID := range taskIDs {
		if err := reconcileTaskStatus(context.Background(), taskID); err != nil {
			errs = append(errs, fmt.Errorf("汇总生成任务 %d 失败: %w", taskID, err))
		}
	}
	return errors.Join(errs...)
}

func interruptedPaidGenerationUpdates() map[string]any {
	now := time.Now()
	return map[string]any{
		"status":        model.PlanStatusFailed,
		"error_message": "服务重启时检测到付费生成被中断，供应商结果不确定；请先检查企业素材库和供应商账单，再决定是否显式重试",
		"finished_at":   &now,
	}
}

func notifyFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{Title: title, Content: content, Level: notify.LevelError, DedupKey: key, DedupWindowSec: 600}); err != nil {
			global.GVA_LOG.Error("发送主图裂变告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
