package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	reqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	respModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sseService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AiVideoService struct {
	videoFactory *external_api.VideoGeneratorFactory
}

func normalizeVideoRequestForGenerator(req *reqModel.CreateAiVideoRequest, gen external_api.VideoGenerator) error {
	switch gen.(type) {
	case *external_api.SeedanceVideoGenerator:
		resolution, err := external_api.NormalizeSeedanceResolution(req.Model, req.Resolution)
		if err != nil {
			return err
		}
		if resolution != "" {
			req.Resolution = resolution
		}
	case *external_api.MetasoH3VideoGenerator:
		resolution, err := external_api.NormalizeMetasoH3Resolution(req.Resolution)
		if err != nil {
			return err
		}
		req.Resolution = resolution
		// 必须在持久化和余额预检前归一，否则供应商生成 4/5 秒、系统只预扣 1 秒。
		req.DurationSec = external_api.NormalizeMetasoH3Duration(req.DurationSec)
	default:
		if req.Resolution != "" {
			return fmt.Errorf("模型 %s 不支持指定分辨率", req.Model)
		}
	}
	return nil
}

// CreateAiVideo 创建AI视频生成任务。orgId 为创建者组织(从 JWT 捕获)，用于生成成功后扣组织积分；0=无组织不计费。
func (s *AiVideoService) CreateAiVideo(req *reqModel.CreateAiVideoRequest, userId, orgId uint) (*respModel.AiVideoResponse, error) {
	if s.videoFactory == nil {
		return nil, fmt.Errorf("视频生成器未初始化")
	}

	gen, ok := s.videoFactory.GetGenerator(req.Model)
	if !ok {
		return nil, fmt.Errorf("不支持的模型: %s", req.Model)
	}
	// 分辨率门禁按「实际执行的生成器」判定而非模型名：网关(new-api 等)登记的 seedance
	// 同名模型走别的 driver、不消费 resolution，按名字放行会造成「按所选档计费、按网关固定档生成」的错账。
	if err := normalizeVideoRequestForGenerator(req, gen); err != nil {
		return nil, err
	}

	// 防 SSRF：参考图/首尾帧会被服务端抓取（图生视频/首尾帧），提交即校验，拒绝内网地址
	frameURLs := append(append([]string{}, req.ImageUrls...), req.FirstFrameUrl, req.LastFrameUrl)
	frameURLs = append(frameURLs, req.ReferenceImageUrls...)
	// 参考视频同样由服务端(ark)去拉，走同一套内网地址拦截
	frameURLs = append(frameURLs, req.ReferenceVideoUrls...)
	if err := ValidateUserImageURLs(frameURLs...); err != nil {
		return nil, err
	}

	srcJSON, err := json.Marshal(req.ImageUrls)
	if err != nil {
		return nil, fmt.Errorf("序列化图片URL列表失败: %v", err)
	}

	aiVideo := &model.AiVideo{
		Model:         req.Model,
		Action:        req.Action,
		Prompt:        req.Prompt,
		AspectRatio:   req.AspectRatio,
		Orientation:   req.Orientation,
		DurationSec:   req.DurationSec,
		Resolution:    req.Resolution,
		FirstFrameUrl: req.FirstFrameUrl,
		LastFrameUrl:  req.LastFrameUrl,
		SourceImages:  string(srcJSON),
		Status:        model.StatusPending,
		CreatedBy:     &userId,
		OrgID:         orgPtr(orgId),
	}
	if err := global.GVA_DB.Create(aiVideo).Error; err != nil {
		return nil, fmt.Errorf("创建任务记录失败: %v", err)
	}

	// 入队异步生成(asynq 持久化,抗重启);无 asynq 退化本地协程
	if err := EnqueueAiVideoGenerate(aiVideo.ID, *req); err != nil {
		s.failVideo(aiVideo, "视频生成入队失败: "+err.Error())
		return nil, fmt.Errorf("视频生成入队失败: %w", err)
	}
	resp := s.convertToResponse(*aiVideo)
	return &resp, nil
}

// runVideoGeneration 按任务 ID 执行生成(asynq handler / 本地兜底共用入口)。
// 加载任务行 + 重建 generator,再跑核心生成。
func (s *AiVideoService) runVideoGeneration(aiVideoID uint, req reqModel.CreateAiVideoRequest) error {
	var aiVideo model.AiVideo
	if err := global.GVA_DB.First(&aiVideo, aiVideoID).Error; err != nil {
		return fmt.Errorf("加载视频任务失败: %w", err)
	}
	// 幂等：重复投递时若已是终态，直接返回，避免重复调付费接口与重复扣费。
	if aiVideo.Status == model.StatusCompleted || aiVideo.Status == model.StatusFailed {
		return nil
	}
	if aiVideo.OrgID == nil || *aiVideo.OrgID == 0 {
		err := errors.New("检查组织积分失败: 视频任务缺少组织上下文")
		s.failVideo(&aiVideo, err.Error())
		return err
	}
	ctx := context.Background()
	billingOrgID, err := orgService.RequirePositiveAIBalance(ctx, *aiVideo.OrgID)
	if err != nil {
		s.failVideo(&aiVideo, err.Error())
		notifyVideoDone(&aiVideo, false, err.Error())
		return err
	}
	balance, err := orgService.PointTransactionService.GetOrgPointsBalance(ctx, billingOrgID)
	if err != nil {
		err = fmt.Errorf("检查组织积分失败: %w", err)
		s.failVideo(&aiVideo, err.Error())
		notifyVideoDone(&aiVideo, false, err.Error())
		return err
	}
	if est := EstimateVideoPoints(aiVideo.Model, aiVideo.DurationSec, aiVideo.Resolution); est > 0 && balance < est {
		// 高档分辨率(1080p/4K)单任务可达数百元：按扣费同口径预估做足额校验。
		// 只查余额>0 时，1 分余额也能开跑，而扣费在成功后 best-effort、不足只告警，等于白嫖高档生成。
		msg := fmt.Sprintf("组织积分不足：本次预计消耗 %d 积分，当前余额 %d", est, balance)
		s.failVideo(&aiVideo, msg)
		notifyVideoDone(&aiVideo, false, msg)
		return errors.New(msg)
	}
	gen, ok := s.videoFactory.GetGenerator(req.Model)
	if !ok {
		s.failVideo(&aiVideo, "不支持的模型: "+req.Model)
		notifyVideoDone(&aiVideo, false, "不支持的模型: "+req.Model)
		return nil // 模型不支持,重试也没用
	}
	err = s.generateVideoCore(&aiVideo, gen, &req, billingOrgID)
	if err != nil {
		notifyVideoDone(&aiVideo, false, err.Error())
	} else {
		notifyVideoDone(&aiVideo, true, "")
	}
	return err
}

// generateVideoCore 执行生成;成功/失败均落库。
func (s *AiVideoService) generateVideoCore(aiVideo *model.AiVideo, gen external_api.VideoGenerator, req *reqModel.CreateAiVideoRequest, billingOrgID uint) error {
	if err := global.GVA_DB.Model(aiVideo).Update("status", model.StatusProcessing).Error; err != nil {
		return err
	}

	vreq := &external_api.VideoGenerateRequest{
		Model:         req.Model,
		Action:        req.Action,
		Prompt:        aimedia.WithoutVisibleAIMark(req.Prompt),
		AspectRatio:   req.AspectRatio,
		Orientation:   req.Orientation,
		DurationSec:   req.DurationSec,
		Resolution:    req.Resolution,
		ImageUrls:     req.ImageUrls,
		FirstFrameUrl: req.FirstFrameUrl,
		LastFrameUrl:  req.LastFrameUrl,

		ReferenceImageUrls: req.ReferenceImageUrls,
		ReferenceVideoUrls: req.ReferenceVideoUrls,
	}
	vresp, err := gen.Generate(vreq)
	if err != nil {
		s.failVideo(aiVideo, err.Error())
		global.GVA_LOG.Error("视频生成失败", zap.Error(err))
		return err
	}

	videosJSON, err := json.Marshal(vresp.Videos)
	if err != nil {
		s.failVideo(aiVideo, fmt.Sprintf("序列化响应失败: %v", err))
		return err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"task_id":       vresp.TaskID,
		"result_videos": string(videosJSON),
		"status":        model.StatusCompleted,
		"completed_at":  now,
	}
	dur := vresp.DurationSec
	if dur > 0 {
		updates["duration_sec"] = dur
	} else {
		dur = aiVideo.DurationSec
	}
	if err := global.GVA_DB.Model(aiVideo).Updates(updates).Error; err != nil {
		// 完成状态落库失败：不扣费、返回 error 供 asynq 重试（与 image 路径一致，避免"已扣费但显示失败"）
		global.GVA_LOG.Error("更新任务完成状态失败", zap.Error(err))
		return err
	}
	// 生成成功后按视频时长×分辨率倍率扣组织积分(best-effort,后置不阻断已完成的生成)
	DeductVideo(&billingOrgID, aiVideo.CreatedBy, aiVideo.Model, dur, aiVideo.Resolution, aiVideo.Prompt)
	return nil
}

// failVideo 把任务标记为失败。
func (s *AiVideoService) failVideo(aiVideo *model.AiVideo, msg string) {
	now := time.Now()
	if err := global.GVA_DB.Model(aiVideo).Updates(map[string]interface{}{
		"status":        model.StatusFailed,
		"error_message": msg,
		"completed_at":  now,
	}).Error; err != nil {
		global.GVA_LOG.Error("更新视频失败状态失败", zap.Error(err))
	}
}

// notifyVideoDone 生成完成/失败时通过 SSE 插件给创建者推通知(关窗也能收到)。best-effort。
func notifyVideoDone(aiVideo *model.AiVideo, ok bool, errMsg string) {
	if aiVideo.CreatedBy == nil || *aiVideo.CreatedBy == 0 {
		return
	}
	prompt := aiVideo.Prompt
	if len([]rune(prompt)) > 40 {
		prompt = string([]rune(prompt)[:40]) + "…"
	}
	title, content, mtype := "视频生成完成", prompt, "ai_video_done"
	if !ok {
		title, content, mtype = "视频生成失败", errMsg, "ai_video_failed"
	}
	// 点击通知跳到 AI 生成视频历史页（视频任务无 BizRef，无法定位到更细的来源）
	(&sseService.Ss{}).SendNotification(*aiVideo.CreatedBy, title, content, mtype, "/ai-gen/ai-video-gen")
}

// videoStaleTaskTimeout 视频任务僵尸阈值。必须 > 视频 asynq Timeout(60min)，
// 否则在途的长视频会在跑到一半时被误判为失败、完成后又翻回成功（抖动）。
const videoStaleTaskTimeout = 70 * time.Minute

// sweepStaleAiVideos 把超时(>videoStaleTaskTimeout)仍处于 pending/processing 的视频任务全量收口为失败。
// 由后台 StartStaleSweeper 定时调用（不再塞进每次列表 GET）。
func (s *AiVideoService) sweepStaleAiVideos() {
	if err := global.GVA_DB.Model(&model.AiVideo{}).
		Where("status IN ? AND updated_at < ?",
			[]string{model.StatusPending, model.StatusProcessing}, time.Now().Add(-videoStaleTaskTimeout)).
		Updates(map[string]interface{}{
			"status":        model.StatusFailed,
			"error_message": "生成超时（超过70分钟未完成，已自动标记为失败）",
		}).Error; err != nil {
		global.GVA_LOG.Warn("标记超时视频任务失败", zap.Error(err))
	}
}

// FailOrphanedVideosOnStartup 启动收口：把 >10min 仍 pending/processing 的视频任务标记失败
// （重启后处理 goroutine 已死，留着只会假"生成中"）。
func (s *AiVideoService) FailOrphanedVideosOnStartup() {
	cutoff := time.Now().Add(-10 * time.Minute)
	res := global.GVA_DB.Model(&model.AiVideo{}).
		Where("status IN ? AND updated_at < ?", []string{model.StatusPending, model.StatusProcessing}, cutoff).
		Updates(map[string]interface{}{
			"status":        model.StatusFailed,
			"error_message": "服务重启导致生成中断，已自动收口为失败，请重新生成",
		})
	if res.Error != nil {
		global.GVA_LOG.Warn("启动收口僵尸视频任务失败", zap.Error(res.Error))
	} else if res.RowsAffected > 0 {
		global.GVA_LOG.Info("启动收口僵尸视频任务", zap.Int64("count", res.RowsAffected))
	}
}

// GetAiVideoList 获取任务列表
func (s *AiVideoService) GetAiVideoList(req *reqModel.AiVideoSearchRequest, userId uint) ([]respModel.AiVideoResponse, int64, error) {
	var videos []model.AiVideo
	db := global.GVA_DB.Model(&model.AiVideo{}).Where("created_by = ?", userId)

	if req.Keyword != "" {
		db = db.Where("prompt LIKE ?", "%"+req.Keyword+"%")
	}
	if req.Model != "" {
		db = db.Where("model = ?", req.Model)
	}
	if req.Action != "" {
		db = db.Where("action = ?", req.Action)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计失败: %v", err)
	}

	if err := db.Order("id desc").Limit(req.PageSize).Offset(req.PageSize * (req.Page - 1)).Find(&videos).Error; err != nil {
		return nil, 0, fmt.Errorf("查询失败: %v", err)
	}

	result := make([]respModel.AiVideoResponse, 0, len(videos))
	for _, v := range videos {
		result = append(result, s.convertToResponse(v))
	}
	return result, total, nil
}

// GetVideoGenerator 暴露视频生成器（供其他插件直接调用，例如 workflow imagegen 适配器）
func (s *AiVideoService) GetVideoGenerator(model string) (external_api.VideoGenerator, bool) {
	if s.videoFactory == nil {
		return nil, false
	}
	return s.videoFactory.GetGenerator(model)
}

// ListVideoModels 列出所有已注册的视频模型名（不含别名）
func (s *AiVideoService) ListVideoModels() []string {
	if s.videoFactory == nil {
		return nil
	}
	all := s.videoFactory.GetAllGenerators()
	out := make([]string, 0, len(all))
	for name := range all {
		out = append(out, name)
	}
	return out
}

// GetAiVideo 获取单个任务
func (s *AiVideoService) GetAiVideo(id uint, userId uint) (*respModel.AiVideoResponse, error) {
	var video model.AiVideo
	if err := global.GVA_DB.Where("id = ? AND created_by = ?", id, userId).First(&video).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("任务不存在或无权限访问")
		}
		return nil, fmt.Errorf("查询失败: %v", err)
	}
	resp := s.convertToResponse(video)
	return &resp, nil
}

// DeleteAiVideo 删除任务
func (s *AiVideoService) DeleteAiVideo(id uint, userId uint) error {
	result := global.GVA_DB.Where("id = ? AND created_by = ?", id, userId).Delete(&model.AiVideo{})
	if result.Error != nil {
		return fmt.Errorf("删除任务失败: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("任务不存在或无权限删除")
	}
	return nil
}

// DeleteFailedAiVideos 删除当前用户所有「失败」状态的视频任务，返回删除数量
func (s *AiVideoService) DeleteFailedAiVideos(userId uint) (int64, error) {
	result := global.GVA_DB.
		Where("created_by = ? AND status = ?", userId, model.StatusFailed).
		Delete(&model.AiVideo{})
	if result.Error != nil {
		return 0, fmt.Errorf("清除失败记录失败: %v", result.Error)
	}
	return result.RowsAffected, nil
}

// BatchDeleteAiVideos 按 id 批量删除当前用户的视频任务（清理失效/挂图记录），返回删除数量
func (s *AiVideoService) BatchDeleteAiVideos(ids []uint, userId uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	result := global.GVA_DB.
		Where("id IN ? AND created_by = ?", ids, userId).
		Delete(&model.AiVideo{})
	if result.Error != nil {
		return 0, fmt.Errorf("批量删除失败: %v", result.Error)
	}
	return result.RowsAffected, nil
}

func (s *AiVideoService) convertToResponse(v model.AiVideo) respModel.AiVideoResponse {
	return respModel.AiVideoResponse{
		ID:              v.ID,
		CreatedAt:       v.CreatedAt,
		UpdatedAt:       v.UpdatedAt,
		Model:           v.Model,
		TaskID:          v.TaskID,
		Action:          v.Action,
		Prompt:          v.Prompt,
		AspectRatio:     v.AspectRatio,
		Orientation:     v.Orientation,
		DurationSec:     v.DurationSec,
		Resolution:      v.Resolution,
		FirstFrameUrl:   v.FirstFrameUrl,
		LastFrameUrl:    v.LastFrameUrl,
		SourceImageList: respModel.ParseImages(v.SourceImages),
		ResultVideoList: respModel.ParseVideos(v.ResultVideos),
		Status:          v.Status,
		ErrorMessage:    v.ErrorMessage,
		CreatedBy:       v.CreatedBy,
		CompletedAt:     v.CompletedAt,
	}
}
