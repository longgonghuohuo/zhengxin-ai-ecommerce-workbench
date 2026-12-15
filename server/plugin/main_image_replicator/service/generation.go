package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	imageGenService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var generationSlots = make(chan struct{}, 2)

func (s *TaskService) HandleResultTask(ctx context.Context, asyncTask *asynq.Task) error {
	payload, err := decodeAsyncPayload(asyncTask)
	if err != nil {
		return err
	}
	result, task, done, err := claimResultTask(ctx, payload.ID, payload.Version)
	if err != nil {
		return err
	}
	if done {
		return nil
	}
	select {
	case generationSlots <- struct{}{}:
		defer func() { <-generationSlots }()
	case <-ctx.Done():
		cause := errors.New("等待图片生成并发槽超时，尚未调用供应商；请显式重试")
		markResultFailure(result.ID, task.ID, cause)
		return cause
	}
	if err := executeResult(ctx, task, result); err != nil {
		markResultFailure(result.ID, task.ID, err)
		return err
	}
	return nil
}

func claimResultTask(ctx context.Context, id uint, version int) (*model.Result, *model.Task, bool, error) {
	var result model.Result
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&result).Error; err != nil {
			return fmt.Errorf("领取主图结果任务失败: %w", err)
		}
		if result.QueueVersion != version {
			done = true
			return nil
		}
		if err := tx.Where("id = ?", result.TaskID).First(&task).Error; err != nil {
			return fmt.Errorf("查询主图父任务失败: %w", err)
		}
		if task.Status != model.TaskStatusGenerating && task.Status != model.TaskStatusPartialSucceeded {
			if result.Status == model.ResultStatusSucceeded {
				done = true
				return nil
			}
			return fmt.Errorf("主图父任务状态不可生成: %s", task.Status)
		}
		switch result.Status {
		case model.ResultStatusSucceeded:
			done = true
			return nil
		case model.ResultStatusProcessing:
			done = true
			return nil
		case model.ResultStatusQueued:
			now := time.Now()
			updates := map[string]any{"status": model.ResultStatusProcessing, "error_message": "", "finished_at": nil}
			if result.StartedAt == nil {
				updates["started_at"] = &now
				result.StartedAt = &now
			}
			if err := tx.Model(&result).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新结果处理状态失败: %w", err)
			}
			result.Status = model.ResultStatusProcessing
			return nil
		default:
			return fmt.Errorf("结果任务状态不可执行: %s", result.Status)
		}
	})
	return &result, &task, done, err
}

func executeResult(ctx context.Context, task *model.Task, result *model.Result) error {
	if task == nil || result == nil || task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("主图任务、结果或组织标识无效")
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *task.OrgID); err != nil {
		return fmt.Errorf("企业 AI 余额校验失败: %w", err)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return fmt.Errorf("读取默认图片模型失败: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return err
	}
	productRelations := make([]model.TaskAsset, 0, task.ProductCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ? AND role = ?", task.ID, model.AssetRoleProduct).
		Order("position ASC").Find(&productRelations).Error; err != nil {
		return fmt.Errorf("查询产品图关系失败: %w", err)
	}
	if len(productRelations) != task.ProductCount {
		return fmt.Errorf("产品图数量不完整: got=%d want=%d", len(productRelations), task.ProductCount)
	}
	inputs := make([]imageInput, 0, len(productRelations)+1)
	for _, relation := range productRelations {
		delivery, err := mediaService.Service.Asset.GetAssetDelivery(ctx, relation.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取产品图失败: assetId=%d: %w", relation.AssetID, err)
		}
		inputs = append(inputs, imageInput{Content: delivery.Content, MIMEType: delivery.MIMEType, Filename: delivery.Filename})
	}
	referenceAsset, err := mediaService.Service.Asset.FindAsset(result.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取参考主图元数据失败: assetId=%d: %w", result.ReferenceAssetID, err)
	}
	outputWidth, outputHeight := result.OutputWidth, result.OutputHeight
	if outputWidth <= 0 || outputHeight <= 0 {
		outputWidth, outputHeight, err = outputSizeForReference(referenceAsset.Width, referenceAsset.Height)
		if err != nil {
			return fmt.Errorf("计算参考主图输出比例失败: assetId=%d: %w", result.ReferenceAssetID, err)
		}
	}
	reference, err := mediaService.Service.Asset.GetAssetDelivery(ctx, result.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取参考主图失败: assetId=%d: %w", result.ReferenceAssetID, err)
	}
	inputs = append(inputs, imageInput{Content: reference.Content, MIMEType: reference.MIMEType, Filename: reference.Filename})
	prompt := generationPromptForOutput(*result, referenceAsset.Width, referenceAsset.Height, outputWidth, outputHeight)
	generated, mimeType, err := generateImageEdit(ctx, imageModel, inputs, prompt, outputWidth, outputHeight)
	if err != nil {
		return err
	}
	assetID, err := registerGeneratedAsset(generated, mimeType, task.OwnerID, *task.OrgID, *task.SourceOrgID, task.ID, result.Slot)
	if err != nil {
		return err
	}
	finishedAt := time.Now()
	modelID := imageModel.ID
	updated := global.GVA_DB.WithContext(ctx).Model(result).Where("status = ?", model.ResultStatusProcessing).Updates(map[string]any{
		"generated_asset_id": assetID, "status": model.ResultStatusSucceeded,
		"reference_width": referenceAsset.Width, "reference_height": referenceAsset.Height,
		"output_width": outputWidth, "output_height": outputHeight,
		"output_aspect_ratio": aspectRatioLabel(referenceAsset.Width, referenceAsset.Height),
		"model_id":            &modelID, "model_name": modelDisplayName(imageModel),
		"error_message": "", "finished_at": &finishedAt,
	})
	if updated.Error != nil {
		return fmt.Errorf("保存第 %d 张主图结果失败: %w", result.Slot, updated.Error)
	}
	if updated.RowsAffected != 1 {
		return fmt.Errorf("保存第 %d 张主图结果失败: 更新行数为 %d", result.Slot, updated.RowsAffected)
	}
	orgID := *task.OrgID
	ownerID := task.OwnerID
	imageGenService.DeductImage(&orgID, &ownerID, imageModel.ID, modelDisplayName(imageModel), 1, fmt.Sprintf("主图视觉复刻 task=%d slot=%d", task.ID, result.Slot))
	return refreshTaskState(ctx, task.ID)
}

func generationPromptForOutput(result model.Result, referenceWidth, referenceHeight, outputWidth, outputHeight int) string {
	if result.OutputWidth > 0 && result.OutputHeight > 0 {
		return result.Prompt
	}
	override := fmt.Sprintf(`系统比例强制覆盖：这是 V1 历史任务重试。忽略下方旧提示词中任何固定尺寸、统一竖版或冲突比例要求；必须继承参考图 %dx%d（%s），输出 %dx%d，并保持相同构图比例。下方旧提示词仅保留商品真实性和视觉内容要求。

`, referenceWidth, referenceHeight, aspectRatioLabel(referenceWidth, referenceHeight), outputWidth, outputHeight)
	return trimText(override+result.Prompt, 7000)
}

func registerGeneratedAsset(content []byte, mimeType string, ownerID, orgID, sourceOrgID, taskID uint, slot int) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := fmt.Sprintf("main-image-%d-%d-%s%s", taskID, slot, time.Now().Format("20060102-150405"), extensionForMIME(mimeType))
	part, err := writer.CreateFormFile("files", filename)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传字段失败: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return 0, fmt.Errorf("写入生成图上传字段失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return 0, fmt.Errorf("关闭生成图上传表单失败: %w", err)
	}
	request, err := http.NewRequest(http.MethodPost, "/", &body)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传请求失败: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(24 << 20); err != nil {
		return 0, fmt.Errorf("解析生成图上传表单失败: %w", err)
	}
	if request.MultipartForm == nil {
		return 0, errors.New("解析生成图上传表单失败: multipart form 为空")
	}
	defer func() {
		if err := request.MultipartForm.RemoveAll(); err != nil {
			global.GVA_LOG.Warn("清理主图生成临时文件失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Int("slot", slot))
		}
	}()
	uploaded, err := mediaService.Service.Asset.UploadAssetsWithSource(request.MultipartForm.File["files"], nil, ownerID, orgID, sourceOrgID)
	if err != nil {
		return 0, fmt.Errorf("生成图写入素材库失败: %w", err)
	}
	if len(uploaded.Items) != 1 || uploaded.Items[0].Asset == nil {
		message := "素材库未返回生成图记录"
		if len(uploaded.Items) == 1 && uploaded.Items[0].Error != "" {
			message = uploaded.Items[0].Error
		}
		return 0, fmt.Errorf("生成图写入素材库失败: %s", message)
	}
	item := uploaded.Items[0]
	if item.Error != "" && !item.Duplicate {
		return 0, fmt.Errorf("生成图写入素材库失败: %s", item.Error)
	}
	// 企业素材库按内容哈希去重。重复内容可能属于已有业务素材，不能覆盖其标签和来源。
	if !item.Duplicate {
		metadata, err := json.Marshal(map[string]any{
			"source": "main_image_replicator", "taskId": taskID, "slot": slot,
		})
		if err != nil {
			return 0, fmt.Errorf("编码主图生成元数据失败: %w", err)
		}
		description := fmt.Sprintf("主图视觉复刻任务 #%d 的第 %d 张结果", taskID, slot)
		if err := mediaService.Service.Asset.UpdateAssetAIMetadata(item.Asset.ID, orgID, description,
			datatypes.JSON([]byte(`["AI生成","AI主图","视觉复刻"]`)), datatypes.JSON(metadata)); err != nil {
			global.GVA_LOG.Warn("主图已入素材库但元数据更新失败", zap.Error(err), zap.Uint("assetId", item.Asset.ID), zap.Uint("taskId", taskID), zap.Int("slot", slot))
		}
	}
	return item.Asset.ID, nil
}

func markResultFailure(resultID, taskID uint, cause error) {
	status := model.ResultStatusFailed
	updates := map[string]any{"status": status, "error_message": safeError(cause)}
	if status == model.ResultStatusFailed {
		now := time.Now()
		updates["finished_at"] = &now
	}
	if err := global.GVA_DB.Model(&model.Result{}).Where("id = ?", resultID).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录主图结果失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	if status == model.ResultStatusFailed {
		if err := refreshTaskState(context.Background(), taskID); err != nil {
			global.GVA_LOG.Error("聚合主图父任务状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
		}
		notifyFailure("主图单图生成失败", fmt.Sprintf("taskId=%d resultId=%d error=%s", taskID, resultID, safeError(cause)), fmt.Sprintf("main-image-replicator:generate:%d", resultID))
	}
}

func refreshTaskState(ctx context.Context, taskID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", taskID).First(&task).Error; err != nil {
			return fmt.Errorf("锁定主图父任务失败: %w", err)
		}
		results := make([]model.Result, 0, model.OutputCount)
		if err := tx.Select("status").Where("task_id = ?", taskID).Find(&results).Error; err != nil {
			return fmt.Errorf("查询主图结果状态失败: %w", err)
		}
		statuses := make([]string, 0, len(results))
		for _, result := range results {
			statuses = append(statuses, result.Status)
		}
		status, succeeded, terminal, err := aggregateResultStatuses(statuses)
		if err != nil {
			return err
		}
		updates := map[string]any{"status": status, "result_count": succeeded}
		if terminal {
			now := time.Now()
			updates["finished_at"] = &now
		} else {
			updates["finished_at"] = nil
		}
		updated := tx.Model(&task).Updates(updates)
		if updated.Error != nil {
			return fmt.Errorf("更新主图父任务状态失败: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("更新主图父任务状态失败: 更新行数为 %d", updated.RowsAffected)
		}
		return nil
	})
}
