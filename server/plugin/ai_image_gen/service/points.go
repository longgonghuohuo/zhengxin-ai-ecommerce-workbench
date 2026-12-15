package service

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	orgReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
)

// 积分来源/交易类型常量
const (
	PointSourceImage = "ai_image_gen" // AI 图片生成
	PointSourceVideo = "ai_video_gen" // AI 视频生成
	PointTxnImage    = "AI图片生成"
	PointTxnVideo    = "AI视频生成"
)

func notifyImageProviderFailure(aiImage *model.AiImage, cause error) {
	if aiImage == nil || !external_api.ShouldFallbackImageProvider(cause) {
		return
	}
	imageID := aiImage.ID
	modelName := aiImage.Model
	orgID := uint(0)
	if aiImage.OrgID != nil {
		orgID = *aiImage.OrgID
	}
	errMessage := cause.Error()
	if aiImage.PrivateContent {
		errMessage = "provider failure details redacted for private task"
	}
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: "AI 图片生成服务不可用",
			Content: fmt.Sprintf("aiImageId=%d org=%d model=%s error=%s",
				imageID, orgID, modelName, errMessage),
			Level:          notify.LevelError,
			DedupKey:       "ai-image-provider-failure-" + modelName,
			DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Warn("发送 AI 图片生成失败告警失败",
				zap.Uint("aiImageId", imageID), zap.String("model", modelName), zap.Error(err))
		}
	}()
}

// mediaModelAlias 生成器工厂模型名 → model_manager catalog 模型名。
// 媒体生成走 ai_image_gen 自有 driver，工厂名与 mm_model 目录名不完全一致，
// 计费需先归一到 catalog 名才能查到对应单价；未列出的名按原样查(查不到再回退默认模型价)。
var mediaModelAlias = map[string]string{
	"seedream4": "doubao-seedream-4-0-250828", // 即梦 4.0
	"veo3_fast": "veo3",                       // fast 暂按 veo3 档计费
}

func canonicalMediaModel(name string) string {
	if c, ok := mediaModelAlias[name]; ok {
		return c
	}
	return name
}

// orgPtr 把 orgId(0=无组织) 转成 *uint：0 → nil(不计费)，其余取地址。
func orgPtr(orgId uint) *uint {
	if orgId == 0 {
		return nil
	}
	return &orgId
}

// DeductImage 图片生成成功后按真实张数扣组织积分（单价/倍率由 model_manager 模型配置决定）。best-effort。
func DeductImage(orgID, userID *uint, modelID uint, modelName string, count int, remarks string) {
	pts, err := mmService.ImagePointsForModel(context.Background(), modelID, canonicalMediaModel(modelName), count)
	if err != nil {
		global.GVA_LOG.Warn("[AI图片] 计算积分失败(跳过扣费)", zap.Error(err))
		return
	}
	deductOrgPoints(orgID, userID, pts, PointTxnImage, PointSourceImage, remarks)
}

// EstimateImagePoints 估算一次图片生成消耗的积分（与 DeductImage 同口径），供调用方展示"本次消耗 N 积分"。
// 查不到单价返回 0（前端据此隐藏积分行）。
func EstimateImagePoints(modelName string, count int) int {
	pts, err := mmService.ImagePoints(context.Background(), canonicalMediaModel(modelName), count)
	if err != nil {
		return 0
	}
	return pts
}

// DeductVideo 视频生成成功后按时长×分辨率扣组织积分（720p 基准元/秒由模型配置决定）。best-effort。
func DeductVideo(orgID, userID *uint, modelName string, durationSec int, resolution string, remarks string) {
	pts, err := mmService.VideoPoints(context.Background(), canonicalMediaModel(modelName), durationSec, resolution)
	if err != nil {
		global.GVA_LOG.Warn("[AI视频] 计算积分失败(跳过扣费)",
			zap.String("model", modelName), zap.Int("durationSec", durationSec),
			zap.String("resolution", resolution), zap.Error(err))
		return
	}
	deductOrgPoints(orgID, userID, pts, PointTxnVideo, PointSourceVideo, remarks)
}

// EstimateVideoPoints 与 DeductVideo 同口径预估视频消耗积分，供生成前足额校验/展示。
// 查不到单价返回 0（调用方按不拦截处理，与图片口径一致）。
func EstimateVideoPoints(modelName string, durationSec int, resolution string) int {
	pts, err := mmService.VideoPoints(context.Background(), canonicalMediaModel(modelName), durationSec, resolution)
	if err != nil {
		return 0
	}
	return pts
}

// deductOrgPoints 通用扣组织积分（扣余额 + 留变动记录）。
// best-effort：无组织(orgID 空/0)或无消耗(points<=0)则跳过；余额不足/失败仅记日志，不阻断已完成的生成
// （与 dy_manager/agent/knowledge 既有口径一致：AI 调用已发生，扣费后置）。
func deductOrgPoints(orgID, userID *uint, points int, txnType, source, remarks string) {
	if orgID == nil || *orgID == 0 || points <= 0 {
		return
	}
	var uid uint
	if userID != nil {
		uid = *userID
	}
	req := orgReqModel.PointsRequest{
		OrgNodeId:       *orgID,
		Points:          points,
		TransactionType: txnType,
		OperatorID:      uid,
		OperatorType:    "user",
		Source:          source,
		Remarks:         remarks,
	}
	if err := orgService.Service.Organizational.DeductPoints(req); err != nil {
		global.GVA_LOG.Warn("[AI媒体] 扣除积分失败(best-effort)",
			zap.Uintp("org", orgID), zap.Int("points", points), zap.Error(err))
		// 生成已交付但没收到钱，这是无人值守的收入链路：必须告警而不能只留一行 Warn。
		go notify.Send(notify.SendInput{
			Title:          "AI 媒体扣费失败",
			Content:        fmt.Sprintf("org=%d points=%d source=%s err=%s", *orgID, points, source, err.Error()),
			Level:          notify.LevelError,
			DedupKey:       fmt.Sprintf("ai-media-deduct-fail-%d", *orgID),
			DedupWindowSec: 600,
		})
	}
}
