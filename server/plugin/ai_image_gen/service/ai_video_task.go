package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	reqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"go.uber.org/zap"
)

// TypeAiVideoGenerate asynq 任务类型：视频生成。
const TypeAiVideoGenerate = "aiImageGen:videoGenerate"

type aiVideoGeneratePayload struct {
	AiVideoID uint                          `json:"aiVideoId"`
	Req       reqModel.CreateAiVideoRequest `json:"req"`
}

// EnqueueAiVideoGenerate 入队视频生成任务（asynq 持久化、抗重启）。
// 无 asynq 时退化为本地协程（能跑，但不抗重启）。
func EnqueueAiVideoGenerate(aiVideoID uint, req reqModel.CreateAiVideoRequest) error {
	if global.GVA_ASYNQ_CLIENT == nil {
		go func() {
			// 兜底协程无 asynq 的 recover 中间件，driver panic 会拖垮整个进程，这里自兜
			defer func() {
				if r := recover(); r != nil {
					global.GVA_LOG.Error("本地视频生成 panic", zap.Uint("aiVideoId", aiVideoID), zap.Any("recover", r))
				}
			}()
			if err := ServiceGroupApp.AiVideoService.runVideoGeneration(aiVideoID, req); err != nil {
				global.GVA_LOG.Warn("本地视频生成失败", zap.Uint("aiVideoId", aiVideoID), zap.Error(err))
			}
		}()
		return nil
	}
	payload, err := json.Marshal(aiVideoGeneratePayload{AiVideoID: aiVideoID, Req: req})
	if err != nil {
		return err
	}
	t := asynq.NewTask(TypeAiVideoGenerate, payload)
	// 付费生成接口没有统一幂等键，自动重试可能重复扣供应商费用，因此只执行一次。
	// 视频比图片慢，Timeout 给足 60min。
	_, err = global.GVA_ASYNQ_CLIENT.Enqueue(t,
		asynq.Queue("default"),
		asynq.MaxRetry(0),
		asynq.Timeout(60*time.Minute),
	)
	return err
}

// HandleAiVideoGenerate asynq 处理器：执行视频生成；失败返回 err 进入归档/告警。
func HandleAiVideoGenerate(_ context.Context, t *asynq.Task) error {
	var p aiVideoGeneratePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("解析视频生成任务失败: %w", err)
	}
	if err := ServiceGroupApp.AiVideoService.runVideoGeneration(p.AiVideoID, p.Req); err != nil {
		global.GVA_LOG.Warn("视频生成任务执行失败", zap.Uint("aiVideoId", p.AiVideoID), zap.Error(err))
		return err
	}
	return nil
}
