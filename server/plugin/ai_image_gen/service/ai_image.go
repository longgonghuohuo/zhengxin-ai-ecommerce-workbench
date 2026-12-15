package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sseService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AiImageService struct {
	generatorFactory *external_api.ImageGeneratorFactory
	billingGateway   imageBillingGateway
}

// GetGenerator 获取指定模型的生成器
func (s *AiImageService) GetGenerator(modelName string) (external_api.ImageGenerator, bool) {
	return s.generatorFactory.GetGenerator(modelName)
}

func resolveImageModel(modelID uint, modelName *string) error {
	if modelID == 0 {
		return nil
	}
	var selected mmModel.Model
	if err := global.GVA_DB.Select("id", "name").
		Where("id = ? AND model_type = ? AND status = ?", modelID, mmModel.DefaultKeyImage, true).
		First(&selected).Error; err != nil {
		return fmt.Errorf("图片模型 %d 不存在或未启用: %w", modelID, err)
	}
	*modelName = selected.Name
	return nil
}

func imageModelIDPtr(modelID uint) *uint {
	if modelID == 0 {
		return nil
	}
	return &modelID
}

// CreateAiImage 创建AI图片生成任务。orgId 为创建者组织(从 JWT 捕获)，用于生成成功后扣组织积分；0=无组织不计费。
func (s *AiImageService) CreateAiImage(req *request.CreateAiImageRequest, userId, orgId uint) (*response.AiImageResponse, error) {
	if err := resolveImageModel(req.ModelID, &req.Model); err != nil {
		return nil, err
	}
	// 校验模型可用（生成器在 handler 内按模型重建）
	if _, ok := s.generatorFactory.GetGeneratorFor(req.ModelID, req.Model); !ok {
		return nil, fmt.Errorf("不支持的模型: %s", req.Model)
	}

	// 防 SSRF：用户传入的图生图/编辑/蒙版参考图会被服务端抓取，提交即校验，拒绝内网地址
	if err := ValidateUserImageURLs(req.ImageUrls...); err != nil {
		return nil, err
	}

	// 序列化原始图片URL列表
	sourceImagesJSON, err := json.Marshal(req.ImageUrls)
	if err != nil {
		return nil, fmt.Errorf("序列化图片URL列表失败: %v", err)
	}

	privateContent := isPrivateImageRequest(req)
	storedPrompt := req.Prompt
	storedSourceImages := string(sourceImagesJSON)
	if privateContent {
		storedPrompt = ""
		// Private workflow inputs live only in the authenticated, encrypted queue
		// payload. Keeping reference images here would expose customer material to
		// database backups and generic operational tooling after the task finishes.
		storedSourceImages = "[]"
	}

	// 创建任务记录。私密任务的完整 prompt 仅随一次性异步 payload 进入执行链，不落任务表。
	aiImage := &model.AiImage{
		ModelID:                 imageModelIDPtr(req.ModelID),
		Model:                   req.Model,
		Action:                  req.Action,
		Prompt:                  storedPrompt,
		AspectRatio:             req.AspectRatio,
		SourceImages:            storedSourceImages,
		Status:                  model.StatusPending,
		BillingStatus:           model.BillingPending,
		BizRef:                  req.BizRef,
		PrivateContent:          privateContent,
		ProviderBoundaryTracked: true,
		CreatedBy:               &userId,
		OrgID:                   orgPtr(orgId),
	}

	if err := global.GVA_DB.Create(aiImage).Error; err != nil {
		return nil, fmt.Errorf("创建任务记录失败: %v", err)
	}

	// 入队异步生成（asynq 持久化，抗重启）；无 asynq 时退化为本地协程
	if err := EnqueueAiImageGenerate(aiImage.ID, *req); err != nil {
		s.failImage(aiImage, "图片生成入队失败: "+err.Error())
		return nil, fmt.Errorf("图片生成入队失败: %w", err)
	}

	// 返回 response 形态（与列表/video 一致：真实 sourceImageList，不暴露 sourceImages 字符串）
	resp := s.convertToResponse(*aiImage)
	return &resp, nil
}

// runImageGeneration 按任务 ID 执行生成（asynq handler / 本地兜底共用入口）。
// 加载任务行 + 重建 generator，再跑核心生成。
func (s *AiImageService) runImageGeneration(aiImageID uint, req request.CreateAiImageRequest) error {
	var aiImage model.AiImage
	if err := global.GVA_DB.First(&aiImage, aiImageID).Error; err != nil {
		return fmt.Errorf("加载图片任务失败: %w", err)
	}
	// 幂等：processing 已由另一 worker 拥有执行权。重复投递必须在余额/模型
	// 预检前立即 no-op，否则一个过期的重复消息可以把正在执行的任务覆盖为失败。
	if aiImage.Status == model.StatusProcessing || aiImage.Status == model.StatusCompleted || aiImage.Status == model.StatusFailed || aiImage.Status == model.StatusUnknown {
		return nil
	}
	if req.ModelID == 0 && aiImage.ModelID != nil {
		req.ModelID = *aiImage.ModelID
	}
	if req.Model == "" {
		req.Model = aiImage.Model
	}
	if aiImage.OrgID == nil || *aiImage.OrgID == 0 {
		err := errors.New("检查组织积分失败: 图片任务缺少组织上下文")
		s.failImage(&aiImage, err.Error())
		return privateImageOperationalError(&aiImage, err)
	}
	if _, err := orgService.RequirePositiveAIBalance(context.Background(), *aiImage.OrgID); err != nil {
		s.failImage(&aiImage, err.Error())
		notifyImageDone(&aiImage, false, err.Error())
		return privateImageOperationalError(&aiImage, err)
	}
	generator, ok := s.generatorFactory.GetGeneratorFor(req.ModelID, req.Model)
	if !ok {
		s.failImage(&aiImage, "不支持的模型: "+req.Model)
		notifyImageDone(&aiImage, false, "不支持的模型: "+req.Model)
		return nil // 模型不支持，重试也没用
	}
	err := s.generateImage(&aiImage, generator, &req)
	if err != nil {
		notifyImageProviderFailure(&aiImage, err)
		notifyImageDone(&aiImage, false, err.Error())
	} else {
		notifyImageDone(&aiImage, true, "")
	}
	return privateImageOperationalError(&aiImage, err)
}

// notifyImageDone 生成完成/失败时通过 SSE 插件给创建者推通知（关窗也能收到，前端全局监听）。best-effort。
func notifyImageDone(aiImage *model.AiImage, ok bool, errMsg string) {
	if aiImage.CreatedBy == nil || *aiImage.CreatedBy == 0 {
		return
	}
	title, content, mtype := "图片生成完成", imageNotificationContent(aiImage, true, ""), "ai_image_done"
	if !ok {
		if aiImage.Status == model.StatusUnknown {
			title, mtype = "图片生成结果未知", "ai_image_unknown"
			if aiImage.PrivateContent {
				content = "私密图片任务结果未知，请使用原请求编号核对；为避免重复扣费请勿直接重试"
			} else {
				content = "供应商可能已执行并计费，但结果无法确认；为避免重复扣费请勿直接重试"
			}
		} else {
			title, content, mtype = "图片生成失败", imageNotificationContent(aiImage, false, errMsg), "ai_image_failed"
		}
	}
	// 点击通知的跳转地址：按 BizRef 识别来源页；未知来源不带链接（前端回落详情弹窗），
	// 避免把只有部分菜单权限的角色导向其访问不到的路由（404）。
	var link string
	switch {
	case strings.HasPrefix(aiImage.BizRef, "agent:"):
		if sid := strings.TrimPrefix(aiImage.BizRef, "agent:"); sid != "" {
			link = "/agent/conversations?sessionId=" + url.QueryEscape(sid)
		}
	case strings.HasPrefix(aiImage.BizRef, "aig_scheme:"):
		link = "/ai-gen/visual-planner"
	case aiImage.BizRef == "studio:image":
		link = "/ai-gen/ai-creation-studio"
	case aiImage.BizRef == "":
		link = "/ai-gen/ai-image-gen"
	}
	(&sseService.Ss{}).SendNotification(*aiImage.CreatedBy, title, content, mtype, link)
}

// failImage 把任务标记为失败。
func (s *AiImageService) failImage(aiImage *model.AiImage, msg string) {
	if aiImage == nil || aiImage.ID == 0 {
		global.GVA_LOG.Error("更新图片失败状态失败", zap.String("reason", "image task missing"))
		return
	}
	now := time.Now()
	result := global.GVA_DB.Model(&model.AiImage{}).
		Where("id = ? AND status IN ? AND billing_status IN ?", aiImage.ID,
			[]string{model.StatusPending, model.StatusProcessing}, []string{"", model.BillingPending}).
		Updates(map[string]interface{}{
			"status":             model.StatusFailed,
			"error_message":      privateImageStoredError(aiImage, msg),
			"completed_at":       now,
			"billing_status":     model.BillingFailed,
			"billing_error_code": imageBillingErrorNotChargeable,
			"charged_points":     0,
		})
	if result.Error != nil {
		global.GVA_LOG.Error("更新图片失败状态失败", zap.Uint("aiImageId", aiImage.ID), zap.Error(result.Error))
		return
	}
	if result.RowsAffected == 1 {
		aiImage.Status = model.StatusFailed
		aiImage.ErrorMessage = privateImageStoredError(aiImage, msg)
		aiImage.CompletedAt = &now
		aiImage.BillingStatus = model.BillingFailed
		aiImage.BillingErrorCode = imageBillingErrorNotChargeable
		aiImage.ChargedPoints = 0
	}
}

// markImageProviderAttempted is called only after local preparation and the
// immutable billing snapshot both succeed, and after net/http confirms that the
// complete provider request was written (or an HTTP response proves receipt).
// It is idempotent because a generator may have a safe pre-send transport retry.
func (s *AiImageService) markImageProviderAttempted(aiImage *model.AiImage) error {
	if aiImage == nil || aiImage.ID == 0 {
		return errors.New("图片任务不存在，无法记录供应商调用边界")
	}
	if aiImage.ProviderAttemptedAt != nil {
		return nil
	}
	now := time.Now()
	claim := global.GVA_DB.Model(&model.AiImage{}).
		Where("id = ? AND status = ? AND provider_attempted_at IS NULL", aiImage.ID, model.StatusProcessing).
		Updates(map[string]interface{}{
			"provider_boundary_tracked": true,
			"provider_attempted_at":     now,
		})
	if claim.Error != nil {
		return fmt.Errorf("记录图片供应商调用边界失败: %w", claim.Error)
	}
	if claim.RowsAffected != 1 {
		var existing model.AiImage
		if err := global.GVA_DB.First(&existing, aiImage.ID).Error; err != nil {
			return fmt.Errorf("读取图片供应商调用边界失败: %w", err)
		}
		if existing.Status == model.StatusProcessing && existing.ProviderAttemptedAt != nil {
			aiImage.ProviderBoundaryTracked = true
			aiImage.ProviderAttemptedAt = existing.ProviderAttemptedAt
			return nil
		}
		return errors.New("图片任务未处于可调用供应商的状态")
	}
	aiImage.ProviderBoundaryTracked = true
	aiImage.ProviderAttemptedAt = &now
	return nil
}

// generateImage 执行生成；成功/失败均落库。
func (s *AiImageService) generateImage(aiImage *model.AiImage, generator external_api.ImageGenerator, req *request.CreateAiImageRequest) error {
	executionClaim := global.GVA_DB.Model(&model.AiImage{}).
		Where("id = ? AND status = ?", aiImage.ID, model.StatusPending).
		Update("status", model.StatusProcessing)
	if executionClaim.Error != nil {
		return executionClaim.Error
	}
	if executionClaim.RowsAffected != 1 {
		// A pending->processing compare-and-swap is the provider-call boundary. Once another
		// worker owns it, this delivery is a duplicate and must not replay the paid POST.
		var existing model.AiImage
		if err := global.GVA_DB.First(&existing, aiImage.ID).Error; err != nil {
			return err
		}
		switch existing.Status {
		case model.StatusProcessing, model.StatusCompleted, model.StatusFailed, model.StatusUnknown:
			return nil
		default:
			return errors.New("图片任务无法取得单次生成执行权")
		}
	}
	aiImage.Status = model.StatusProcessing

	imageURLs := req.ImageUrls
	if req.MaskBase64 != "" && len(req.ImageUrls) > 0 {
		maskedImageURL, err := external_api.PrepareMaskedImage(req.ImageUrls[0], req.MaskBase64)
		if err != nil {
			s.failImage(aiImage, "准备局部编辑图片失败: "+err.Error())
			return err
		}
		imageURLs = append([]string{maskedImageURL}, req.ImageUrls[1:]...)
	}

	// Freeze the one-image price before constructing or sending any paid provider
	// request. A crash after the provider receives the request must never make
	// recovery depend on a later, mutable model price.
	if err := ensureImageBillingSnapshot(context.Background(), aiImage, 1, s.billingGateway); err != nil {
		s.failImage(aiImage, "冻结图片计费快照失败: "+err.Error())
		return err
	}

	genReq := &external_api.ImageGenerateRequest{
		Model:          req.Model,
		Action:         req.Action,
		Prompt:         aimedia.WithoutVisibleAIMark(req.Prompt),
		AspectRatio:    req.AspectRatio,
		ImageUrls:      imageURLs,
		MaskBase64:     req.MaskBase64,
		PrivateContent: aiImage.PrivateContent,
		MarkProviderAttempt: func() error {
			return s.markImageProviderAttempted(aiImage)
		},
	}

	resp, err := generator.Generate(genReq)
	if err != nil {
		if external_api.IsProviderOutcomeUnknown(err) {
			if billingErr := s.markImageOutcomeUnknownAndBill(aiImage); billingErr != nil {
				reportImageBillingFailure(aiImage, billingErr)
			}
		} else {
			s.failImage(aiImage, err.Error())
		}
		if aiImage.PrivateContent {
			global.GVA_LOG.Error("私密图片生成失败（上游详情已脱敏）",
				zap.Uint("aiImageId", aiImage.ID), zap.String("model", aiImage.Model),
				zap.Uintp("orgId", aiImage.OrgID), zap.String("errorType", fmt.Sprintf("%T", err)))
		} else {
			global.GVA_LOG.Error("图片生成失败",
				zap.Uint("aiImageId", aiImage.ID), zap.String("model", aiImage.Model),
				zap.Uintp("orgId", aiImage.OrgID), zap.Error(err))
		}
		return err
	}

	resultImagesJSON, err := json.Marshal(resp.Images)
	if err != nil {
		s.failImage(aiImage, "序列化生成图片失败: "+err.Error())
		return err
	}

	if resp.ModelID > 0 {
		aiImage.ModelID = imageModelIDPtr(resp.ModelID)
	}
	billingQuantity := aiImage.BillingQuantity
	intendedPoints := aiImage.BillingIntendedPoints
	billingStatus := model.BillingProcessing

	now := time.Now()
	updates := map[string]interface{}{
		"task_id":                 resp.TaskID,
		"result_images":           string(resultImagesJSON),
		"status":                  model.StatusCompleted,
		"completed_at":            now,
		"billing_status":          billingStatus,
		"billing_quantity":        billingQuantity,
		"billing_intended_points": intendedPoints,
		"billing_attempted_at":    now,
		"billing_error_code":      "",
		"charged_points":          0,
	}
	if resp.ModelID > 0 {
		updates["model_id"] = resp.ModelID
	}
	billingClaim := global.GVA_DB.Model(&model.AiImage{}).
		Where("id = ? AND billing_status IN ?", aiImage.ID, []string{"", model.BillingPending}).
		Updates(updates)
	if billingClaim.Error != nil {
		global.GVA_LOG.Error("更新任务成功状态失败", zap.Error(billingClaim.Error))
		return billingClaim.Error
	}
	if billingClaim.RowsAffected != 1 {
		// Another execution already crossed the billing boundary. Never issue a second paid debit.
		var existing model.AiImage
		if err := global.GVA_DB.First(&existing, aiImage.ID).Error; err != nil {
			return err
		}
		if existing.Status == model.StatusCompleted {
			return nil
		}
		return errors.New("图片任务计费边界状态冲突")
	}
	aiImage.TaskID = resp.TaskID
	aiImage.ResultImages = string(resultImagesJSON)
	aiImage.Status = model.StatusCompleted
	aiImage.CompletedAt = &now
	aiImage.BillingStatus = billingStatus
	aiImage.BillingQuantity = billingQuantity
	aiImage.BillingIntendedPoints = intendedPoints
	aiImage.BillingAttemptedAt = &now
	aiImage.BillingErrorCode = ""
	if billingErr := settleImageBilling(context.Background(), aiImage, billingQuantity, s.billingGateway); billingErr != nil {
		reportImageBillingFailure(aiImage, billingErr)
	}
	return nil
}

// markImageOutcomeUnknownAndBill closes a request whose provider outcome is
// unknown using only the price snapshot that was persisted before the request.
// It never derives a new price after the paid boundary. A duplicate worker
// cannot cross this billing claim a second time.
func (s *AiImageService) markImageOutcomeUnknownAndBill(aiImage *model.AiImage) error {
	if aiImage == nil || aiImage.ID == 0 {
		return errors.New("图片任务不存在，无法记录未知结果")
	}
	if !aiImage.ProviderBoundaryTracked || aiImage.ProviderAttemptedAt == nil {
		return errors.New("图片任务尚未越过持久化供应商调用边界，拒绝未知结果计费")
	}
	billingQuantity := aiImage.BillingQuantity
	intendedPoints := aiImage.BillingIntendedPoints
	billingStatus := model.BillingProcessing
	billingErrorCode := ""
	var snapshotErr error
	if billingQuantity <= 0 {
		// Rows created before the pre-provider snapshot invariant cannot be
		// retroactively priced from today's mutable configuration. Keep them
		// non-deletable for explicit reconciliation instead of guessing a debit.
		snapshotErr = errors.New("图片供应商调用前计费快照缺失")
		billingStatus = model.BillingUnknown
		billingErrorCode = imageBillingErrorPointsUnavailable
	}
	now := time.Now()
	const outcomeMessage = "图片供应商可能已执行并计费，但结果或本地交付无法确认；请勿自动重试"
	claim := global.GVA_DB.Model(&model.AiImage{}).
		Where("id = ? AND status = ? AND billing_status IN ?", aiImage.ID, model.StatusProcessing, []string{"", model.BillingPending}).
		Updates(map[string]interface{}{
			"status":                  model.StatusUnknown,
			"error_message":           privateImageStoredError(aiImage, outcomeMessage),
			"completed_at":            now,
			"billing_status":          billingStatus,
			"billing_quantity":        billingQuantity,
			"billing_intended_points": intendedPoints,
			"billing_attempted_at":    now,
			"billing_error_code":      billingErrorCode,
			"charged_points":          0,
		})
	if claim.Error != nil {
		return claim.Error
	}
	if claim.RowsAffected != 1 {
		var existing model.AiImage
		if err := global.GVA_DB.First(&existing, aiImage.ID).Error; err != nil {
			return err
		}
		if existing.Status == model.StatusUnknown && existing.BillingStatus != model.BillingPending && existing.BillingStatus != "" {
			return nil
		}
		return errors.New("图片任务未知结果计费边界状态冲突")
	}
	aiImage.Status = model.StatusUnknown
	aiImage.ErrorMessage = privateImageStoredError(aiImage, outcomeMessage)
	aiImage.CompletedAt = &now
	aiImage.BillingStatus = billingStatus
	aiImage.BillingQuantity = billingQuantity
	aiImage.BillingIntendedPoints = intendedPoints
	aiImage.BillingAttemptedAt = &now
	aiImage.BillingErrorCode = billingErrorCode
	aiImage.ChargedPoints = 0
	if snapshotErr != nil {
		return &imageBillingError{code: imageBillingErrorPointsUnavailable, cause: snapshotErr}
	}
	return settleImageBilling(context.Background(), aiImage, billingQuantity, s.billingGateway)
}

// FailOrphanedImagesOnStartup closes stale work using the durable provider
// boundary. Merely owning processing is not proof that the paid POST was sent.
func (s *AiImageService) FailOrphanedImagesOnStartup() {
	cutoff := time.Now().Add(-10 * time.Minute)
	s.closeStaleAiImages(cutoff, "服务重启前任务尚未开始，已收口为失败", "服务重启前供应商请求尚未发出，已收口为失败")
	s.RecoverStaleImageBillingOnStartup()
}

// GetAiImageList 获取AI图片生成任务列表
// staleTaskTimeout 生成任务最长允许停留在 pending/processing 的时间，超时视为僵尸(处理 goroutine 已死)
const staleTaskTimeout = 30 * time.Minute

// sweepStaleAiImages 对超时任务按是否越过付费边界分别收口。
// 由后台 StartStaleSweeper 定时调用（不再塞进每次列表 GET，避免读接口写库）。
func (s *AiImageService) sweepStaleAiImages() {
	cutoff := time.Now().Add(-staleTaskTimeout)
	s.closeStaleAiImages(cutoff, "等待执行超时，已标记为失败", "供应商请求尚未发出，处理超时已标记为失败")
	if err := s.recoverStaleImageBillings(context.Background(), time.Now()); err != nil {
		global.GVA_LOG.Warn("巡检恢复图片计费失败", zap.Error(err))
	}
}

func (s *AiImageService) closeStaleAiImages(cutoff time.Time, pendingMessage, unattemptedMessage string) {
	now := time.Now()
	if err := global.GVA_DB.Model(&model.AiImage{}).
		Where("status = ? AND updated_at < ?", model.StatusPending, cutoff).
		Updates(map[string]interface{}{
			"status":        model.StatusFailed,
			"error_message": pendingMessage,
			"completed_at":  now,
		}).Error; err != nil {
		global.GVA_LOG.Warn("标记待执行超时图片任务失败", zap.Error(err))
	}
	// New tasks that never persisted provider_attempted_at are safe failures:
	// local mask/reference preparation may have failed, but no paid POST began.
	if err := global.GVA_DB.Model(&model.AiImage{}).
		Where("status = ? AND updated_at < ? AND provider_boundary_tracked = ? AND provider_attempted_at IS NULL",
			model.StatusProcessing, cutoff, true).
		Updates(map[string]interface{}{
			"status":        model.StatusFailed,
			"error_message": unattemptedMessage,
			"completed_at":  now,
		}).Error; err != nil {
		global.GVA_LOG.Warn("标记供应商调用前超时图片任务失败", zap.Error(err))
	}

	// Legacy processing rows predate the durable boundary. Preserve their
	// no-replay safety without retroactively charging an unverifiable request.
	if err := global.GVA_DB.Model(&model.AiImage{}).
		Where("status = ? AND updated_at < ? AND provider_boundary_tracked = ? AND provider_attempted_at IS NULL",
			model.StatusProcessing, cutoff, false).
		Updates(map[string]interface{}{
			"status":        model.StatusUnknown,
			"error_message": "旧版图片任务结果未知，请勿自动重试",
			"completed_at":  now,
		}).Error; err != nil {
		global.GVA_LOG.Warn("标记旧版未知图片任务失败", zap.Error(err))
	}

	var attempted []model.AiImage
	if err := global.GVA_DB.
		Where("status = ? AND updated_at < ? AND provider_attempted_at IS NOT NULL", model.StatusProcessing, cutoff).
		Find(&attempted).Error; err != nil {
		global.GVA_LOG.Warn("查询供应商调用后超时图片任务失败", zap.Error(err))
		return
	}
	for i := range attempted {
		if err := s.markImageOutcomeUnknownAndBill(&attempted[i]); err != nil {
			reportImageBillingFailure(&attempted[i], err)
		}
	}
}

func (s *AiImageService) GetAiImageList(req *request.AiImageSearchRequest, userId uint) ([]response.AiImageResponse, int64, error) {
	var aiImages []model.AiImage
	var total int64

	// Trusted private tasks belong to their owning workflow.
	// They must not appear in the generic image gallery where they could be viewed,
	// searched, or deleted outside that workflow's org-scoped authorization boundary.
	db := global.GVA_DB.Model(&model.AiImage{}).
		Where("created_by = ? AND private_content = ?", userId, false)

	// 关键词搜索(搜索提示词)
	if req.Keyword != "" {
		db = db.Where("prompt LIKE ?", "%"+req.Keyword+"%")
	}

	// 模型筛选
	if req.Model != "" {
		db = db.Where("model = ?", req.Model)
	}

	// 操作类型筛选
	if req.Action != "" {
		db = db.Where("action = ?", req.Action)
	}

	// 状态筛选
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}

	// 业务来源筛选（「只看这张图」的生成历史）
	if req.BizRef != "" {
		db = db.Where("biz_ref = ?", req.BizRef)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取任务总数失败: %v", err)
	}

	// 分页查询
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(req.PageSize).Find(&aiImages).Error; err != nil {
		return nil, 0, fmt.Errorf("查询任务列表失败: %v", err)
	}

	// 转换为响应格式（make 兜底，空列表序列化为 [] 而非 null，避免前端 .map 崩）
	responseList := make([]response.AiImageResponse, 0, len(aiImages))
	for _, aiImage := range aiImages {
		responseList = append(responseList, s.convertToResponse(aiImage))
	}

	return responseList, total, nil
}

// GetAiImage 获取单个AI图片生成任务
func (s *AiImageService) GetAiImage(id uint, userId uint) (*response.AiImageResponse, error) {
	return s.getAiImageByScope(id, userId, 0, false)
}

// GetPrivateAiImage is a narrow trusted-workflow facade. Unlike the generic API,
// it requires the exact owner and billing org and only returns server-created
// PrivateContent tasks. It is intentionally not exposed by ai_image_gen routes.
func (s *AiImageService) GetPrivateAiImage(id, userID, orgID uint) (*response.AiImageResponse, error) {
	if userID == 0 || orgID == 0 {
		return nil, fmt.Errorf("私密图片任务查询参数无效")
	}
	return s.getAiImageByScope(id, userID, orgID, true)
}

func (s *AiImageService) getAiImageByScope(id, userID, orgID uint, private bool) (*response.AiImageResponse, error) {
	var aiImage model.AiImage
	query := global.GVA_DB.Where("id = ? AND created_by = ? AND private_content = ?", id, userID, private)
	if private {
		query = query.Where("org_id = ?", orgID)
	}
	if err := query.First(&aiImage).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("任务不存在或无权限访问")
		}
		return nil, fmt.Errorf("查询任务失败: %v", err)
	}
	resp := s.convertToResponse(aiImage)
	return &resp, nil
}

var errAiImageNotDeletable = errors.New("图片任务尚未进入可删除状态")

const (
	deleteBlockedGenerationInProgress   = "generation_in_progress"
	deleteBlockedBillingInProgress      = "billing_in_progress"
	deleteBlockedBillingOutcomeUnknown  = "billing_outcome_unknown"
	deleteBlockedBillingPendingProvider = "billing_pending_after_provider"
)

func aiImageDeleteBlockedReason(aiImage model.AiImage) string {
	if aiImage.Status == model.StatusPending || aiImage.Status == model.StatusProcessing {
		return deleteBlockedGenerationInProgress
	}
	switch aiImage.BillingStatus {
	case model.BillingProcessing:
		return deleteBlockedBillingInProgress
	case model.BillingUnknown:
		return deleteBlockedBillingOutcomeUnknown
	case "", model.BillingPending:
		if aiImage.ProviderAttemptedAt != nil {
			return deleteBlockedBillingPendingProvider
		}
	}
	return ""
}

func aiImageDeleteBlockedMessage(reason string) string {
	switch reason {
	case deleteBlockedGenerationInProgress:
		return "生成任务仍在等待或处理中，不能删除"
	case deleteBlockedBillingInProgress:
		return "任务计费正在处理，不能删除"
	case deleteBlockedBillingOutcomeUnknown:
		return "任务计费结果尚未确认，不能删除"
	case deleteBlockedBillingPendingProvider:
		return "任务已请求供应商但扣费尚未收口，不能删除"
	default:
		return "任务当前不能删除"
	}
}

func lockAiImagesForDeletion(tx *gorm.DB, ids []uint, userID uint, failedOnly bool) ([]model.AiImage, error) {
	rows := make([]model.AiImage, 0, len(ids))
	query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("created_by = ? AND private_content = ?", userID, false)
	if len(ids) > 0 {
		query = query.Where("id IN ?", ids)
	}
	if failedOnly {
		query = query.Where("status = ?", model.StatusFailed)
	}
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询待删除图片任务失败: %w", err)
	}
	for i := range rows {
		if reason := aiImageDeleteBlockedReason(rows[i]); reason != "" {
			return nil, fmt.Errorf("%w: id=%d, %s", errAiImageNotDeletable, rows[i].ID, aiImageDeleteBlockedMessage(reason))
		}
	}
	return rows, nil
}

func deleteLockedAiImages(tx *gorm.DB, rows []model.AiImage) (int64, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	ids := make([]uint, 0, len(rows))
	for i := range rows {
		ids = append(ids, rows[i].ID)
	}
	result := tx.Where("id IN ?", ids).Delete(&model.AiImage{})
	if result.Error != nil {
		return 0, fmt.Errorf("删除图片任务失败: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// DeleteAiImage 删除AI图片生成任务
func (s *AiImageService) DeleteAiImage(id uint, userId uint) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		rows, err := lockAiImagesForDeletion(tx, []uint{id}, userId, false)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return errors.New("任务不存在或无权限删除")
		}
		_, err = deleteLockedAiImages(tx, rows)
		return err
	})
}

// DeleteFailedAiImages 删除当前用户所有「失败」状态的图片任务，返回删除数量
func (s *AiImageService) DeleteFailedAiImages(userId uint) (int64, error) {
	var deleted int64
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		rows, err := lockAiImagesForDeletion(tx, nil, userId, true)
		if err != nil {
			return err
		}
		deleted, err = deleteLockedAiImages(tx, rows)
		return err
	})
	return deleted, err
}

// BatchDeleteAiImages 按 id 批量删除当前用户的图片任务（用于清理失效/挂图记录），返回删除数量
func (s *AiImageService) BatchDeleteAiImages(ids []uint, userId uint) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var deleted int64
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		rows, err := lockAiImagesForDeletion(tx, ids, userId, false)
		if err != nil {
			return err
		}
		deleted, err = deleteLockedAiImages(tx, rows)
		return err
	})
	return deleted, err
}

// convertToResponse 转换为响应格式
func (s *AiImageService) convertToResponse(aiImage model.AiImage) response.AiImageResponse {
	prompt := aiImage.Prompt
	errorMessage := aiImage.ErrorMessage
	sourceImageList := response.ParseImages(aiImage.SourceImages)
	if aiImage.PrivateContent {
		prompt = ""
		errorMessage = privateImageStoredError(&aiImage, errorMessage)
		sourceImageList = make([]string, 0)
	}
	return response.AiImageResponse{
		ID:                    aiImage.ID,
		CreatedAt:             aiImage.CreatedAt,
		UpdatedAt:             aiImage.UpdatedAt,
		ModelID:               aiImage.ModelID,
		Model:                 aiImage.Model,
		TaskID:                aiImage.TaskID,
		Action:                aiImage.Action,
		Prompt:                prompt,
		AspectRatio:           aiImage.AspectRatio,
		SourceImageList:       sourceImageList,
		ResultImageList:       response.ParseImages(aiImage.ResultImages),
		Status:                aiImage.Status,
		ErrorMessage:          errorMessage,
		CreatedBy:             aiImage.CreatedBy,
		CompletedAt:           aiImage.CompletedAt,
		BillingStatus:         aiImage.BillingStatus,
		BillingQuantity:       aiImage.BillingQuantity,
		BillingIntendedPoints: aiImage.BillingIntendedPoints,
		ChargedPoints:         aiImage.ChargedPoints,
		BillingErrorCode:      aiImage.BillingErrorCode,
		BillingAttemptedAt:    aiImage.BillingAttemptedAt,
		BilledAt:              aiImage.BilledAt,
		CanDelete:             aiImageDeleteBlockedReason(aiImage) == "",
		DeleteBlockedReason:   aiImageDeleteBlockedReason(aiImage),
	}
}

// RecentResultImagesByBizRef 取某业务来源(如 agent:sessionID)最近成功生成的图片 URL（最新在前，每任务取首图）。
// 供 agent 生图工具把"本会话已生成的图片"注入上下文，让跨轮改图能引用上一版图的 URL。
func (s *AiImageService) RecentResultImagesByBizRef(bizRef string, userID uint, limit int) []string {
	urls := make([]string, 0, limit)
	if bizRef == "" || limit <= 0 {
		return urls
	}
	var rows []model.AiImage
	if err := global.GVA_DB.
		Where("biz_ref = ? AND status = ? AND created_by = ? AND private_content = ?", bizRef, model.StatusCompleted, userID, false).
		Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		global.GVA_LOG.Warn("查询会话近期生成图失败", zap.String("bizRef", bizRef), zap.Error(err))
		return urls
	}
	for _, r := range rows {
		imgs := response.ParseImages(r.ResultImages)
		if len(imgs) > 0 {
			urls = append(urls, imgs[0])
		}
	}
	return urls
}

func (s *AiImageService) BatchCreateAiImage(req *request.BatchCreateAiImageRequest, userId, orgId uint) ([]response.AiImageResponse, error) {
	if err := resolveImageModel(req.ModelID, &req.Model); err != nil {
		return nil, err
	}
	if _, ok := s.generatorFactory.GetGeneratorFor(req.ModelID, req.Model); !ok {
		return nil, fmt.Errorf("不支持的模型: %s", req.Model)
	}
	if len(req.ImageUrls) == 0 {
		return nil, fmt.Errorf("至少需要一张图片")
	}
	// 防 SSRF：批量编辑的每张参考图都会被服务端抓取，提交即校验
	if err := ValidateUserImageURLs(req.ImageUrls...); err != nil {
		return nil, err
	}

	results := make([]*model.AiImage, 0, len(req.ImageUrls))
	generateRequests := make([]*request.CreateAiImageRequest, 0, len(req.ImageUrls))

	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		for _, imgURL := range req.ImageUrls {
			sourceImagesJSON, err := json.Marshal([]string{imgURL})
			if err != nil {
				return fmt.Errorf("序列化图片URL列表失败: %v", err)
			}

			aiImage := &model.AiImage{
				ModelID:       imageModelIDPtr(req.ModelID),
				Model:         req.Model,
				Action:        req.Action,
				Prompt:        req.Prompt,
				AspectRatio:   req.AspectRatio,
				SourceImages:  string(sourceImagesJSON),
				Status:        model.StatusPending,
				BillingStatus: model.BillingPending,
				CreatedBy:     &userId,
				OrgID:         orgPtr(orgId),
			}

			if err := tx.Create(aiImage).Error; err != nil {
				return fmt.Errorf("创建任务记录失败: %v", err)
			}

			results = append(results, aiImage)
			generateRequests = append(generateRequests, &request.CreateAiImageRequest{
				ModelID:     req.ModelID,
				Model:       req.Model,
				Action:      req.Action,
				Prompt:      req.Prompt,
				ImageUrls:   []string{imgURL},
				AspectRatio: req.AspectRatio,
				MaskBase64:  req.MaskBase64,
			})
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// 入队异步生成（asynq 持久化，抗重启）；与单张创建一致，不再用裸 goroutine
	enqueueFailures := 0
	for index, aiImage := range results {
		if err := EnqueueAiImageGenerate(aiImage.ID, *generateRequests[index]); err != nil {
			enqueueFailures++
			s.failImage(aiImage, "批量图片生成入队失败: "+err.Error())
			global.GVA_LOG.Error("批量图片生成入队失败", zap.Uint("aiImageId", aiImage.ID), zap.Error(err))
		}
	}
	if enqueueFailures > 0 {
		return nil, fmt.Errorf("%d 个图片任务入队失败，已标记为失败", enqueueFailures)
	}

	// 返回 response 形态（与单张创建/列表一致）
	responses := make([]response.AiImageResponse, 0, len(results))
	for _, aiImage := range results {
		responses = append(responses, s.convertToResponse(*aiImage))
	}
	return responses, nil
}
