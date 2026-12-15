package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model/request"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const generatedCollectionName = "CTR 优化生成图"

type GenerationService struct{}

func (s *GenerationService) CreateGeneration(ctx context.Context, req modelRequest.CreateGenerationRequest, ownerID, orgID uint) (*model.Generation, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或异步任务服务未初始化")
	}
	if ownerID == 0 || orgID == 0 || req.TaskImageID == 0 || strings.TrimSpace(req.Prompt) == "" {
		return nil, fmt.Errorf("生图参数或用户身份无效")
	}
	var taskImage model.TaskImage
	err := global.GVA_DB.WithContext(ctx).Table(model.TaskImage{}.TableName()+" AS i").
		Select("i.*").Joins("JOIN main_image_ctr_tasks t ON t.id = i.task_id AND t.deleted_at IS NULL").
		Where("i.id = ? AND i.deleted_at IS NULL AND t.org_id = ? AND t.status = ?", req.TaskImageID, orgID, model.StatusSucceeded).
		First(&taskImage).Error
	if err != nil {
		return nil, fmt.Errorf("诊断图片不存在、任务未完成或无权访问: %w", err)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认图片模型: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, err
	}
	if err := ensurePointsAvailable(ctx, orgID, ownerID, GenerationPoints); err != nil {
		return nil, err
	}
	generation := model.Generation{
		TaskImageID: taskImage.ID, OrgID: uintPointer(orgID), OwnerID: ownerID,
		SourceAssetID: taskImage.AssetID, Status: model.StatusQueued,
		Prompt: trimText(req.Prompt, 6000), Points: GenerationPoints,
		BillingStatus: model.BillingPending, QueueVersion: 1,
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND org_id = ? AND status = ?", taskImage.TaskID, orgID, model.StatusSucceeded).
			First(&task).Error; err != nil {
			return fmt.Errorf("诊断任务已变化或无权生成: %w", err)
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND task_id = ?", taskImage.ID, task.ID).First(&taskImage).Error; err != nil {
			return fmt.Errorf("锁定诊断图片失败: %w", err)
		}
		var activeGenerations int64
		if err := tx.Model(&model.Generation{}).
			Where("task_image_id = ? AND status IN ?", taskImage.ID,
				[]string{model.StatusQueued, model.StatusProcessing, model.StatusBillingFailed}).
			Count(&activeGenerations).Error; err != nil {
			return fmt.Errorf("检查已有生图任务失败: %w", err)
		}
		if activeGenerations > 0 {
			return fmt.Errorf("该图片已有生成中或待结算的优化任务")
		}
		var orgInFlight int64
		if err := tx.Model(&model.Generation{}).
			Where("org_id = ? AND status IN ?", orgID, []string{model.StatusQueued, model.StatusProcessing}).
			Count(&orgInFlight).Error; err != nil {
			return fmt.Errorf("检查在途生图任务失败: %w", err)
		}
		if orgInFlight >= MaxInFlightGenerationsPerOrg {
			return fmt.Errorf("当前组织已有 %d 个生图任务在处理中，请稍后再试", orgInFlight)
		}
		if err := tx.Create(&generation).Error; err != nil {
			return fmt.Errorf("创建生图任务失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueGenerationTask(&generation); err != nil {
		markGenerationEnqueueFailed(generation.ID, orgID, err)
		return nil, err
	}
	return &generation, nil
}

func (s *GenerationService) RetryGeneration(ctx context.Context, id, orgID uint) (*model.Generation, error) {
	var generation model.Generation
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, orgID).First(&generation).Error; err != nil {
			return fmt.Errorf("生图任务不存在或无权重试: %w", err)
		}
		if generation.Status != model.StatusFailed && generation.Status != model.StatusBillingFailed {
			return fmt.Errorf("当前生图状态不允许重试: %s", generation.Status)
		}
		updates := map[string]any{"queue_version": gorm.Expr("queue_version + 1"), "error_message": "", "finished_at": nil}
		if generation.Status == model.StatusFailed {
			updates["status"] = model.StatusQueued
		} else {
			updates["status"] = model.StatusBillingFailed
		}
		if err := tx.Model(&generation).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新生图重试状态失败: %w", err)
		}
		return tx.Where("id = ?", generation.ID).First(&generation).Error
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueGenerationTask(&generation); err != nil {
		markGenerationEnqueueFailed(generation.ID, orgID, err)
		return nil, err
	}
	return &generation, nil
}

func (s *GenerationService) HandleGenerateTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	mode, generation, err := claimGeneration(ctx, payload.ID)
	if err != nil {
		return err
	}
	if mode == "done" {
		return nil
	}
	if mode == "billing" {
		err := chargeGeneration(ctx, generation.ID)
		if err != nil && !shouldRetry(ctx) {
			notifyFailure("主图 CTR 生图积分结算失败", fmt.Sprintf("generationId=%d error=%s", generation.ID, safeError(err)), billingDedupKey(generation.OrgID))
		}
		return err
	}
	if err := s.generate(ctx, generation); err != nil {
		markGenerationFailure(ctx, generation.ID, err)
		return err
	}
	err = chargeGeneration(ctx, generation.ID)
	if err != nil && !shouldRetry(ctx) {
		notifyFailure("主图 CTR 生图积分结算失败", fmt.Sprintf("generationId=%d error=%s", generation.ID, safeError(err)), billingDedupKey(generation.OrgID))
	}
	return err
}

func (s *GenerationService) generate(ctx context.Context, generation *model.Generation) error {
	source, err := mediaService.Service.Asset.GetAssetDelivery(ctx, generation.SourceAssetID, *generation.OrgID)
	if err != nil {
		return fmt.Errorf("读取生图参考素材失败: %w", err)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return fmt.Errorf("读取默认图片模型失败: %w", err)
	}
	generated, mimeType, err := generateImageEdit(ctx, imageModel, source.Content, source.MIMEType, generation.Prompt)
	if err != nil {
		return err
	}
	collectionID, err := ensureGeneratedCollection(ctx, *generation.OrgID, generation.OwnerID)
	if err != nil {
		return err
	}
	asset, duplicate, err := registerGeneratedAsset(generated, mimeType, collectionID, generation.OwnerID, *generation.OrgID)
	if err != nil {
		return err
	}
	if !duplicate {
		metadata := map[string]any{
			"source": "main_image_ctr", "generationId": generation.ID,
			"taskImageId": generation.TaskImageID, "sourceAssetId": generation.SourceAssetID,
			"prompt": generation.Prompt,
		}
		// 走 media_library 的 Service 更新元数据,不跨插件直写 media_assets 表
		if err := mediaService.Service.Asset.UpdateAssetAIMetadata(asset.ID, *generation.OrgID,
			trimText("主图 CTR 优化生成图。提示词："+generation.Prompt, 9000),
			datatypes.JSON([]byte(`["CTR优化","AI生成"]`)), jsonValue(metadata, "{}")); err != nil {
			global.GVA_LOG.Warn("生成图已入库但来源元数据更新失败", zap.Error(err), zap.Uint("assetId", asset.ID), zap.Uint("generationId", generation.ID))
		}
	}
	modelID := imageModel.ID
	result := global.GVA_DB.WithContext(ctx).Model(&model.Generation{}).Where("id = ? AND status = ?", generation.ID, model.StatusProcessing).
		Updates(map[string]any{
			"generated_asset_id": asset.ID, "model_id": &modelID, "model_name": imageModel.Name,
			"billing_status": model.BillingPending, "error_message": "",
		})
	if result.Error != nil {
		return fmt.Errorf("保存生图任务结果失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("保存生图任务结果失败: 更新行数为 %d", result.RowsAffected)
	}
	return nil
}

func claimGeneration(ctx context.Context, id uint) (string, *model.Generation, error) {
	var generation model.Generation
	mode := "done"
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&generation).Error; err != nil {
			return fmt.Errorf("领取生图任务失败: %w", err)
		}
		switch generation.Status {
		case model.StatusSucceeded:
			mode = "done"
			return nil
		case model.StatusBillingFailed:
			mode = "billing"
			return nil
		case model.StatusQueued, model.StatusProcessing:
			if generation.GeneratedAssetID != nil {
				mode = "billing"
				return nil
			}
			mode = "generate"
			now := time.Now()
			return tx.Model(&generation).Updates(map[string]any{
				"status": model.StatusProcessing, "started_at": &now, "error_message": "",
			}).Error
		default:
			return fmt.Errorf("生图任务状态不可执行: %s", generation.Status)
		}
	})
	return mode, &generation, err
}

func registerGeneratedAsset(content []byte, mimeType string, collectionID *uint, ownerID, orgID uint) (*mediaModel.MediaAsset, bool, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	extension := extensionForMIME(mimeType)
	part, err := writer.CreateFormFile("files", "ctr-generated-"+time.Now().Format("20060102-150405")+extension)
	if err != nil {
		return nil, false, fmt.Errorf("创建生成图上传表单失败: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return nil, false, fmt.Errorf("写入生成图上传表单失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, false, fmt.Errorf("关闭生成图上传表单失败: %w", err)
	}
	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		return nil, false, fmt.Errorf("创建生成图上传请求失败: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(24 << 20); err != nil {
		return nil, false, fmt.Errorf("解析生成图上传表单失败: %w", err)
	}
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if request.MultipartForm == nil {
		return nil, false, fmt.Errorf("生成图上传表单为空")
	}
	files := request.MultipartForm.File["files"]
	if len(files) != 1 {
		return nil, false, fmt.Errorf("生成图上传表单文件数量异常: %d", len(files))
	}
	result, err := mediaService.Service.Asset.UploadAssets(files, collectionID, ownerID, orgID)
	if err != nil {
		return nil, false, fmt.Errorf("生成图写入素材库失败: %w", err)
	}
	if len(result.Items) != 1 || result.Items[0].Asset == nil {
		message := "素材库未返回生成图记录"
		if len(result.Items) == 1 && result.Items[0].Error != "" {
			message = result.Items[0].Error
		}
		return nil, false, fmt.Errorf("生成图写入素材库失败: %s", message)
	}
	item := result.Items[0]
	if item.Error != "" && !item.Duplicate {
		return nil, false, fmt.Errorf("生成图写入素材库失败: %s", item.Error)
	}
	if item.Duplicate && collectionID != nil {
		if err := mediaService.Service.Collection.AddAssetsToCollection(mediaRequest.AssetCollectionRequest{
			CollectionID: *collectionID, AssetIDs: []uint{item.Asset.ID},
		}, orgID); err != nil {
			return nil, false, fmt.Errorf("重复生成图加入素材集失败: %w", err)
		}
	}
	return item.Asset, item.Duplicate, nil
}

func ensureGeneratedCollection(ctx context.Context, orgID, ownerID uint) (*uint, error) {
	var collection mediaModel.MediaCollection
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The media library has no unique collection-name constraint, so serialize creation per org.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", int32(0x435452), int32(orgID)).Error; err != nil {
			return fmt.Errorf("锁定 CTR 生成图素材集失败: %w", err)
		}
		err := tx.Where("org_id = ? AND name = ?", orgID, generatedCollectionName).First(&collection).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("查询 CTR 生成图素材集失败: %w", err)
		}
		orgIDCopy := orgID
		collection = mediaModel.MediaCollection{
			OrgID: &orgIDCopy, OwnerID: ownerID, Name: generatedCollectionName,
			Description: "主图 CTR 诊断插件自动生成的优化图片", SortOrder: 20,
		}
		if err := tx.Create(&collection).Error; err != nil {
			return fmt.Errorf("创建 CTR 生成图素材集失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &collection.ID, nil
}

func markGenerationFailure(ctx context.Context, id uint, cause error) {
	status := model.StatusFailed
	// 重入队(queued)语义上未结束,finished_at 置空;只有终态 failed 才记结束时间
	var finishedAt *time.Time
	if shouldRetry(ctx) {
		status = model.StatusQueued
	} else {
		now := time.Now()
		finishedAt = &now
	}
	message := safeError(cause)
	if err := global.GVA_DB.Model(&model.Generation{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "error_message": message, "finished_at": finishedAt}).Error; err != nil {
		global.GVA_LOG.Error("记录生图失败状态失败", zap.Error(err), zap.Uint("generationId", id))
	}
	if status == model.StatusFailed {
		notifyFailure("主图 CTR 优化生图失败", fmt.Sprintf("generationId=%d error=%s", id, message), fmt.Sprintf("main-image-ctr:generate:%d", id))
	}
}

func markGenerationEnqueueFailed(id, orgID uint, cause error) {
	if err := global.GVA_DB.Model(&model.Generation{}).Where("id = ? AND org_id = ?", id, orgID).
		Updates(map[string]any{"status": model.StatusFailed, "error_message": safeError(cause)}).Error; err != nil {
		global.GVA_LOG.Error("记录生图入队失败状态失败", zap.Error(err), zap.Uint("generationId", id), zap.Uint("orgId", orgID))
	}
}

func extensionForMIME(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}
