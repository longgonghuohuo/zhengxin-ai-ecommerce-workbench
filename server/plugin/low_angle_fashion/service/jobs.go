package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/model"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

const TaskType = "low-angle-fashion:generate"

func enqueue(id uint) error {
	payload, err := json.Marshal(struct {
		ID uint `json:"id"`
	}{id})
	if err != nil {
		return err
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("任务队列不可用")
	}
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(asynq.NewTask(TaskType, payload), asynq.TaskID(fmt.Sprintf("low-angle:%d", id)), asynq.Queue("default"), asynq.MaxRetry(0), asynq.Timeout(15*time.Minute))
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	return err
}
func RegisterJobs() error {
	if global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil || global.GVA_DB == nil {
		return fmt.Errorf("低角度广告图任务队列未初始化")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(TaskType, Service.Task.HandleTask)
	tasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{"queued", "analyzing", "generating", "checking"}).Find(&tasks).Error; err != nil {
		return err
	}
	errs := make([]error, 0)
	for _, t := range tasks {
		if t.Status == "queued" {
			if err := enqueue(t.ID); err != nil {
				recordFailure(t.ID, err)
				errs = append(errs, err)
			}
		} else if t.UpdatedAt.Before(time.Now().Add(-20 * time.Minute)) {
			recordFailure(t.ID, fmt.Errorf("服务中断后任务未完成，请沿用要求重新生成"))
		}
	}
	return errors.Join(errs...)
}
func (s *TaskService) HandleTask(ctx context.Context, job *asynq.Task) (err error) {
	var p struct {
		ID uint `json:"id"`
	}
	if job == nil {
		return fmt.Errorf("任务为空")
	}
	if err := json.Unmarshal(job.Payload(), &p); err != nil {
		return err
	}
	if p.ID == 0 {
		return fmt.Errorf("任务ID无效")
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("低角度广告图任务异常: %v", recovered)
		}
		if err != nil {
			recordFailure(p.ID, err)
		}
	}()
	// Atomic claim: redelivery must not repeat a paid generation call.
	claimed := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("id = ? AND status = ?", p.ID, "queued").Updates(map[string]any{"status": "analyzing", "started_at": time.Now()})
	if claimed.Error != nil {
		return claimed.Error
	}
	if claimed.RowsAffected == 0 {
		return nil
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).First(&task, p.ID).Error; err != nil {
		return err
	}
	return execute(ctx, task)
}
func safeError(err error) string {
	if err == nil {
		return ""
	}
	s := []rune(err.Error())
	if len(s) > 800 {
		s = s[:800]
	}
	return string(s)
}
func recordFailure(id uint, cause error) {
	global.GVA_LOG.Error("低角度广告图任务失败", zap.Error(cause), zap.Uint("taskId", id))
	updated := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND status IN ?", id, []string{"queued", "analyzing", "generating", "checking"}).Updates(map[string]any{"status": "failed", "error_message": safeError(cause), "finished_at": time.Now()})
	if updated.Error != nil {
		global.GVA_LOG.Error("保存低角度广告图失败状态失败", zap.Error(updated.Error), zap.Uint("taskId", id))
	}
	notifyFailure(id, safeError(cause))
}
func notifyFailure(id uint, message string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{Title: "低角度时尚广告照片生成异常", Content: fmt.Sprintf("taskId=%d %s", id, message), Level: notify.LevelError, DedupKey: fmt.Sprintf("low-angle:%d", id), DedupWindowSec: 600}); err != nil {
			global.GVA_LOG.Error("低角度广告图失败告警发送失败", zap.Error(err), zap.Uint("taskId", id))
		}
	}()
}
