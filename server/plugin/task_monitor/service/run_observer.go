package service

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	notification "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/constant"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RegisterRunObserver 在共享的 GVA_ASYNQ_MUX 上挂一个中间件，记录任务执行报错。
//
// asynq ServeMux.Use 是带锁并发安全的（Handler() 每次 RLock 重新应用中间件链），
// 因此可以在插件 Register 阶段（晚于 Tasker）安全挂载，立即对后续任务生效，无需改核心。
// 覆盖全进程所有插件的任务（它们共用同一个 mux）。
func RegisterRunObserver() {
	if global.GVA_ASYNQ_MUX == nil {
		global.GVA_LOG.Warn("task_monitor: asynq mux 未初始化，任务报错记录不可用")
		return
	}

	global.GVA_ASYNQ_MUX.Use(func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) (err error) {
			defer func() {
				if r := recover(); r != nil {
					msg := fmt.Sprintf("panic: %v", r)
					recordTaskFailure(t, msg)
					// panic 视为最终失败，立即告警。
					alertTaskFailure(t, msg)
					panic(r) // 交回核心的 panic-recovery 中间件处理
				}
				if err != nil {
					recordTaskFailure(t, err.Error())
					// 仅在重试耗尽（即将进死信）的最终失败那次告警，避免每次重试都打扰。
					if isFinalAttempt(ctx) {
						alertTaskFailure(t, err.Error())
					}
				}
			}()
			err = next.ProcessTask(ctx, t)
			return err
		})
	})
	global.GVA_LOG.Info("task_monitor: 任务报错记录中间件已挂载")
}

// recordTaskFailure best-effort upsert 一条「该 task type 最近报错」记录，失败计数 +1。
func recordTaskFailure(t *asynq.Task, errMsg string) {
	if global.GVA_DB == nil || t == nil {
		return
	}
	taskType := t.Type()
	if taskType == "" {
		return
	}
	meta := constant.Lookup(taskType)
	now := time.Now()
	errMsg = taskDiagnostic(errMsg, taskType)

	rec := model.TaskError{
		TaskType:    taskType,
		Queue:       meta.DefaultQueue,
		Plugin:      meta.Plugin,
		LastError:   truncateErr(errMsg),
		LastErrorAt: &now,
		FailCount:   1,
	}
	if err := global.GVA_DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "task_type"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"plugin":        meta.Plugin,
			"last_error":    rec.LastError,
			"last_error_at": now,
			"fail_count":    gorm.Expr("task_monitor_task_errors.fail_count + 1"),
			"updated_at":    now,
		}),
	}).Create(&rec).Error; err != nil {
		global.GVA_LOG.Warn("task_monitor: 记录任务报错失败", zap.String("type", taskType), zap.Error(err))
	}
}

// truncateErr 限制单条报错长度，避免超长堆栈塞爆字段。
func truncateErr(s string) string {
	const max = 2000
	if len(s) > max {
		return s[:max] + "...(truncated)"
	}
	return s
}

// isFinalAttempt 判断当前这次执行是否为「重试耗尽、即将进死信」的最终失败。
//
// asynq 在 ctx 注入了 retryCount（已重试次数，从 0 开始）和 maxRetry（最大重试次数）。
// 当 retryCount >= maxRetry 时，本次失败后不会再重试，即最终失败——只有这一次才告警。
// 取不到计数（非 asynq 处理上下文）时保守按最终失败处理，避免漏告警。
func isFinalAttempt(ctx context.Context) bool {
	retryCount, ok1 := asynq.GetRetryCount(ctx)
	maxRetry, ok2 := asynq.GetMaxRetry(ctx)
	if !ok1 || !ok2 {
		return true
	}
	return retryCount >= maxRetry
}

// alertTaskFailure 在最终失败时异步推送通知（best-effort）。
//
// 行为由 DB 中的 task_monitor_alert_config 单行配置决定（读 loadResolvedAlertConfig，
// 读取失败时保守兜底为「告警开启、发所有渠道、600s」避免漏告警）：
//   - 总开关 Enabled 为 false：直接不告警；
//   - taskType 命中 ExcludeTypes：不告警；
//   - DedupWindowSec 用配置值（<=0 已在加载处兜底 600）；
//   - ChannelNames 定向渠道（空 = notification 那边发所有启用渠道）。
//
// 走 goroutine + recover，不阻塞、不影响任务返回值；带 DedupKey（task_fail:{type}），
// 同类型任务在窗口内只告警一次。单向依赖 notification service 包。
func alertTaskFailure(t *asynq.Task, errMsg string) {
	if t == nil {
		return
	}
	taskType := t.Type()
	if taskType == "" {
		return
	}

	cfg := loadResolvedAlertConfig()
	if !cfg.Enabled {
		return
	}
	if cfg.ExcludeTypes[taskType] {
		return
	}

	meta := constant.Lookup(taskType)
	errMsg = taskDiagnostic(errMsg, taskType)
	title := "任务执行失败"
	content := fmt.Sprintf(
		"任务类型: %s\n中文名: %s\n队列: %s\n错误: %s",
		taskType, meta.Name, meta.DefaultQueue, truncateErr(errMsg),
	)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				global.GVA_LOG.Error("task_monitor: 任务失败告警 goroutine panic recovered",
					zap.Any("recover", r))
			}
		}()
		in := notification.SendInput{
			Title:          title,
			Content:        content,
			Level:          "error",
			DedupKey:       "task_fail:" + taskType,
			DedupWindowSec: cfg.DedupWindowSec,
		}
		// 优先定向渠道ID；旧配置只有渠道名时兜底；都空=发所有启用渠道。
		if len(cfg.ChannelIDs) > 0 {
			in.ChannelIDs = cfg.ChannelIDs
		} else {
			in.ChannelNames = cfg.ChannelNames
		}
		_, _ = notification.GetNotificationService().Send(in)
	}()
}
