package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	aiService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model/response"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct{}

var enqueueFinalizeForRetry = enqueueFinalize
var enqueueMonitorForRetry = enqueueMonitor

func (s *TaskService) GetConfig(ctx context.Context, actor Actor) (modelResponse.Config, error) {
	if err := validateActor(actor); err != nil {
		return modelResponse.Config{}, err
	}
	capabilities := listReplicationCapabilities()
	models := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		models = append(models, capability.Name)
	}
	defaultModel := ""
	if len(models) > 0 {
		defaultModel = models[0]
	}
	mediaTools, mediaRuntimeErr := inspectMediaRuntime(ctx)
	mediaRuntimeReason := ""
	if mediaRuntimeErr != nil {
		mediaRuntimeReason = mediaRuntimeErr.Error()
	}
	return modelResponse.Config{
		MinDurationSeconds:  model.MinDurationSeconds,
		MaxDurationSeconds:  model.MaxDurationSeconds,
		MaxReferenceImages:  model.MaxReferenceImages,
		MaxStoryboardFrames: model.MaxStoryboardFrames,
		ReplacementTypes:    []string{model.ReplacementProduct, model.ReplacementSubject, model.ReplacementScene},
		Models:              models, ModelCapabilities: capabilities, DefaultModel: defaultModel,
		FFmpegAvailable: mediaRuntimeErr == nil, FFmpegVersion: mediaTools.Version, FFmpegReason: mediaRuntimeReason,
	}, nil
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, actor Actor) (*model.Task, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("任务名称不能为空")
	}
	mediaURLs := append([]string{req.SourceVideoURL}, req.ReferenceImageURLs...)
	mediaURLs = append(mediaURLs, req.StoryboardFrameURLs...)
	if err := aiService.ValidateUserImageURLs(mediaURLs...); err != nil {
		return nil, fmt.Errorf("输入媒体地址不安全: %w", err)
	}
	generator, ok := aiService.ServiceGroupApp.AiVideoService.GetVideoGenerator(req.Model)
	if !ok {
		return nil, fmt.Errorf("视频模型不可用: %s", req.Model)
	}
	capability, supported := describeVideoModel(req.Model, generator)
	if !supported {
		return nil, fmt.Errorf("视频模型驱动尚未声明复刻能力: %s", req.Model)
	}
	normalizedResolution, err := normalizeResolutionSelection(capability, req.Resolution)
	if err != nil {
		return nil, err
	}
	req.Resolution = normalizedResolution
	if !capability.NativeReferenceVideo && capability.MaxStoryboardFrames > 1 && len(cappedUnique(req.StoryboardFrameURLs, capability.MaxStoryboardFrames)) < 2 {
		return nil, fmt.Errorf("模型 %s 不支持参考视频，至少需要 2 张来源关键帧做结构迁移", req.Model)
	}
	targetDuration := normalizedTargetDuration(capability, req.SourceDuration)
	childResolution := normalizedResolution
	if childResolution == "auto" {
		childResolution = ""
	}
	estimatedPoints := aiService.EstimateVideoPoints(req.Model, targetDuration, childResolution)
	outputResolution := capability.OutputResolution
	if outputResolution == "selected" {
		outputResolution = normalizedResolution
	}
	if outputResolution == "" {
		outputResolution = "模型自动"
	}
	plan := buildPlanForCapability(req, capability, targetDuration, outputResolution, estimatedPoints)
	planJSON, err := json.Marshal(plan)
	if err != nil {
		return nil, fmt.Errorf("序列化复刻计划失败: %w", err)
	}
	refsJSON, err := json.Marshal(req.ReferenceImageURLs)
	if err != nil {
		return nil, fmt.Errorf("序列化参考图失败: %w", err)
	}
	storyboardJSON, err := json.Marshal(req.StoryboardFrameURLs)
	if err != nil {
		return nil, fmt.Errorf("序列化来源关键帧失败: %w", err)
	}
	capabilityJSON, err := json.Marshal(capability)
	if err != nil {
		return nil, fmt.Errorf("序列化模型能力失败: %w", err)
	}
	now := time.Now()
	companyID, sourceOrgID := actor.CompanyID, actor.SourceOrgID
	task := &model.Task{
		OrgID: &companyID, SourceOrgID: &sourceOrgID, OwnerID: actor.UserID,
		Name: strings.TrimSpace(req.Name), Status: model.TaskStatusAwaitingConfirmation,
		ReplacementType: req.ReplacementType, SourceVideoURL: req.SourceVideoURL,
		SourceFilename: strings.TrimSpace(req.SourceFilename), SourceDuration: req.SourceDuration,
		SourceWidth: req.SourceWidth, SourceHeight: req.SourceHeight,
		ReferenceImageURLs: datatypes.JSON(refsJSON), StoryboardFrameURLs: datatypes.JSON(storyboardJSON), Brief: strings.TrimSpace(req.Brief),
		Model: req.Model, GenerationMode: capability.Mode, ModelCapability: datatypes.JSON(capabilityJSON),
		TargetDuration: targetDuration, Resolution: req.Resolution, PreserveAudio: req.PreserveAudio,
		Plan: datatypes.JSON(planJSON), PlanVersion: model.PlanVersion, QA: datatypes.JSON([]byte("{}")),
		QueueVersion: 1, StartedAt: &now,
	}
	err = global.GVA_DB.WithContext(ctx).Create(task).Error
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) ConfirmTask(ctx context.Context, req modelRequest.ConfirmTaskRequest, actor Actor) (*model.Task, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	confirmedPrompt := strings.TrimSpace(req.Prompt)
	if confirmedPrompt == "" {
		return nil, fmt.Errorf("确认提示词不能为空")
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockVideoCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND owner_id = ?", req.ID, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
			return taskLookupError(err)
		}
		if task.Status != model.TaskStatusAwaitingConfirmation {
			return fmt.Errorf("任务当前状态为 %s，不能重复确认", task.Status)
		}
		if err := ensureVideoTaskCapacity(tx, actor.CompanyID); err != nil {
			return err
		}
		now := time.Now()
		return tx.Model(&task).Updates(map[string]any{
			"status": model.TaskStatusGenerating, "confirmed_prompt": confirmedPrompt,
			"confirmed_at": &now, "error_message": "",
		}).Error
	}); err != nil {
		return nil, err
	}
	if task.SourceOrgID == nil || *task.SourceOrgID == 0 {
		s.failTask(task.ID, actor.CompanyID, "任务缺少来源组织标识")
		return nil, fmt.Errorf("任务缺少来源组织标识")
	}
	refs := make([]string, 0)
	if err := json.Unmarshal(task.ReferenceImageURLs, &refs); err != nil {
		s.failTask(task.ID, actor.CompanyID, "参考图数据损坏: "+err.Error())
		return nil, fmt.Errorf("参考图数据损坏: %w", err)
	}
	storyboard := make([]string, 0)
	if err := json.Unmarshal(task.StoryboardFrameURLs, &storyboard); err != nil {
		s.failTask(task.ID, actor.CompanyID, "来源关键帧数据损坏: "+err.Error())
		return nil, fmt.Errorf("来源关键帧数据损坏: %w", err)
	}
	generator, ok := aiService.ServiceGroupApp.AiVideoService.GetVideoGenerator(task.Model)
	if !ok {
		s.failTask(task.ID, actor.CompanyID, "视频模型当前不可用: "+task.Model)
		return nil, fmt.Errorf("视频模型当前不可用: %s", task.Model)
	}
	capability, supported := describeVideoModel(task.Model, generator)
	if !supported || capability.Mode != task.GenerationMode {
		s.failTask(task.ID, actor.CompanyID, "视频模型能力已变更，请重建任务")
		return nil, fmt.Errorf("视频模型能力已变更，请重建任务")
	}
	childRequest := buildChildVideoRequest(&task, confirmedPrompt, refs, storyboard, capability)
	child, err := aiService.ServiceGroupApp.AiVideoService.CreateAiVideo(childRequest, actor.UserID, *task.SourceOrgID)
	if err != nil {
		s.failTask(task.ID, actor.CompanyID, "创建视频生成子任务失败: "+err.Error())
		return nil, err
	}
	task.AiVideoID = &child.ID
	task.Status = model.TaskStatusGenerating
	if err := linkVideoChild(ctx, task.ID, actor.CompanyID, child.ID); err != nil {
		global.GVA_LOG.Error("关联已创建的视频生成子任务失败，父任务保持生成中以防重复计费", zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("aiVideoId", child.ID))
		notifyAsyncFailure(&task, "视频子任务关联失败", fmt.Sprintf("aiVideoId=%d %s", child.ID, err.Error()))
		return nil, fmt.Errorf("视频子任务已创建但关联写入失败；任务已保持生成中以防重复计费，请联系管理员续接: %w", err)
	}
	if err := updatePlanStage(&task, map[string]string{"confirmation": "completed", "generation": "running"}); err != nil {
		global.GVA_LOG.Warn("更新视频复刻生成阶段失败，继续监控已创建的付费子任务", zap.Error(err), zap.Uint("taskId", task.ID))
	}
	if err := enqueueMonitorWithRetry(&task, 0, 8*time.Second); err != nil {
		global.GVA_LOG.Error("视频任务监控入队失败，父任务保持生成中以防重复计费", zap.Error(err), zap.Uint("taskId", task.ID))
		notifyAsyncFailure(&task, "视频任务监控入队失败", err.Error())
		return nil, fmt.Errorf("视频子任务已创建但监控暂未入队；任务已保持生成中以防重复计费: %w", err)
	}
	return &task, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id uint, actor Actor) (modelResponse.TaskDetail, error) {
	if err := validateActor(actor); err != nil {
		return modelResponse.TaskDetail{}, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
		return modelResponse.TaskDetail{}, taskLookupError(err)
	}
	return modelResponse.TaskDetail{Task: task}, nil
}

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskSearch, actor Actor) ([]model.Task, int64, error) {
	if err := validateActor(actor); err != nil {
		return nil, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ?", actor.CompanyID)
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计视频复刻任务失败: %w", err)
	}
	list := make([]model.Task, 0)
	if err := db.Order("id DESC").Limit(req.PageSize).Offset((req.Page - 1) * req.PageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询视频复刻任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) RetryTask(ctx context.Context, id uint, actor Actor) (*model.Task, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
		return nil, taskLookupError(err)
	}
	if task.Status != model.TaskStatusFailed {
		return nil, fmt.Errorf("仅失败任务可重试")
	}
	if strings.TrimSpace(task.GeneratedVideoURL) != "" {
		updates := map[string]any{
			"status": model.TaskStatusFinalizing, "error_message": "", "finished_at": nil,
			"qa": datatypes.JSON([]byte("{}")), "queue_version": gorm.Expr("queue_version + 1"), "poll_attempt": 0,
		}
		if err := global.GVA_DB.WithContext(ctx).Model(&task).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("重置视频封装任务失败: %w", err)
		}
		if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
			return nil, taskLookupError(err)
		}
		if err := updatePlanStage(&task, map[string]string{"generation": "completed", "finalize": "running", "qa": "pending"}); err != nil {
			s.failTask(task.ID, actor.CompanyID, "更新封装重试阶段失败: "+err.Error())
			return nil, fmt.Errorf("更新封装重试阶段失败: %w", err)
		}
		if err := enqueueFinalizeForRetry(&task); err != nil {
			s.failTask(task.ID, actor.CompanyID, "视频封装重试入队失败: "+err.Error())
			notifyAsyncFailure(&task, "视频封装重试入队失败", err.Error())
			return nil, err
		}
		return &task, nil
	}
	if task.AiVideoID != nil && !hasTerminalGenerationFailure(task.ErrorMessage) {
		updates := map[string]any{
			"status": model.TaskStatusGenerating, "error_message": "", "finished_at": nil,
			"queue_version": gorm.Expr("queue_version + 1"), "poll_attempt": 0,
		}
		if err := global.GVA_DB.WithContext(ctx).Model(&task).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("恢复视频生成监控失败: %w", err)
		}
		if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
			return nil, taskLookupError(err)
		}
		if err := updatePlanStage(&task, map[string]string{"generation": "running", "finalize": "pending", "qa": "pending"}); err != nil {
			global.GVA_LOG.Warn("更新视频生成恢复阶段失败，继续复用既有付费子任务", zap.Error(err), zap.Uint("taskId", task.ID))
		}
		if err := enqueueMonitorForRetry(&task, 0, 2*time.Second); err != nil {
			notifyAsyncFailure(&task, "视频生成监控恢复失败", err.Error())
			return nil, fmt.Errorf("既有付费子任务已保留，但监控恢复失败: %w", err)
		}
		return &task, nil
	}
	updates := map[string]any{
		"status": model.TaskStatusAwaitingConfirmation, "error_message": "", "ai_video_id": nil,
		"generated_video_url": "", "final_video_url": "", "confirmed_at": nil,
		"confirmed_prompt": "", "finished_at": nil, "qa": datatypes.JSON([]byte("{}")),
		"queue_version": gorm.Expr("queue_version + 1"), "poll_attempt": 0,
	}
	if err := global.GVA_DB.WithContext(ctx).Model(&task).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("重置失败视频任务失败: %w", err)
	}
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
		return nil, taskLookupError(err)
	}
	if err := updatePlanStage(&task, map[string]string{
		"confirmation": "waiting", "generation": "pending", "finalize": "pending", "qa": "pending",
	}); err != nil {
		return nil, fmt.Errorf("重置复刻计划阶段失败: %w", err)
	}
	return &task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id uint, actor Actor) error {
	if err := validateActor(actor); err != nil {
		return err
	}
	res := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ? AND status IN ?", id, actor.CompanyID, actor.UserID,
		[]string{model.TaskStatusAwaitingConfirmation, model.TaskStatusSucceeded, model.TaskStatusFailed}).Delete(&model.Task{})
	if res.Error != nil {
		return fmt.Errorf("删除视频复刻任务失败: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("任务不存在、无权删除或仍在处理中")
	}
	return nil
}

func (s *TaskService) failTask(id, orgID uint, message string) {
	now := time.Now()
	updates := map[string]any{
		"status": model.TaskStatusFailed, "error_message": trimText(message, 1200), "finished_at": &now,
	}
	var task model.Task
	if err := global.GVA_DB.Where("id = ? AND org_id = ?", id, orgID).First(&task).Error; err == nil {
		var plan model.WorkflowPlan
		if json.Unmarshal(task.Plan, &plan) == nil {
			stageKey := map[string]string{
				model.TaskStatusAwaitingConfirmation: "confirmation",
				model.TaskStatusGenerating:           "generation",
				model.TaskStatusFinalizing:           "finalize",
			}[task.Status]
			for index := range plan.Stages {
				if plan.Stages[index].Key == stageKey {
					plan.Stages[index].Status = "failed"
					plan.Stages[index].Note = trimText(message, 240)
				}
			}
			if encoded, marshalErr := json.Marshal(plan); marshalErr == nil {
				updates["plan"] = encoded
			}
		}
	}
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND org_id = ?", id, orgID).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录视频复刻任务失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("companyId", orgID))
	}
}

func linkVideoChild(ctx context.Context, taskID, companyID, childID uint) error {
	linkCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		result := global.GVA_DB.WithContext(linkCtx).Model(&model.Task{}).
			Where("id = ? AND org_id = ? AND status = ?", taskID, companyID, model.TaskStatusGenerating).
			Updates(map[string]any{"ai_video_id": childID, "poll_attempt": 0})
		if result.Error == nil && result.RowsAffected == 1 {
			return nil
		}
		if result.Error != nil {
			lastErr = result.Error
		} else {
			lastErr = fmt.Errorf("父任务不存在或状态已变化")
		}
		time.Sleep(time.Duration(attempt+1) * 50 * time.Millisecond)
	}
	return lastErr
}

func enqueueMonitorWithRetry(task *model.Task, attempt int, delay time.Duration) error {
	var lastErr error
	for index := 0; index < 3; index++ {
		if err := enqueueMonitor(task, attempt, delay); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(time.Duration(index+1) * 50 * time.Millisecond)
	}
	return lastErr
}

func hasTerminalGenerationFailure(message string) bool {
	return strings.HasPrefix(message, "视频模型生成失败:") || strings.HasPrefix(message, "视频模型已完成但没有返回视频地址")
}

func taskLookupError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("任务不存在或无权访问")
	}
	return err
}

func trimText(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}

func isSeedance2Model(name string) bool {
	normalized := strings.ToLower(strings.TrimSpace(name))
	return strings.Contains(normalized, "seedance-2") || strings.Contains(normalized, "seedance2")
}
