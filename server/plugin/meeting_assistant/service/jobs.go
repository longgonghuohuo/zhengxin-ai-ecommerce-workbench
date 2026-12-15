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
	knowledgeUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	PrepareTaskType  = "meeting-assistant:prepare"
	GenerateTaskType = "meeting-assistant:generate"
	workerQueue      = "default"
	maxWorkerRetries = 3
	// asynqTaskTimeout 单次执行上限：90 分钟录音的火山 AUC 转写含轮询可能耗时较长，放宽到 20 分钟。
	asynqTaskTimeout = 20 * time.Minute
)

// asyncPayload 记录 ID + 入队版本：worker 领取时校验版本，作废重试/恢复后仍滞留在 Redis 的旧投递。
type asyncPayload struct {
	ID           uint `json:"id"`
	QueueVersion int  `json:"queueVersion"`
}

// RegisterJobs 注册 asynq 处理器并恢复崩溃前处于 transcribing/generating 的滞留记录。
func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化，meeting_assistant 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(PrepareTaskType, HandlePrepareTask)
	global.GVA_ASYNQ_MUX.HandleFunc(GenerateTaskType, HandleGenerateTask)
	return recoverStalledMinutes()
}

// enqueueMinutesTask 入队。幂等 TaskID 含 orgID + minutesID + queueVersion，重复入队直接吞掉冲突。
func enqueueMinutesTask(taskType string, record *model.MeetingMinutes) error {
	if record == nil || record.ID == 0 {
		return fmt.Errorf("会议纪要记录标识无效")
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return fmt.Errorf("Redis/Asynq 未初始化")
	}
	payload, err := json.Marshal(asyncPayload{ID: record.ID, QueueVersion: record.QueueVersion})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	orgID := uint(0)
	if record.OrgID != nil {
		orgID = *record.OrgID
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, record.ID, record.QueueVersion)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(taskType, payload),
		asynq.TaskID(taskID), asynq.Queue(workerQueue), asynq.MaxRetry(maxWorkerRetries),
		asynq.Timeout(asynqTaskTimeout),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s minutesID=%d: %w", taskType, record.ID, err)
	}
	return nil
}

// recoverStalledMinutes 崩溃恢复：transcribing/generating 的滞留记录递增 queueVersion 后重新入队
// （避免沿用崩溃前仍被 Redis 占用的 TaskID）；入队失败则落对应失败态并告警。
func recoverStalledMinutes() error {
	stalled := make([]model.MeetingMinutes, 0)
	if err := global.GVA_DB.
		Where("status IN ?", []string{model.StatusTranscribing, model.StatusGenerating}).
		Find(&stalled).Error; err != nil {
		return fmt.Errorf("恢复会议纪要滞留任务查询失败: %w", err)
	}
	recoveryErrors := make([]error, 0)
	for index := range stalled {
		record, run, err := bumpStalledMinutesVersion(stalled[index].ID)
		if err != nil {
			recoveryErrors = append(recoveryErrors, err)
			continue
		}
		if !run {
			continue
		}

		taskType := PrepareTaskType
		failedStatus := model.StatusTranscribeFailed
		if record.Status == model.StatusGenerating {
			taskType = GenerateTaskType
			failedStatus = model.StatusGenerateFailed
		}
		if err := enqueueMinutesTask(taskType, record); err != nil {
			global.GVA_LOG.Error("恢复会议纪要任务入队失败", zap.Error(err),
				zap.Uint("minutesID", record.ID), zap.String("type", taskType))
			markMinutesFailed(record, failedStatus, err)
			notifyFailure("会议助理任务恢复失败",
				fmt.Sprintf("minutesID=%d type=%s error=%s", record.ID, taskType, safeError(err)),
				fmt.Sprintf("meeting-assistant:recover:%d", record.ID))
			recoveryErrors = append(recoveryErrors, err)
		}
	}
	return errors.Join(recoveryErrors...)
}

// bumpStalledMinutesVersion 锁行事务内递增滞留记录的 queue_version，返回（锁定后的最新记录, 是否需要恢复入队）。
// 「读 → 递增 → 入队」若不加行锁，会与 RetryTranscribeMeeting 等重试事务并发交错丢失版本写入，
// 造成 Redis 里 payload 版本超前于库内版本的孤儿任务，记录永久卡在进行中（2026-08-26 生产事故）。
// 行锁 + 版本守护把恢复与重试串行化；锁到后状态已流转（含被重试事务抢先重发）则跳过，事务提交后才允许入队。
func bumpStalledMinutesVersion(minutesID uint) (*model.MeetingMinutes, bool, error) {
	var record model.MeetingMinutes
	run := false
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", minutesID).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				global.GVA_LOG.Warn("恢复会议纪要任务跳过：记录已删除", zap.Uint("minutesID", minutesID))
				return nil
			}
			return fmt.Errorf("锁定滞留会议纪要记录失败: minutesID=%d: %w", minutesID, err)
		}
		if record.Status != model.StatusTranscribing && record.Status != model.StatusGenerating {
			global.GVA_LOG.Warn("恢复会议纪要任务跳过：记录状态已变更",
				zap.Uint("minutesID", record.ID), zap.String("status", record.Status))
			return nil
		}
		res := tx.Model(&model.MeetingMinutes{}).
			Where("id = ? AND queue_version = ?", record.ID, record.QueueVersion).
			Update("queue_version", record.QueueVersion+1)
		if res.Error != nil {
			return fmt.Errorf("递增会议纪要入队版本失败: minutesID=%d: %w", record.ID, res.Error)
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("递增会议纪要入队版本失败: 记录已变更 minutesID=%d", record.ID)
		}
		record.QueueVersion++
		run = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return &record, run, nil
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

// claimMinutes SELECT FOR UPDATE 领取：状态或入队版本对不上（记录被删/被重试替代/已流转）就跳过，
// 避免旧投递与新任务并发处理同一条记录。
func claimMinutes(ctx context.Context, payload asyncPayload, expectedStatus string) (*model.MeetingMinutes, bool, error) {
	var record model.MeetingMinutes
	run := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", payload.ID).First(&record).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				global.GVA_LOG.Warn("会议纪要记录不存在，任务作废",
					zap.Uint("minutesID", payload.ID), zap.String("expectedStatus", expectedStatus))
				return nil
			}
			return fmt.Errorf("领取会议纪要任务失败: minutesID=%d: %w", payload.ID, err)
		}
		if record.Status != expectedStatus || record.QueueVersion != payload.QueueVersion {
			// payload 版本超前于库内版本是「不可能状态」：说明恢复/重试的版本写入曾丢失，
			// 库内版本对应的任务在 Redis 里已不存在，记录若停在进行中会永久卡死，需自愈。
			if payload.QueueVersion > record.QueueVersion {
				return healOrphanedMinutes(tx, &record, payload, expectedStatus)
			}
			// payload 版本落后（记录被重试替代/已流转）：旧投递正常作废。
			global.GVA_LOG.Warn("会议纪要任务已过期，跳过",
				zap.Uint("minutesID", record.ID), zap.String("status", record.Status),
				zap.String("expectedStatus", expectedStatus),
				zap.Int("queueVersion", record.QueueVersion), zap.Int("payloadQueueVersion", payload.QueueVersion))
			return nil
		}
		run = true
		return nil
	})
	return &record, run, err
}

// healOrphanedMinutes 自愈无有效任务的卡死记录：payload 版本超前于库内版本时，
// 若记录仍停在 transcribing/generating，则不再有任何投递能通过版本校验处理它（UI 永久转圈），
// 在已锁行的 claim 事务内按当前状态落对应失败态（版本守护防再竞态），让用户可在页面重试。
// 已流转到其它状态的记录不卡死，维持 Warn 跳过。恒返回 nil：自愈后本次投递照常作废。
func healOrphanedMinutes(tx *gorm.DB, record *model.MeetingMinutes, payload asyncPayload, expectedStatus string) error {
	var failedStatus string
	switch record.Status {
	case model.StatusTranscribing:
		failedStatus = model.StatusTranscribeFailed
	case model.StatusGenerating:
		failedStatus = model.StatusGenerateFailed
	default:
		global.GVA_LOG.Warn("会议纪要任务 payload 版本超前但记录已流转，跳过",
			zap.Uint("minutesID", record.ID), zap.String("status", record.Status),
			zap.String("expectedStatus", expectedStatus),
			zap.Int("queueVersion", record.QueueVersion), zap.Int("payloadQueueVersion", payload.QueueVersion))
		return nil
	}
	global.GVA_LOG.Error("会议纪要任务版本状态不一致（payload 版本超前于库内版本），自动恢复为失败态",
		zap.Uint("minutesID", record.ID), zap.String("status", record.Status),
		zap.String("expectedStatus", expectedStatus),
		zap.Int("queueVersion", record.QueueVersion), zap.Int("payloadQueueVersion", payload.QueueVersion))
	res := tx.Model(&model.MeetingMinutes{}).
		Where("id = ? AND queue_version = ?", record.ID, record.QueueVersion).
		Updates(map[string]any{
			"status":        failedStatus,
			"error_message": "任务版本状态不一致，已自动恢复为失败态，可重试",
		})
	if res.Error != nil {
		return fmt.Errorf("自愈会议纪要卡死记录失败: minutesID=%d: %w", record.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		global.GVA_LOG.Warn("自愈会议纪要卡死记录未写入（记录已被并发变更）",
			zap.Uint("minutesID", record.ID), zap.Int("queueVersion", record.QueueVersion))
		return nil
	}
	notifyFailure("会议纪要任务版本不一致已自愈",
		fmt.Sprintf("minutesID=%d status=%s queueVersion=%d payloadQueueVersion=%d 已落 %s，用户可重试",
			record.ID, record.Status, record.QueueVersion, payload.QueueVersion, failedStatus),
		fmt.Sprintf("meeting-assistant:heal:%d", record.ID))
	return nil
}

// HandlePrepareTask 转写 worker：file → File2Markdown 提取，recording → 火山 ASR（含计费）。
func HandlePrepareTask(ctx context.Context, asynqTask *asynq.Task) error {
	payload, err := decodeAsyncPayload(asynqTask)
	if err != nil {
		return err
	}
	record, run, err := claimMinutes(ctx, payload, model.StatusTranscribing)
	if err != nil {
		return err
	}
	if !run {
		return nil
	}
	if err := runPrepare(ctx, record); err != nil {
		markWorkerFailure(ctx, record, model.StatusTranscribing, model.StatusTranscribeFailed,
			"会议纪要转写失败", err)
		return err
	}
	return nil
}

func runPrepare(ctx context.Context, record *model.MeetingMinutes) error {
	transcript, err := transcribeSource(ctx, record)
	if err != nil {
		return err
	}
	if strings.TrimSpace(transcript) == "" {
		return fmt.Errorf("转写结果为空: minutesID=%d", record.ID)
	}

	res := global.GVA_DB.WithContext(ctx).Model(&model.MeetingMinutes{}).
		Where("id = ? AND status = ? AND queue_version = ?",
			record.ID, model.StatusTranscribing, record.QueueVersion).
		Updates(map[string]any{
			"transcript": transcript, "status": model.StatusTranscribed, "error_message": "",
		})
	if res.Error != nil {
		// 瞬时 DB 错误：返回 error 交给 asynq 重试。
		return fmt.Errorf("写入转写结果失败: minutesID=%d: %w", record.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		// 版本围栏失效（记录被删除/被重试替代/状态已流转）：按终态跳过，不返回 error，
		// 否则 asynq 重试会重新转写并重复扣费。已扣费但结果未落库的崩溃窗口属底座既有行为。
		global.GVA_LOG.Warn("转写结果落库被版本围栏拦截，按终态跳过",
			zap.Uint("minutesID", record.ID), zap.Int("queueVersion", record.QueueVersion))
		return nil
	}

	// 转写完自动入队生成，减少用户等待。失败不回滚转写成果：
	// chainGenerate 内部已落 generate_failed + 告警，用户可在页面手动重新生成。
	if err := chainGenerate(ctx, record.ID); err != nil {
		global.GVA_LOG.Error("转写完成后自动发起生成失败", zap.Error(err), zap.Uint("minutesID", record.ID))
	}
	return nil
}

// transcribeSource 按来源类型取回会议文字。
func transcribeSource(ctx context.Context, record *model.MeetingMinutes) (string, error) {
	fileURL := strings.TrimSpace(record.SourceFileURL)
	switch record.SourceType {
	case model.SourceTypeFile:
		if fileURL == "" {
			return "", fmt.Errorf("文稿文件 URL 为空: minutesID=%d", record.ID)
		}
		markdown, _, err := knowledgeUtils.File2Markdown(ctx, fileURL)
		if err != nil {
			return "", fmt.Errorf("提取文稿内容失败: %w", err)
		}
		return markdown, nil
	case model.SourceTypeRecording:
		if fileURL == "" {
			return "", fmt.Errorf("录音文件 URL 为空: minutesID=%d", record.ID)
		}
		orgID := uint(0)
		if record.OrgID != nil {
			orgID = *record.OrgID
		}
		// 计费口径：durationSecHint 固定传 0，强制 asr_billing 按转写分句时间轴在服务端实算时长，
		// 不信任前端可伪造的 AudioDurationSec（该字段仅作 UI 展示，不参与计费）。
		billingCtx := mmService.WithASRBilling(ctx, orgID, record.CreatedBy, 0,
			fmt.Sprintf("会议助理录音转写 minutesID=%d", record.ID))
		text, err := mmService.AsrService{}.TranscribeURL(billingCtx, fileURL)
		if err != nil {
			return "", fmt.Errorf("录音转写失败: %w", err)
		}
		return text, nil
	default:
		return "", fmt.Errorf("来源类型不需要转写: minutesID=%d sourceType=%s", record.ID, record.SourceType)
	}
}

// chainGenerate 转写成功后的自动生成：仅允许从 transcribed 流转（状态已变更属良性跳过，不算错误），
// 入队失败落 generate_failed 并告警。
func chainGenerate(ctx context.Context, minutesID uint) error {
	var record model.MeetingMinutes
	skip := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", minutesID).First(&record).Error; err != nil {
			return fmt.Errorf("锁定会议纪要记录失败: minutesID=%d: %w", minutesID, err)
		}
		if record.Status != model.StatusTranscribed {
			global.GVA_LOG.Warn("自动生成跳过：记录状态已变更",
				zap.Uint("minutesID", minutesID), zap.String("status", record.Status))
			skip = true
			return nil
		}
		return applyGeneratingTransition(tx, &record)
	})
	if err != nil {
		return err
	}
	if skip {
		return nil
	}
	if err := enqueueMinutesTask(GenerateTaskType, &record); err != nil {
		markMinutesFailed(&record, model.StatusGenerateFailed, err)
		notifyFailure("会议纪要生成任务入队失败",
			fmt.Sprintf("minutesID=%d error=%s", record.ID, safeError(err)),
			fmt.Sprintf("meeting-assistant:enqueue:%d", record.ID))
		return err
	}
	return nil
}

// applyGeneratingTransition 在已锁行的事务内置 generating、清错误并递增 queue_version（同步更新内存记录）。
func applyGeneratingTransition(tx *gorm.DB, record *model.MeetingMinutes) error {
	res := tx.Model(&model.MeetingMinutes{}).
		Where("id = ? AND queue_version = ?", record.ID, record.QueueVersion).
		Updates(map[string]any{
			"status": model.StatusGenerating, "error_message": "", "queue_version": record.QueueVersion + 1,
		})
	if res.Error != nil {
		return fmt.Errorf("更新会议纪要为生成中失败: minutesID=%d: %w", record.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("更新会议纪要为生成中失败: 记录已变更 minutesID=%d", record.ID)
	}
	record.Status = model.StatusGenerating
	record.ErrorMessage = ""
	record.QueueVersion++
	return nil
}

// HandleGenerateTask 纪要生成 worker：Transcript → LLM → MinutesMD（空标题从纪要首行回填）。
func HandleGenerateTask(ctx context.Context, asynqTask *asynq.Task) error {
	payload, err := decodeAsyncPayload(asynqTask)
	if err != nil {
		return err
	}
	record, run, err := claimMinutes(ctx, payload, model.StatusGenerating)
	if err != nil {
		return err
	}
	if !run {
		return nil
	}
	if err := runGenerate(ctx, record); err != nil {
		markWorkerFailure(ctx, record, model.StatusGenerating, model.StatusGenerateFailed,
			"会议纪要生成失败", err)
		return err
	}
	return nil
}

func runGenerate(ctx context.Context, record *model.MeetingMinutes) error {
	transcript := strings.TrimSpace(record.Transcript)
	if transcript == "" {
		return fmt.Errorf("转写内容为空，无法生成纪要: minutesID=%d", record.ID)
	}
	minutesMD, err := GenerateMeetingMinutesMD(ctx, transcript)
	if err != nil {
		return err
	}

	updates := map[string]any{
		"minutes_md": minutesMD, "status": model.StatusCompleted, "error_message": "",
	}
	if strings.TrimSpace(record.Title) == "" {
		if title := parseMinutesTitle(minutesMD); title != "" {
			updates["title"] = title
		}
	}
	res := global.GVA_DB.WithContext(ctx).Model(&model.MeetingMinutes{}).
		Where("id = ? AND status = ? AND queue_version = ?",
			record.ID, model.StatusGenerating, record.QueueVersion).
		Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("写入会议纪要失败: minutesID=%d: %w", record.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("写入会议纪要失败: 记录状态已变更 minutesID=%d", record.ID)
	}
	return nil
}

// markWorkerFailure worker 失败留痕：还有重试次数就保持进行中状态、只更新最近错误（asynq 会自动重试）；
// 终次失败落对应失败态并告警（带 DedupKey 防风暴）。
func markWorkerFailure(ctx context.Context, record *model.MeetingMinutes, runningStatus, failedStatus, title string, cause error) {
	global.GVA_LOG.Error(title, zap.Error(cause),
		zap.Uint("minutesID", record.ID), zap.String("sourceType", record.SourceType))
	if shouldRetry(ctx) {
		if err := global.GVA_DB.Model(&model.MeetingMinutes{}).
			Where("id = ? AND status = ? AND queue_version = ?", record.ID, runningStatus, record.QueueVersion).
			Update("error_message", safeError(cause)).Error; err != nil {
			global.GVA_LOG.Error("记录会议纪要重试中错误信息失败", zap.Error(err), zap.Uint("minutesID", record.ID))
		}
		return
	}
	markMinutesFailed(record, failedStatus, cause)
	orgID := uint(0)
	if record.OrgID != nil {
		orgID = *record.OrgID
	}
	notifyFailure(title,
		fmt.Sprintf("minutesID=%d orgID=%d sourceType=%s error=%s",
			record.ID, orgID, record.SourceType, safeError(cause)),
		fmt.Sprintf("meeting-assistant:%s:%d", failedStatus, record.ID))
}

// markMinutesFailed 把记录落到失败态并写入真实错误（按 id+queue_version 守护，不覆盖已被重试替代的新任务）。
func markMinutesFailed(record *model.MeetingMinutes, failedStatus string, cause error) {
	res := global.GVA_DB.Model(&model.MeetingMinutes{}).
		Where("id = ? AND queue_version = ?", record.ID, record.QueueVersion).
		Updates(map[string]any{"status": failedStatus, "error_message": safeError(cause)})
	if res.Error != nil {
		global.GVA_LOG.Error("记录会议纪要失败状态失败", zap.Error(res.Error),
			zap.Uint("minutesID", record.ID), zap.String("failedStatus", failedStatus))
		return
	}
	if res.RowsAffected == 0 {
		global.GVA_LOG.Warn("会议纪要失败状态未写入（记录已变更或删除）",
			zap.Uint("minutesID", record.ID), zap.String("failedStatus", failedStatus))
	}
}

func shouldRetry(ctx context.Context) bool {
	retryCount, okRetry := asynq.GetRetryCount(ctx)
	maxRetry, okMax := asynq.GetMaxRetry(ctx)
	return !okRetry || !okMax || retryCount < maxRetry
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	// 按 rune 截断：字节截断会把多字节中文切出非法 UTF-8，PG 拒写导致失败态本身写不进去。
	runes := []rune(err.Error())
	if len(runes) > 900 {
		return string(runes[:900]) + "..."
	}
	return string(runes)
}

func notifyFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送 meeting_assistant 告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
