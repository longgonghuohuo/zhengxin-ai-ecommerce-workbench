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

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	visualCore "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_core/service"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// executeResult 生成单个槽位。输入图的顺序由 buildInputLayout 统一决定，
// 与提示词里的「图1 / 图2」一一对应，错位会直接导致换装换错对象。
func (s *TaskService) executeResult(ctx context.Context, task *model.Task, result *model.Result) error {
	if task == nil || result == nil || task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("服饰生图任务、结果或组织标识无效")
	}
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	rule, err := lookupOperation(task.Operation)
	if err != nil {
		return err
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *task.OrgID); err != nil {
		return fmt.Errorf("企业 AI 余额校验失败: %w", err)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return fmt.Errorf("读取默认图片模型失败: %w", err)
	}
	if err := visualCore.ValidateImageEditModel(imageModel); err != nil {
		return err
	}

	relations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Find(&relations).Error; err != nil {
		return fmt.Errorf("查询服饰生图输入素材失败: %w", err)
	}
	inputs, err := buildOrderedInputs(ctx, rule, relations, *task.OrgID)
	if err != nil {
		return err
	}

	charge, err := visualCore.ReserveImage(ctx, *task.OrgID, task.OwnerID, fmt.Sprintf("apparel_visual:result:%d", result.ID), result.QueueVersion, imageModel)
	if err != nil {
		return err
	}
	defer charge.Release()
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	generated, err := visualCore.ImageEdit(ctx, visualCore.ImageEditInput{
		Model:  imageModel,
		Inputs: inputs,
		Prompt: result.Prompt,
		Width:  task.OutputWidth,
		Height: task.OutputHeight,
	})
	if err != nil {
		return err
	}
	assetID, err := registerGeneratedAsset(generated, rule, task.OwnerID, *task.OrgID, *task.SourceOrgID, task.ID, result.Slot)
	if err != nil {
		return err
	}

	finishedAt := time.Now()
	modelID := imageModel.ID
	if err := charge.SaveSuccess(ctx, func(tx *gorm.DB) error {
		updated := tx.Model(result).Where("status = ?", model.ResultStatusProcessing).Updates(map[string]any{
			"generated_asset_id": assetID, "status": model.ResultStatusSucceeded,
			"model_id": &modelID, "model_name": modelDisplayName(imageModel),
			"error_message": "", "finished_at": &finishedAt,
		})
		if updated.Error != nil {
			return fmt.Errorf("保存第 %d 张服饰生图结果失败: %w", result.Slot, updated.Error)
		}
		if updated.RowsAffected != 1 {
			// 行数为 0 说明槽位已被取消或被另一个 worker 抢先写过，不能当成功。
			return fmt.Errorf("保存第 %d 张服饰生图结果失败: 更新行数为 %d", result.Slot, updated.RowsAffected)
		}
		return nil
	}); err != nil {
		return err
	}
	return refreshTaskState(ctx, task.ID)
}

// buildOrderedInputs 按 buildInputLayout 定下的顺序读出素材内容，缺必填角色直接失败。
// 顺序必须与创建任务时生成提示词所用的完全一致 —— 提示词里的「图1 / 图2」正是按它编号的，
// 两边一旦分叉，换装就会换错对象。所以这里绝不能自己另排一套顺序。
func buildOrderedInputs(ctx context.Context, rule operationRule, relations []model.TaskAsset, orgID uint) ([]visualCore.ImageInput, error) {
	counts := make(map[string]int, len(rule.Slots))
	for _, relation := range relations {
		counts[relation.Role]++
	}
	titles := make(map[string]string, len(rule.Slots))
	for _, slot := range rule.Slots {
		titles[slot.Role] = slot.Title
		if counts[slot.Role] < slot.MinCount {
			return nil, fmt.Errorf("「%s」素材不完整: got=%d want>=%d", slot.Title, counts[slot.Role], slot.MinCount)
		}
	}
	layout := buildInputLayout(rule, relations)
	inputs := make([]visualCore.ImageInput, 0, len(layout.Ordered))
	for _, asset := range layout.Ordered {
		delivery, err := mediaService.Service.Asset.GetAssetDelivery(ctx, asset.AssetID, orgID)
		if err != nil {
			return nil, fmt.Errorf("读取「%s」素材失败: assetId=%d: %w", titles[asset.Role], asset.AssetID, err)
		}
		inputs = append(inputs, visualCore.ImageInput{
			Content: delivery.Content, MIMEType: delivery.MIMEType, Filename: delivery.Filename,
		})
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("服饰生图任务没有可用输入素材")
	}
	return inputs, nil
}

// registerGeneratedAsset 把生成图写进素材库并打上可检索的标签与来源元数据。
func registerGeneratedAsset(generated visualCore.ImageEditOutput, rule operationRule, ownerID, orgID, sourceOrgID, taskID uint, slot int) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := fmt.Sprintf("%s-%d-%d-%s%s", rule.Operation, taskID, slot,
		time.Now().Format("20060102-150405"), visualCore.ExtensionForMIME(generated.MIMEType))
	part, err := writer.CreateFormFile("files", filename)
	if err != nil {
		return 0, fmt.Errorf("创建生成图上传字段失败: %w", err)
	}
	if _, err := part.Write(generated.Content); err != nil {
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
			global.GVA_LOG.Warn("清理服饰生图临时文件失败",
				zap.Error(err), zap.Uint("taskId", taskID), zap.Int("slot", slot))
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
	// 素材库按内容哈希去重；命中重复时不能覆盖既有素材的标签与来源。
	if !item.Duplicate {
		metadata, err := json.Marshal(map[string]any{
			"source": "apparel_visual", "operation": rule.Operation, "taskId": taskID, "slot": slot,
		})
		if err != nil {
			return 0, fmt.Errorf("编码服饰生图元数据失败: %w", err)
		}
		description := fmt.Sprintf("%s任务 #%d 的第 %d 张结果", rule.Title, taskID, slot)
		tags, err := json.Marshal([]string{"AI生成", "服饰饰品", rule.Title})
		if err != nil {
			return 0, fmt.Errorf("编码服饰生图标签失败: %w", err)
		}
		if err := mediaService.Service.Asset.UpdateAssetAIMetadata(item.Asset.ID, orgID, description,
			datatypes.JSON(tags), datatypes.JSON(metadata)); err != nil {
			global.GVA_LOG.Warn("服饰生图已入素材库但元数据更新失败",
				zap.Error(err), zap.Uint("assetId", item.Asset.ID), zap.Uint("taskId", taskID), zap.Int("slot", slot))
		}
	}
	return item.Asset.ID, nil
}

// markResultFailure 记录槽位失败并触发告警。
// 这条链路无人值守，失败必须同时留在数据库、日志和通知中心三处。
func markResultFailure(resultID, taskID uint, cause error) {
	global.GVA_LOG.Error("服饰槽位处理失败，已成功图保持不变", zap.Error(cause), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	if err := recordResultFailure(resultID, cause); err != nil {
		global.GVA_LOG.Error("记录服饰生图结果失败状态失败",
			zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	if err := refreshTaskState(context.Background(), taskID); err != nil {
		global.GVA_LOG.Error("聚合服饰生图父任务状态失败",
			zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
	}
	notifyFailure("服饰生图单图失败",
		fmt.Sprintf("taskId=%d resultId=%d error=%s", taskID, resultID, safeError(cause)),
		fmt.Sprintf("apparel-visual:generate:%d", resultID))
}

// refreshTaskState 按全部槽位状态重算父任务状态。
func refreshTaskState(ctx context.Context, taskID uint) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", taskID).First(&task).Error; err != nil {
			return fmt.Errorf("锁定服饰生图父任务失败: %w", err)
		}
		results := make([]model.Result, 0, task.OutputCount)
		if err := tx.Select("status").Where("task_id = ?", taskID).Find(&results).Error; err != nil {
			return fmt.Errorf("查询服饰生图结果状态失败: %w", err)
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
			return fmt.Errorf("更新服饰生图父任务状态失败: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("更新服饰生图父任务状态失败: 更新行数为 %d", updated.RowsAffected)
		}
		return nil
	})
}

// A provider result already persisted as succeeded is immutable here.
// Parent bookkeeping errors must never turn a real image into a billable retry.
func recordResultFailure(id uint, cause error) error {
	return global.GVA_DB.Model(&model.Result{}).Where("id = ? AND status IN ?", id, []string{model.ResultStatusQueued, model.ResultStatusProcessing}).Updates(map[string]any{"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": time.Now()}).Error
}
