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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (s *TaskService) HandleResultTask(ctx context.Context, asyncTask *asynq.Task) error {
	payload, err := decodeAsyncPayload(asyncTask)
	if err != nil {
		return err
	}
	result, task, done, err := claimResultTask(ctx, payload.ID)
	if err != nil {
		return err
	}
	if done {
		return nil
	}
	if err := executeResult(ctx, task, result); err != nil {
		markResultFailure(ctx, result.ID, task.ID, err)
		return err
	}
	return nil
}

func claimResultTask(ctx context.Context, id uint) (*model.Result, *model.Task, bool, error) {
	var result model.Result
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&result).Error; err != nil {
			return fmt.Errorf("领取买家秀结果任务失败: %w", err)
		}
		if err := tx.Where("id = ?", result.TaskID).First(&task).Error; err != nil {
			return fmt.Errorf("查询买家秀父任务失败: %w", err)
		}
		if task.Status != model.TaskStatusGenerating && task.Status != model.TaskStatusPartialSucceeded {
			if result.Status == model.ResultStatusSucceeded {
				done = true
				return nil
			}
			return fmt.Errorf("买家秀父任务状态不可生成: %s", task.Status)
		}
		switch result.Status {
		case model.ResultStatusSucceeded:
			done = true
			return nil
		case model.ResultStatusQueued, model.ResultStatusProcessing:
			now := time.Now()
			updates := map[string]any{"status": model.ResultStatusProcessing, "error_message": "", "finished_at": nil}
			if result.StartedAt == nil {
				updates["started_at"] = &now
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
	if task == nil || result == nil || task.OrgID == nil {
		return fmt.Errorf("买家秀任务、结果或组织标识无效")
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
		return fmt.Errorf("查询商品图关系失败: %w", err)
	}
	if len(productRelations) != task.ProductCount {
		return fmt.Errorf("商品图数量不完整: got=%d want=%d", len(productRelations), task.ProductCount)
	}
	// 商品图是商品事实的唯一来源，不再附加任何参考图。
	inputs := make([]imageInput, 0, len(productRelations))
	for _, relation := range productRelations {
		delivery, err := mediaService.Service.Asset.GetAssetDelivery(ctx, relation.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取商品图失败: assetId=%d: %w", relation.AssetID, err)
		}
		inputs = append(inputs, imageInput{Content: delivery.Content, MIMEType: delivery.MIMEType, Filename: delivery.Filename})
	}
	generated, mimeType, err := generateImageEdit(ctx, imageModel, inputs, result.Prompt)
	if err != nil {
		return err
	}
	assetID, err := registerGeneratedAsset(generated, mimeType, task.OwnerID, *task.OrgID, task.ID, result.Slot, task.Scene, result.VisualRole)
	if err != nil {
		return err
	}
	finishedAt := time.Now()
	modelID := imageModel.ID
	updated := global.GVA_DB.WithContext(ctx).Model(result).Where("status = ?", model.ResultStatusProcessing).Updates(map[string]any{
		"generated_asset_id": assetID, "status": model.ResultStatusSucceeded,
		"model_id": &modelID, "model_name": modelDisplayName(imageModel),
		"error_message": "", "finished_at": &finishedAt,
	})
	if updated.Error != nil {
		return fmt.Errorf("保存第 %d 张买家秀结果失败: %w", result.Slot, updated.Error)
	}
	if updated.RowsAffected != 1 {
		return fmt.Errorf("保存第 %d 张买家秀结果失败: 更新行数为 %d", result.Slot, updated.RowsAffected)
	}
	return refreshTaskState(ctx, task.ID)
}

func registerGeneratedAsset(content []byte, mimeType string, ownerID, orgID, taskID uint, slot int, sceneValue, visualRole string) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := fmt.Sprintf("buyer-show-%d-%d-%s%s", taskID, slot, time.Now().Format("20060102-150405"), extensionForMIME(mimeType))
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
			global.GVA_LOG.Warn("清理买家秀生成临时文件失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Int("slot", slot))
		}
	}()
	uploaded, err := mediaService.Service.Asset.UploadAssets(request.MultipartForm.File["files"], nil, ownerID, orgID)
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
	// 企业素材库按内容哈希去重。重复内容可能属于已有业务素材，不能覆盖其描述、标签和来源。
	if !item.Duplicate {
		label := sceneLabel(sceneValue)
		tags, err := json.Marshal([]string{"AI生成", "买家秀", label})
		if err != nil {
			return 0, fmt.Errorf("编码买家秀素材标签失败: %w", err)
		}
		metadata, err := json.Marshal(map[string]any{
			"source": "buyer_show_photographer", "taskId": taskID, "slot": slot,
			"scene": sceneValue, "visualRole": visualRole,
		})
		if err != nil {
			return 0, fmt.Errorf("编码买家秀素材元数据失败: %w", err)
		}
		description := fmt.Sprintf("AI真实买家秀任务 #%d 的第 %d 张（%s / %s）", taskID, slot, label, visualRole)
		if err := mediaService.Service.Asset.UpdateAssetAIMetadata(item.Asset.ID, orgID, description,
			datatypes.JSON(tags), datatypes.JSON(metadata)); err != nil {
			global.GVA_LOG.Warn("买家秀已入素材库但元数据更新失败", zap.Error(err), zap.Uint("assetId", item.Asset.ID), zap.Uint("taskId", taskID), zap.Int("slot", slot))
		}
	}
	return item.Asset.ID, nil
}

func markResultFailure(ctx context.Context, resultID, taskID uint, cause error) {
	status := model.ResultStatusFailed
	if shouldRetry(ctx) {
		status = model.ResultStatusQueued
	}
	updates := map[string]any{"status": status, "error_message": safeError(cause)}
	if status == model.ResultStatusFailed {
		now := time.Now()
		updates["finished_at"] = &now
	}
	if err := global.GVA_DB.Model(&model.Result{}).Where("id = ?", resultID).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录买家秀结果失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	if status == model.ResultStatusFailed {
		if err := refreshTaskState(context.Background(), taskID); err != nil {
			global.GVA_LOG.Error("聚合买家秀父任务状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
		}
		notifyFailure("买家秀单图生成失败", fmt.Sprintf("taskId=%d resultId=%d error=%s", taskID, resultID, safeError(cause)), fmt.Sprintf("buyer-show-photographer:generate:%d", resultID))
	}
}

func refreshTaskState(ctx context.Context, taskID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", taskID).First(&task).Error; err != nil {
			return fmt.Errorf("锁定买家秀父任务失败: %w", err)
		}
		results := make([]model.Result, 0, model.OutputCount)
		if err := tx.Select("status").Where("task_id = ?", taskID).Find(&results).Error; err != nil {
			return fmt.Errorf("查询买家秀结果状态失败: %w", err)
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
			return fmt.Errorf("更新买家秀父任务状态失败: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("更新买家秀父任务状态失败: 更新行数为 %d", updated.RowsAffected)
		}
		return nil
	})
}
