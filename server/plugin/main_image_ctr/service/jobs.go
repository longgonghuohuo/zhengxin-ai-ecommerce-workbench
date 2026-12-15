package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
	"go.uber.org/zap"
)

const (
	AnalyzeTaskType  = "main-image-ctr:analyze"
	GenerateTaskType = "main-image-ctr:generate"
	workerQueue      = "default"
	maxWorkerRetries = 3
)

type asyncPayload struct {
	ID uint `json:"id"`
}

func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，main_image_ctr 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(AnalyzeTaskType, Service.Analyzer.HandleAnalyzeTask)
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, Service.Generation.HandleGenerateTask)
	return recoverQueuedJobs()
}

func enqueueAnalysisTask(task *model.Task) error {
	if task == nil || task.ID == 0 || task.OrgID == nil {
		return fmt.Errorf("诊断任务标识无效")
	}
	return enqueueAsync(AnalyzeTaskType, task.ID, task.QueueVersion, *task.OrgID)
}

func enqueueGenerationTask(generation *model.Generation) error {
	if generation == nil || generation.ID == 0 || generation.OrgID == nil {
		return fmt.Errorf("生图任务标识无效")
	}
	return enqueueAsync(GenerateTaskType, generation.ID, generation.QueueVersion, *generation.OrgID)
}

func enqueueAsync(taskType string, id uint, version int, orgID uint) error {
	payload, err := json.Marshal(asyncPayload{ID: id})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, id, version)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(taskType, payload),
		asynq.TaskID(taskID), asynq.Queue(workerQueue), asynq.MaxRetry(maxWorkerRetries),
		asynq.Timeout(5*time.Minute),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		// 同 ID 已在队列属正常幂等;但若旧任务停在 archived 集合,这里是唯一的排查线索
		global.GVA_LOG.Info("main_image_ctr 任务已存在,跳过重复入队",
			zap.String("asynqTaskId", taskID))
		return nil
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

func recoverQueuedJobs() error {
	recoveryErrors := make([]error, 0)
	tasks := make([]model.Task, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{model.StatusQueued, model.StatusBillingFailed}).Find(&tasks).Error; err != nil {
		return fmt.Errorf("恢复诊断任务查询失败: %w", err)
	}
	for index := range tasks {
		if err := enqueueAnalysisTask(&tasks[index]); err != nil {
			global.GVA_LOG.Error("恢复诊断任务入队失败", zap.Error(err), zap.Uint("taskId", tasks[index].ID))
			notifyFailure("主图 CTR 诊断任务恢复失败", fmt.Sprintf("taskId=%d error=%s", tasks[index].ID, safeError(err)), fmt.Sprintf("main-image-ctr:recover-analysis:%d", tasks[index].ID))
			recoveryErrors = append(recoveryErrors, err)
		}
	}
	generations := make([]model.Generation, 0)
	if err := global.GVA_DB.Where("status IN ?", []string{model.StatusQueued, model.StatusBillingFailed}).Find(&generations).Error; err != nil {
		return fmt.Errorf("恢复生图任务查询失败: %w", err)
	}
	for index := range generations {
		if err := enqueueGenerationTask(&generations[index]); err != nil {
			global.GVA_LOG.Error("恢复生图任务入队失败", zap.Error(err), zap.Uint("generationId", generations[index].ID))
			notifyFailure("主图 CTR 生图任务恢复失败", fmt.Sprintf("generationId=%d error=%s", generations[index].ID, safeError(err)), fmt.Sprintf("main-image-ctr:recover-generation:%d", generations[index].ID))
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

func markTaskEnqueueFailed(id, orgID uint, cause error) {
	message := safeError(cause)
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ? AND org_id = ?", id, orgID).
		Updates(map[string]any{"status": model.StatusFailed, "error_message": message}).Error; err != nil {
		global.GVA_LOG.Error("记录诊断入队失败状态失败", zap.Error(err), zap.Uint("taskId", id), zap.Uint("orgId", orgID))
	}
}

// secretPatterns 上游错误体可能回显 API Key / Bearer / URL userinfo,入库或告警前统一打码。
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:sk|pk|key)-[A-Za-z0-9_\-]{8,}`),
	regexp.MustCompile(`(?i)\b(?:api[_-]?key|authorization|token)["':=\s]+[A-Za-z0-9._\-]{12,}`),
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]{8,}`),
	regexp.MustCompile(`://[^/\s:@]+:[^/\s@]+@`),
}

// safeError 脱敏 + 洗非法 UTF-8 + 按字符截断。
// 直接 message[:900] 会把多字节中文切成非法字节序列,PostgreSQL 会拒写 error_message,
// 导致失败状态永远落不了库。
func safeError(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	for _, pattern := range secretPatterns {
		message = pattern.ReplaceAllString(message, "[REDACTED]")
	}
	return trimText(strings.ToValidUTF8(message, "�"), 900)
}

// SanitizeError 给依赖主图能力的业务插件复用同一套密钥脱敏规则。
func SanitizeError(err error) string {
	return safeError(err)
}
