package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"go.uber.org/zap"
)

// TypeAiImageGenerate asynq 任务类型：图片生成。
const TypeAiImageGenerate = "aiImageGen:generate"

// EnqueueAiImageGenerate 入队图片生成任务（asynq 持久化、抗重启）。
// 无 asynq 时退化为本地协程（能跑，但不抗重启）。
func EnqueueAiImageGenerate(aiImageID uint, req request.CreateAiImageRequest) error {
	if global.GVA_ASYNQ_CLIENT == nil {
		go func() {
			// 兜底协程无 asynq 的 recover 中间件，driver panic 会拖垮整个进程，这里自兜
			defer func() {
				if r := recover(); r != nil {
					if isPrivateImageRequest(&req) {
						global.GVA_LOG.Error("本地私密图片生成 panic（详情已脱敏）",
							zap.Uint("aiImageId", aiImageID), zap.String("recoverType", fmt.Sprintf("%T", r)))
					} else {
						global.GVA_LOG.Error("本地图片生成 panic", zap.Uint("aiImageId", aiImageID), zap.Any("recover", r))
					}
				}
			}()
			if err := executeAiImageGenerate(aiImageID, req, func() error {
				return ServiceGroupApp.AiImageService.runImageGeneration(aiImageID, req)
			}); err != nil {
				global.GVA_LOG.Warn("本地图片生成失败", zap.Uint("aiImageId", aiImageID), zap.Error(err))
			}
		}()
		return nil
	}
	payload, err := marshalAiImageGeneratePayload(aiImageID, req)
	if err != nil {
		return err
	}
	t := asynq.NewTask(TypeAiImageGenerate, payload)
	// 付费生成接口没有统一幂等键，自动重试可能重复扣供应商费用，因此只执行一次。
	// Timeout 给足 25min：driver 最坏 direct+proxied 各 ~10min。
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(t,
		asynq.Queue("default"),
		asynq.MaxRetry(0),
		asynq.Timeout(25*time.Minute),
	)
	return err
}

// HandleAiImageGenerate asynq 处理器：执行图片生成；失败返回 err 进入归档/告警。
func HandleAiImageGenerate(_ context.Context, t *asynq.Task) error {
	aiImageID, req, err := unmarshalAiImageGeneratePayload(t.Payload())
	if err != nil {
		return fmt.Errorf("解析图片生成任务失败: %w", err)
	}
	if err := executeAiImageGenerate(aiImageID, req, func() error {
		return ServiceGroupApp.AiImageService.runImageGeneration(aiImageID, req)
	}); err != nil {
		global.GVA_LOG.Warn("图片生成任务执行失败", zap.Uint("aiImageId", aiImageID), zap.Error(err))
		return err
	}
	return nil
}

// executeAiImageGenerate catches private provider panics before they reach Asynq's
// middleware. Asynq persists handler errors in Redis; propagating a provider panic
// value would therefore turn a transient crash into a durable customer-content leak.
func executeAiImageGenerate(aiImageID uint, req request.CreateAiImageRequest, run func() error) (resultErr error) {
	if !isPrivateImageRequest(&req) {
		return run()
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			resultErr = recoverPrivateImagePanic(aiImageID, recovered)
		}
	}()
	return run()
}

func recoverPrivateImagePanic(aiImageID uint, recovered any) error {
	logger := global.GVA_LOG
	if logger == nil {
		logger = zap.L()
	}
	logger.Error("私密图片生成 panic（详情已脱敏）",
		zap.Uint("aiImageId", aiImageID), zap.String("recoverType", fmt.Sprintf("%T", recovered)))

	if global.GVA_DB != nil && aiImageID != 0 {
		now := time.Now()
		pending := global.GVA_DB.Model(&model.AiImage{}).
			Where("id = ? AND status = ?", aiImageID, model.StatusPending).
			Updates(map[string]any{
				"status":        model.StatusFailed,
				"error_message": privateImageFailureMessage,
				"completed_at":  now,
			})
		if pending.Error != nil {
			logger.Error("私密图片 panic 状态收口失败",
				zap.Uint("aiImageId", aiImageID), zap.String("errorType", fmt.Sprintf("%T", pending.Error)))
		} else if pending.RowsAffected == 0 {
			var processing model.AiImage
			loadErr := global.GVA_DB.Where("id = ? AND status = ?", aiImageID, model.StatusProcessing).First(&processing).Error
			if loadErr != nil {
				logger.Error("私密图片 panic 未知状态收口失败",
					zap.Uint("aiImageId", aiImageID), zap.String("errorType", fmt.Sprintf("%T", loadErr)))
			} else if processing.ProviderAttemptedAt != nil {
				if billingErr := ServiceGroupApp.AiImageService.markImageOutcomeUnknownAndBill(&processing); billingErr != nil {
					logger.Warn("私密图片 panic 计费未确认",
						zap.Uint("aiImageId", aiImageID), zap.String("billingCode", imageBillingFailureCode(billingErr)))
				}
			} else if processing.ProviderBoundaryTracked {
				if err := global.GVA_DB.Model(&model.AiImage{}).
					Where("id = ? AND status = ? AND provider_attempted_at IS NULL", aiImageID, model.StatusProcessing).
					Updates(map[string]any{
						"status":        model.StatusFailed,
						"error_message": privateImageFailureMessage,
						"completed_at":  now,
					}).Error; err != nil {
					logger.Error("私密图片供应商调用前 panic 收口失败",
						zap.Uint("aiImageId", aiImageID), zap.String("errorType", fmt.Sprintf("%T", err)))
				}
			} else if err := global.GVA_DB.Model(&model.AiImage{}).
				Where("id = ? AND status = ?", aiImageID, model.StatusProcessing).
				Updates(map[string]any{
					"status":        model.StatusUnknown,
					"error_message": privateImageFailureMessage,
					"completed_at":  now,
				}).Error; err != nil {
				logger.Error("私密图片旧版 panic 收口失败",
					zap.Uint("aiImageId", aiImageID), zap.String("errorType", fmt.Sprintf("%T", err)))
			}
		}
	}
	return &privateImageError{cause: errors.New("private image generation panic")}
}
