package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	"go.uber.org/zap"
)

const (
	// 只剩进料解析一个异步任务：拆解与生图都由「爆款主图裂变」负责。
	ParseIntakeTaskType = "promo-image-experiment:parse-intake"

	workerQueue      = "default"
	maxWorkerRetries = 3
)

type asyncPayload struct {
	ID uint `json:"id"`
}

// RegisterJobs 注册三个异步处理器，并把中断在队列里的任务捞回来重投。
func RegisterJobs() error {
	if global.GVA_DB == nil || global.GVA_ASYNQ_MUX == nil || global.GVA_ASYNQ_CLIENT == nil {
		return errors.New("数据库或 Redis/Asynq 未初始化，promo_image_experiment 任务处理器未注册")
	}
	global.GVA_ASYNQ_MUX.HandleFunc(ParseIntakeTaskType, Service.IntakeService.HandleParseTask)
	return recoverQueuedJobs()
}

func enqueueAsync(taskType string, id uint, version int, orgID uint, timeout time.Duration) error {
	if id == 0 || orgID == 0 {
		return fmt.Errorf("异步任务标识无效: type=%s id=%d orgId=%d", taskType, id, orgID)
	}
	payload, err := json.Marshal(asyncPayload{ID: id})
	if err != nil {
		return fmt.Errorf("序列化异步任务失败: %w", err)
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		return errors.New("Redis/Asynq 未初始化")
	}
	taskID := fmt.Sprintf("%s:%d:%d:%d", taskType, orgID, id, version)
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(
		asynq.NewTask(taskType, payload), asynq.TaskID(taskID), asynq.Queue(workerQueue),
		asynq.MaxRetry(maxWorkerRetries), asynq.Timeout(timeout),
	)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil // 同一版本已在队列里，属幂等命中
	}
	if err != nil {
		return fmt.Errorf("异步任务入队失败: type=%s id=%d: %w", taskType, id, err)
	}
	return nil
}

// recoverQueuedJobs 进程重启后把还停在中间态的任务重新投递，
// 否则这些任务会永远停在「解析中」「生成中」，而没有任何人会发现。
func recoverQueuedJobs() error {
	failures := make([]error, 0)

	// 只取重投需要的三列。Intake.RawFile 是 bytea，可能是上百兆的原始表格，
	// 用 Find 全字段捞会在启动时把它们全读进内存。
	intakes := make([]model.Intake, 0)
	if err := global.GVA_DB.Model(&model.Intake{}).
		Select("id", "org_id", "queue_version").
		Where("status = ?", model.IntakeStatusParsing).Find(&intakes).Error; err != nil {
		return fmt.Errorf("恢复进料解析任务查询失败: %w", err)
	}
	for i := range intakes {
		if intakes[i].OrgID == nil {
			continue
		}
		if err := enqueueAsync(ParseIntakeTaskType, intakes[i].ID, intakes[i].QueueVersion, *intakes[i].OrgID, 6*time.Minute); err != nil {
			failures = append(failures, err)
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("恢复未完成任务失败 %d 项: %w", len(failures), errors.Join(failures...))
	}
	return nil
}

// notifyFailure 无人值守链路失败必须有人知道。
// DedupKey + 窗口用来防止同一个任务反复重试把告警刷屏。
func notifyFailure(title, content, dedupKey string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: dedupKey, DedupWindowSec: 600,
		}); err != nil {
			logError("发送告警失败", zap.String("dedupKey", dedupKey), zap.String("error", err.Error()))
		}
	}()
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	return truncate(err.Error(), 900)
}
