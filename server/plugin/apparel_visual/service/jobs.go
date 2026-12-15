package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// GenerateTaskType 是本插件唯一的异步任务类型：按结果槽位粒度执行，无规划阶段。
	GenerateTaskType = "apparel-visual:generate"
	workerQueue      = "default"
	// paidGenerationMaxRetry 为 0：出图是付费调用，自动重试会重复扣费。
	// 失败由用户在页面上显式点重试，谁付钱谁决定。
	paidGenerationMaxRetry = 0
	generationTimeout      = 8 * time.Minute
	// maxConcurrentGenerations 限制本进程同时在跑的出图数，避免打爆上游限流。
	maxConcurrentGenerations = 4
)

var generationSlots = make(chan struct{}, maxConcurrentGenerations)

type asyncPayload struct {
	ID      uint `json:"id"`
	Version int  `json:"version"`
}

// RegisterJobs 注册异步处理器并恢复进程重启时中断的任务。
func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，apparel_visual 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Task.HandleResultTask)
	return recoverQueuedJobs()
}

func enqueueResultTask(result *model.Result, orgID uint) error {
	if result == nil || result.ID == 0 || orgID == 0 {
		return fmt.Errorf("服饰生图结果任务标识无效")
	}
	return enqueueAsync(GenerateTaskType, result.ID, result.QueueVersion, orgID, paidGenerationMaxRetry, generationTimeout)
}

func enqueueAsync(taskType string, id uint, version int, orgID uint, maxRetry int, timeout time.Duration) error {
	payload, err := json.Marshal(asyncPayload{ID: id, Version: version})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	// 任务 ID 带上 version，重试自增版本后才会产生新的队列条目，
	// 同一版本重复投递会命中 ErrTaskIDConflict 被安全忽略。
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

// HandleResultTask 执行单个输出槽位。
func (s *TaskService) HandleResultTask(ctx context.Context, asyncTask *asynq.Task) error {
	var payload asyncPayload
	if err := json.Unmarshal(asyncTask.Payload(), &payload); err != nil {
		// 载荷坏了没法定位到具体结果，只能记日志并告警，不可静默丢弃。
		global.GVA_LOG.Error("解析服饰生图任务载荷失败", zap.Error(err))
		notifyFailure("服饰生图任务载荷异常", safeError(err), "apparel-visual:payload")
		return fmt.Errorf("解析服饰生图任务载荷失败: %w", err)
	}
	// Keep an image queued and cancelable until this worker can actually start
	// generation. Claiming before the semaphore made waiting images uncancelable.
	select {
	case generationSlots <- struct{}{}:
		defer func() { <-generationSlots }()
	case <-ctx.Done():
		return s.failWaitingResult(payload)
	}
	result, task, done, err := claimResultTask(ctx, payload.ID, payload.Version)
	if err != nil {
		// A canceled context and an available slot may both win select. The
		// failed claim must not leave an archived queue item marked queued.
		if ctx.Err() != nil {
			return s.failWaitingResult(payload)
		}
		global.GVA_LOG.Error("领取服饰生图结果任务失败", zap.Error(err), zap.Uint("resultId", payload.ID))
		return err
	}
	if done {
		return nil
	}
	if err := s.executeResult(ctx, task, result); err != nil {
		if IsAccessDenied(err) {
			stopQueuedResultsForAccessDenial(task.ID, err)
		}
		s.failResult(result.ID, task.ID, err)
		if IsAccessDenied(err) {
			return fmt.Errorf("%w: %w", asynq.SkipRetry, err)
		}
		return err
	}
	return nil
}

func (s *TaskService) failWaitingResult(payload asyncPayload) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cause := errors.New("等待图片生成并发槽超时，尚未调用供应商；请显式重试")
	var result model.Result
	changed := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&result, payload.ID).Error; err != nil {
			return err
		}
		if result.QueueVersion != payload.Version || result.Status != model.ResultStatusQueued {
			return nil
		}
		updated := tx.Model(&result).Where("queue_version = ? AND status = ?", payload.Version, model.ResultStatusQueued).
			Updates(map[string]any{"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": time.Now()})
		if updated.Error != nil {
			return updated.Error
		}
		changed = updated.RowsAffected == 1
		return nil
	})
	if err != nil {
		global.GVA_LOG.Error("记录服饰生图排队超时失败", zap.Error(err), zap.Uint("resultId", payload.ID))
		return fmt.Errorf("记录服饰生图排队超时失败: %w", err)
	}
	if !changed {
		return nil
	}
	if err := refreshTaskState(ctx, result.TaskID); err != nil {
		global.GVA_LOG.Error("汇总服饰生图排队超时状态失败", zap.Error(err), zap.Uint("taskId", result.TaskID))
	}
	if s.markResultFailureFn != nil {
		s.markResultFailureFn(result.ID, result.TaskID, cause)
	} else {
		global.GVA_LOG.Error("服饰生图等待并发槽超时", zap.Error(cause), zap.Uint("resultId", result.ID), zap.Uint("taskId", result.TaskID))
		notifyFailure("服饰生图排队超时", fmt.Sprintf("taskId=%d resultId=%d error=%s", result.TaskID, result.ID, safeError(cause)), fmt.Sprintf("apparel-visual:wait:%d", result.ID))
	}
	return cause
}

// Leave any already-running provider call alone, but prevent every still-queued
// slot from resuming automatically if role access is later restored.
func stopQueuedResultsForAccessDenial(taskID uint, cause error) {
	global.GVA_LOG.Warn("服饰任务因模块授权被拒绝而停止", zap.Error(cause), zap.Uint("taskId", taskID))
	if err := global.GVA_DB.Model(&model.Result{}).Where("task_id = ? AND status = ?", taskID, model.ResultStatusQueued).
		Updates(map[string]any{"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": time.Now()}).Error; err != nil {
		global.GVA_LOG.Error("停止未生成服饰槽位失败", zap.Error(err), zap.Uint("taskId", taskID))
	}
}

// claimResultTask 把槽位从 queued 抢占为 processing。
// done=true 表示这条消息无需执行（版本过期、已成功、或已被别的 worker 领走）。
func claimResultTask(ctx context.Context, id uint, version int) (*model.Result, *model.Task, bool, error) {
	var result model.Result
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&result).Error; err != nil {
			return fmt.Errorf("领取服饰生图结果任务失败: %w", err)
		}
		if result.QueueVersion != version {
			// 用户已经重试过，这是上一轮的残留消息，直接丢弃。
			done = true
			return nil
		}
		switch result.Status {
		case model.ResultStatusSucceeded, model.ResultStatusProcessing, model.ResultStatusCanceled:
			done = true
			return nil
		}
		if err := tx.Where("id = ?", result.TaskID).First(&task).Error; err != nil {
			return fmt.Errorf("查询服饰生图父任务失败: %w", err)
		}
		switch task.Status {
		case model.TaskStatusQueued, model.TaskStatusGenerating, model.TaskStatusPartialSucceeded:
		default:
			if result.Status == model.ResultStatusSucceeded {
				done = true
				return nil
			}
			return fmt.Errorf("服饰生图父任务状态不可生成: %s", task.Status)
		}
		switch result.Status {
		case model.ResultStatusQueued:
			now := time.Now()
			updates := map[string]any{
				"status": model.ResultStatusProcessing, "error_message": "", "finished_at": nil,
			}
			if result.StartedAt == nil {
				updates["started_at"] = &now
				result.StartedAt = &now
			}
			if err := tx.Model(&result).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新服饰生图结果处理状态失败: %w", err)
			}
			result.Status = model.ResultStatusProcessing
			return nil
		default:
			return fmt.Errorf("服饰生图结果状态不可执行: %s", result.Status)
		}
	})
	return &result, &task, done, err
}

// recoverQueuedJobs 处理进程重启：把中断在 processing 的槽位标记失败，把仍在排队的重新投递。
func recoverQueuedJobs() error {
	problems := make([]error, 0)
	now := time.Now()

	interrupted := make([]model.Result, 0)
	if err := global.GVA_DB.Where("status = ?", model.ResultStatusProcessing).Find(&interrupted).Error; err != nil {
		return fmt.Errorf("查询中断的服饰生图结果失败: %w", err)
	}
	interruptedTasks := make(map[uint]struct{}, len(interrupted))
	for _, result := range interrupted {
		// 进程中断时可能有待核对的费用预留，不能承诺直接重试即可恢复。
		updates := map[string]any{
			"status": model.ResultStatusFailed, "finished_at": &now,
			"error_message": "服务重启导致生成中断；如存在待核对的费用预留，请联系管理员核对后再重试",
		}
		if err := global.GVA_DB.Model(&model.Result{}).Where("id = ? AND status = ?", result.ID, model.ResultStatusProcessing).
			Updates(updates).Error; err != nil {
			global.GVA_LOG.Error("标记中断的服饰生图结果失败", zap.Error(err), zap.Uint("resultId", result.ID))
			problems = append(problems, err)
			continue
		}
		interruptedTasks[result.TaskID] = struct{}{}
	}
	for taskID := range interruptedTasks {
		if err := refreshTaskState(context.Background(), taskID); err != nil {
			problems = append(problems, fmt.Errorf("汇总中断的服饰生图任务 %d 失败: %w", taskID, err))
		}
	}

	pending := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{
		model.TaskStatusQueued, model.TaskStatusGenerating,
	}).Find(&pending).Error; err != nil {
		return fmt.Errorf("恢复服饰生图任务查询失败: %w", err)
	}
	for _, task := range pending {
		if task.OrgID == nil {
			err := fmt.Errorf("任务 %d 缺少组织标识", task.ID)
			global.GVA_LOG.Error("恢复服饰生图结果任务失败", zap.Error(err), zap.Uint("taskId", task.ID))
			problems = append(problems, err)
			continue
		}
		results := make([]model.Result, 0, task.OutputCount)
		if err := global.GVA_DB.Where("task_id = ? AND status = ?", task.ID, model.ResultStatusQueued).
			Find(&results).Error; err != nil {
			problems = append(problems, fmt.Errorf("查询任务 %d 待恢复结果失败: %w", task.ID, err))
			continue
		}
		for index := range results {
			if err := enqueueResultTask(&results[index], *task.OrgID); err != nil {
				global.GVA_LOG.Error("恢复服饰生图结果任务入队失败",
					zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("resultId", results[index].ID))
				notifyFailure("服饰生图任务恢复失败",
					fmt.Sprintf("taskId=%d resultId=%d error=%s", task.ID, results[index].ID, safeError(err)),
					fmt.Sprintf("apparel-visual:recover:%d", results[index].ID))
				problems = append(problems, err)
			}
		}
		if err := refreshTaskState(context.Background(), task.ID); err != nil {
			problems = append(problems, fmt.Errorf("汇总恢复任务 %d 失败: %w", task.ID, err))
		}
	}
	return errors.Join(problems...)
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	return TrimText(err.Error(), model.MaxErrorMessageRunes)
}

// notifyFailure 走通知中心告警。这条链路无人值守，带 DedupKey 防告警风暴。
func notifyFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送 apparel_visual 告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
