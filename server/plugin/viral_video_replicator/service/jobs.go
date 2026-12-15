package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	aiModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	aiService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	"go.uber.org/zap"
)

const (
	MonitorTaskType  = "viral-video-replicator:monitor"
	FinalizeTaskType = "viral-video-replicator:finalize"
	workerQueue      = "default"
	maxPollAttempts  = 420
)

type asyncPayload struct {
	ID      uint `json:"id"`
	Version int  `json:"version"`
	Attempt int  `json:"attempt"`
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，viral_video_replicator 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(MonitorTaskType, Service.Task.HandleMonitorTask)
	global.GVA_ASYNQ_MUX.HandleFunc(FinalizeTaskType, Service.Task.HandleFinalizeTask)
	return recoverJobs()
}

func enqueueMonitor(task *model.Task, attempt int, delay time.Duration) error {
	if task == nil || task.ID == 0 || task.OrgID == nil || *task.OrgID == 0 {
		return fmt.Errorf("视频监控任务标识无效")
	}
	return enqueue(MonitorTaskType, task.ID, task.QueueVersion, attempt, *task.OrgID, delay, 2*time.Minute)
}

func enqueueFinalize(task *model.Task) error {
	if task == nil || task.ID == 0 || task.OrgID == nil || *task.OrgID == 0 {
		return fmt.Errorf("视频封装任务标识无效")
	}
	return enqueue(FinalizeTaskType, task.ID, task.QueueVersion, 0, *task.OrgID, 0, 12*time.Minute)
}

func enqueue(taskType string, id uint, version, attempt int, orgID uint, delay, timeout time.Duration) error {
	payload, err := json.Marshal(asyncPayload{ID: id, Version: version, Attempt: attempt})
	if err != nil {
		return err
	}
	options := []asynq.Option{
		asynq.TaskID(fmt.Sprintf("%s:%d:%d:%d:%d", taskType, orgID, id, version, attempt)),
		asynq.Queue(workerQueue), asynq.MaxRetry(0), asynq.Timeout(timeout),
	}
	if delay > 0 {
		options = append(options, asynq.ProcessIn(delay))
	}
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(asynq.NewTask(taskType, payload), options...)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

func (s *TaskService) HandleMonitorTask(_ context.Context, raw *asynq.Task) error {
	payload, err := decodePayload(raw)
	if err != nil {
		return err
	}
	var task model.Task
	if err := global.GVA_DB.First(&task, payload.ID).Error; err != nil {
		return err
	}
	if task.QueueVersion != payload.Version || task.Status != model.TaskStatusGenerating {
		return nil
	}
	orgID, ok := taskCompanyID(&task)
	if !ok {
		s.failTaskWithMissingOrg(task.ID, "生成监控任务缺少企业标识")
		return nil
	}
	if task.AiVideoID == nil {
		s.failTask(task.ID, orgID, "视频子任务标识缺失")
		return nil
	}
	child, err := aiService.ServiceGroupApp.AiVideoService.GetAiVideo(*task.AiVideoID, task.OwnerID)
	if err != nil {
		if strings.Contains(err.Error(), "任务不存在或无权限访问") {
			s.failTask(task.ID, orgID, "视频生成子任务不存在或无权访问")
			notifyAsyncFailure(&task, "视频生成子任务关联失效", err.Error())
			return nil
		}
		nextAttempt := payload.Attempt + 1
		if nextAttempt > maxPollAttempts {
			s.failTask(task.ID, orgID, "读取视频生成子任务持续失败: "+err.Error())
			notifyAsyncFailure(&task, "读取视频生成子任务持续失败", err.Error())
			return nil
		}
		global.GVA_LOG.Warn("读取视频生成子任务暂时失败，将继续监控", zap.Error(err), zap.Uint("taskId", task.ID), zap.Int("attempt", nextAttempt))
		if err := global.GVA_DB.Model(&task).Update("poll_attempt", nextAttempt).Error; err != nil {
			return err
		}
		return enqueueMonitor(&task, nextAttempt, 10*time.Second)
	}
	switch child.Status {
	case aiModel.StatusPending, aiModel.StatusProcessing:
		nextAttempt := payload.Attempt + 1
		if nextAttempt > maxPollAttempts {
			s.failTask(task.ID, orgID, "视频生成超过 70 分钟仍未完成")
			notifyAsyncFailure(&task, "视频复刻生成超时", "超过 70 分钟仍未完成")
			return nil
		}
		if err := global.GVA_DB.Model(&task).Update("poll_attempt", nextAttempt).Error; err != nil {
			return err
		}
		return enqueueMonitor(&task, nextAttempt, 10*time.Second)
	case aiModel.StatusFailed:
		s.failTask(task.ID, orgID, "视频模型生成失败: "+child.ErrorMessage)
		notifyAsyncFailure(&task, "视频复刻生成失败", child.ErrorMessage)
		return nil
	case aiModel.StatusCompleted:
		if len(child.ResultVideoList) == 0 {
			s.failTask(task.ID, orgID, "视频模型已完成但没有返回视频地址")
			return nil
		}
		if err := global.GVA_DB.Model(&task).Updates(map[string]any{
			"status": model.TaskStatusFinalizing, "generated_video_url": child.ResultVideoList[0],
		}).Error; err != nil {
			return err
		}
		task.Status = model.TaskStatusFinalizing
		task.GeneratedVideoURL = child.ResultVideoList[0]
		if err := updatePlanStage(&task, map[string]string{"generation": "completed", "finalize": "running"}); err != nil {
			global.GVA_LOG.Warn("更新视频复刻生成阶段失败，继续复用已生成视频", zap.Error(err), zap.Uint("taskId", task.ID))
		}
		if err := enqueueFinalize(&task); err != nil {
			s.failTask(task.ID, orgID, "视频封装任务入队失败: "+err.Error())
			notifyAsyncFailure(&task, "视频封装入队失败", err.Error())
		}
		return nil
	default:
		s.failTask(task.ID, orgID, "未知视频子任务状态: "+child.Status)
		notifyAsyncFailure(&task, "未知视频子任务状态", child.Status)
		return nil
	}
}

func (s *TaskService) HandleFinalizeTask(ctx context.Context, raw *asynq.Task) error {
	payload, err := decodePayload(raw)
	if err != nil {
		return err
	}
	var task model.Task
	if err := global.GVA_DB.First(&task, payload.ID).Error; err != nil {
		return err
	}
	if task.QueueVersion != payload.Version || task.Status != model.TaskStatusFinalizing {
		return nil
	}
	orgID, ok := taskCompanyID(&task)
	if !ok {
		s.failTaskWithMissingOrg(task.ID, "视频封装任务缺少企业标识")
		return nil
	}
	finalURL, qa, err := finalizeVideo(ctx, &task)
	if err != nil {
		s.failTask(task.ID, orgID, "视频封装或技术验收失败: "+err.Error())
		notifyAsyncFailure(&task, "视频复刻封装失败", err.Error())
		return nil
	}
	qaJSON, err := json.Marshal(qa)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := global.GVA_DB.Model(&task).Updates(map[string]any{
		"status": model.TaskStatusSucceeded, "final_video_url": finalURL,
		"qa": qaJSON, "error_message": "", "finished_at": &now,
	}).Error; err != nil {
		return err
	}
	task.Status = model.TaskStatusSucceeded
	if err := updatePlanStage(&task, map[string]string{"finalize": "completed", "qa": "completed"}); err != nil {
		global.GVA_LOG.Warn("更新视频复刻计划阶段失败", zap.Error(err), zap.Uint("taskId", task.ID))
	}
	return nil
}

func taskCompanyID(task *model.Task) (uint, bool) {
	if task == nil || task.OrgID == nil || *task.OrgID == 0 {
		return 0, false
	}
	return *task.OrgID, true
}

func (s *TaskService) failTaskWithMissingOrg(id uint, message string) {
	now := time.Now()
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND (org_id IS NULL OR org_id = 0)", id).Updates(map[string]any{
		"status": model.TaskStatusFailed, "error_message": trimText(message, 1200), "finished_at": &now,
	}).Error; err != nil {
		global.GVA_LOG.Error("记录缺少企业标识的视频复刻任务失败状态失败", zap.Error(err), zap.Uint("taskId", id))
	}
}

func decodePayload(task *asynq.Task) (asyncPayload, error) {
	var payload asyncPayload
	if task == nil {
		return payload, fmt.Errorf("异步任务为空")
	}
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return payload, err
	}
	if payload.ID == 0 || payload.Version <= 0 || payload.Attempt < 0 {
		return payload, fmt.Errorf("异步任务 payload 无效")
	}
	return payload, nil
}

func recoverJobs() error {
	var tasks []model.Task
	if err := global.GVA_DB.Where("status IN ?", []string{model.TaskStatusGenerating, model.TaskStatusFinalizing}).Find(&tasks).Error; err != nil {
		return err
	}
	for index := range tasks {
		task := &tasks[index]
		if _, ok := taskCompanyID(task); !ok {
			Service.Task.failTaskWithMissingOrg(task.ID, "恢复异步任务时发现企业标识缺失")
			continue
		}
		var err error
		if task.Status == model.TaskStatusGenerating {
			err = enqueueMonitor(task, task.PollAttempt+1, 2*time.Second)
		} else {
			err = enqueueFinalize(task)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func updatePlanStage(task *model.Task, states map[string]string) error {
	var plan model.WorkflowPlan
	if err := json.Unmarshal(task.Plan, &plan); err != nil {
		return err
	}
	for index := range plan.Stages {
		if status, ok := states[plan.Stages[index].Key]; ok {
			plan.Stages[index].Status = status
		}
	}
	encoded, err := json.Marshal(plan)
	if err != nil {
		return err
	}
	task.Plan = encoded
	return global.GVA_DB.Model(task).Update("plan", encoded).Error
}

func notifyAsyncFailure(task *model.Task, title, message string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: fmt.Sprintf("taskId=%d %s", task.ID, trimText(message, 900)),
			Level: "error", DedupKey: fmt.Sprintf("viral-video-replicator:%s:%d", title, task.ID), DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送视频复刻异步告警失败", zap.Error(err), zap.Uint("taskId", task.ID))
		}
	}()
}
