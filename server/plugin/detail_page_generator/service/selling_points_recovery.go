package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	orgModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

const (
	SellingPointsRecoveryTaskType = "detail-page-generator:recover-selling-points"
	sellingPointsRecoveryAge      = 15 * time.Minute
	sellingPointsRecoveryTimeout  = time.Minute
	sellingPointsRecoveryLimit    = 100
	sellingPointsReservationKey   = "selling_points:"
)

func registerSellingPointsRecovery() error {
	if global.GVA_ASYNQ_SCHEDULER == nil {
		err := fmt.Errorf("Asynq 调度器未初始化，AI 帮写费用恢复任务未注册")
		reportSellingPointsRecoveryError(err)
		return err
	}
	global.GVA_ASYNQ_MUX.HandleFunc(SellingPointsRecoveryTaskType, func(ctx context.Context, _ *asynq.Task) error {
		return runSellingPointsRecovery(ctx)
	})
	if _, err := global.GVA_ASYNQ_SCHEDULER.Register("*/5 * * * *", asynq.NewTask(SellingPointsRecoveryTaskType, nil),
		asynq.Queue(workerQueue), asynq.MaxRetry(0), asynq.Timeout(90*time.Second), asynq.Unique(4*time.Minute)); err != nil {
		err = fmt.Errorf("注册 AI 帮写费用恢复定时任务失败: %w", err)
		reportSellingPointsRecoveryError(err)
		return err
	}
	// Startup recovery has the same bounded work and timeout as a scheduled run.
	return runSellingPointsRecovery(context.Background())
}

func runSellingPointsRecovery(ctx context.Context) error {
	err := recoverExpiredSellingPoints(ctx, time.Now(), orgService.RefundAIPoints, reportSellingPointsRecovery)
	if err != nil {
		reportSellingPointsRecoveryError(err)
	}
	return err
}

// The provider request is capped at 130 seconds. Fifteen minutes protects live
// requests, while recovering reservations whose process exited before its defer.
// Image reservations and other text workflows must use their own recovery rules.
func recoverExpiredSellingPoints(ctx context.Context, now time.Time, refund func(context.Context, uint, string) error, report func(orgModel.AIPointsReservation, error)) error {
	ctx, cancel := context.WithTimeout(ctx, sellingPointsRecoveryTimeout)
	defer cancel()
	rows := make([]orgModel.AIPointsReservation, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("state = ? AND unit = ? AND created_at < ?", "reserved", "token", now.Add(-sellingPointsRecoveryAge)).
		Where("substr(attempt_key, 1, ?) = ? AND substr(resource_key, 1, ?) = ?", len(sellingPointsReservationKey), sellingPointsReservationKey, len(sellingPointsReservationKey), sellingPointsReservationKey).
		Order("updated_at ASC, id ASC").Limit(sellingPointsRecoveryLimit).Find(&rows).Error; err != nil {
		return fmt.Errorf("查询超时 AI 帮写费用预留失败: %w", err)
	}
	errs := make([]error, 0)
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		itemCtx, itemCancel := context.WithTimeout(ctx, 15*time.Second)
		err := refund(itemCtx, row.OrgID, row.AttemptKey)
		if err == nil {
			// Another worker can settle/refund between scan and company lock.
			// Confirm the state before reporting a successful recovery.
			err = global.GVA_DB.WithContext(itemCtx).Select("state").First(&row, row.ID).Error
		}
		itemCancel()
		if err != nil {
			// Rotate failed attempts behind untouched reservations; otherwise the
			// same oldest 100 failures could starve every later interrupted request.
			touchCtx, touchCancel := context.WithTimeout(ctx, 15*time.Second)
			touched := global.GVA_DB.WithContext(touchCtx).Model(&orgModel.AIPointsReservation{}).
				Where("id = ? AND org_id = ? AND state = ?", row.ID, row.OrgID, "reserved").Update("updated_at", now)
			touchCancel()
			if touched.Error != nil {
				err = errors.Join(err, fmt.Errorf("记录 AI 帮写费用恢复重试时间失败: %w", touched.Error))
			} else if touched.RowsAffected == 1 {
				global.GVA_LOG.Warn("AI 帮写费用恢复失败，已记录重试时间", zap.Uint("reservationID", row.ID), zap.Uint("orgID", row.OrgID), zap.String("attemptKey", row.AttemptKey), zap.Time("retryAt", now), zap.Error(err))
			}
			err = fmt.Errorf("恢复 AI 帮写费用失败: reservationID=%d orgID=%d attemptKey=%s: %w", row.ID, row.OrgID, row.AttemptKey, err)
			errs = append(errs, err)
			report(row, err)
			continue
		}
		if row.State == "refunded" {
			report(row, nil)
		}
	}
	return errors.Join(errs...)
}

func reportSellingPointsRecovery(row orgModel.AIPointsReservation, err error) {
	fields := []zap.Field{zap.Uint("reservationID", row.ID), zap.Uint("orgID", row.OrgID), zap.String("attemptKey", row.AttemptKey), zap.Int("points", row.Points)}
	title, level, status := "AI 帮写超时预留已退回", notify.LevelInfo, "refunded"
	content := fmt.Sprintf("reservationID=%d orgID=%d attemptKey=%s points=%d", row.ID, row.OrgID, row.AttemptKey, row.Points)
	if err != nil {
		title, level, status = "AI 帮写超时预留恢复失败", notify.LevelError, "failed"
		content += " error=" + err.Error()
		global.GVA_LOG.Error(title, append(fields, zap.Error(err))...)
	} else {
		global.GVA_LOG.Info(title, fields...)
	}
	sendSellingPointsRecoveryNotice(title, content, level, fmt.Sprintf("selling-points-recovery:%s:%d", status, row.ID))
}

func reportSellingPointsRecoveryError(err error) {
	global.GVA_LOG.Error("AI 帮写费用恢复未完成", zap.Error(err))
	sendSellingPointsRecoveryNotice("AI 帮写费用恢复未完成", err.Error(), notify.LevelError, "selling-points-recovery:scan")
}

func sendSellingPointsRecoveryNotice(title, content, level, key string) {
	dedupWindow := 600
	if level == notify.LevelInfo {
		dedupWindow = 86400
	}
	// Notification facade dispatch runs separately so channel latency never holds
	// the bounded recovery worker or company locks.
	go func() {
		if _, err := notify.Send(notify.SendInput{Title: title, Content: content, Level: level, DedupKey: key, DedupWindowSec: dedupWindow}); err != nil {
			global.GVA_LOG.Error("发送 AI 帮写费用恢复通知失败", zap.String("dedupKey", key), zap.Error(err))
		}
	}()
}
