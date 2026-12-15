package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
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

func (s *TaskService) HandleGenerateTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	claimed, done, err := claimTask(ctx, payload.ID, payload.Version)
	if err != nil {
		return err
	}
	if done {
		return nil
	}
	if err := s.executeTask(ctx, claimed); err != nil {
		markTaskFailure(ctx, claimed, err)
		return fmt.Errorf("%w: %w", asynq.SkipRetry, err)
	}
	return nil
}

func claimTask(ctx context.Context, id uint, version int) (*model.Task, bool, error) {
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("领取详情页生成任务失败: %w", err)
		}
		queueID, _ := asynq.GetTaskID(ctx)
		if !matchesQueueVersion(&task, version, queueID) || task.Status != model.StatusQueued {
			done = true
			return nil
		}
		switch task.Status {
		case model.StatusSucceeded:
			done = true
			return nil
		case model.StatusQueued, model.StatusProcessing:
			now := time.Now()
			updates := map[string]any{"status": model.StatusProcessing, "error_message": ""}
			if task.StartedAt == nil {
				updates["started_at"] = &now
			}
			if err := tx.Model(&task).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新详情页任务处理状态失败: %w", err)
			}
			task.Status = model.StatusProcessing
			if task.StartedAt == nil {
				task.StartedAt = &now
			}
			return nil
		default:
			return fmt.Errorf("详情页生成任务状态不可执行: %s", task.Status)
		}
	})
	return &task, done, err
}

func (s *TaskService) executeTask(ctx context.Context, task *model.Task) error {
	if task == nil || task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("详情页生成任务或组织标识无效")
	}
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *task.OrgID); err != nil {
		return err
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return fmt.Errorf("读取默认图片模型失败: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return err
	}
	modelID := imageModel.ID
	if err := global.GVA_DB.WithContext(ctx).Model(task).Updates(map[string]any{
		"model_id": &modelID, "model_name": imageModel.Name,
	}).Error; err != nil {
		return fmt.Errorf("记录详情页任务模型失败: %w", err)
	}

	productRelations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("task_id = ? AND role = ?", task.ID, model.AssetRoleProduct).
		Order("position ASC").Find(&productRelations).Error; err != nil {
		return fmt.Errorf("查询产品图关系失败: %w", err)
	}
	productInputs := make([]imageInput, 0, len(productRelations)+1)
	for _, relation := range productRelations {
		delivery, err := mediaService.Service.Asset.GetAssetDelivery(ctx, relation.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取产品图失败: assetId=%d: %w", relation.AssetID, err)
		}
		productInputs = append(productInputs, imageInput{Content: delivery.Content, MIMEType: delivery.MIMEType, Filename: delivery.Filename})
	}
	if len(productInputs) == 0 {
		return fmt.Errorf("任务没有可用产品图")
	}

	results := make([]model.Result, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("id ASC").Find(&results).Error; err != nil {
		return fmt.Errorf("查询待生成结果失败: %w", err)
	}
	// Run every pending slot even if some fail: a single bad module must not
	// discard the images that already succeeded. Failures are reported after the
	// batch so the user can retry just the broken ones.
	//
	// Only queued/processing slots run. Skipping `failed` is what makes
	// RetryResult surgical — it flips exactly one row back to queued, so a rerun
	// touches that slot alone instead of re-billing every other failed module.
	// (processing is included so a worker crash mid-batch still recovers.)
	failedSlots := make([]string, 0)
	for index := range results {
		if results[index].Status != model.StatusQueued && results[index].Status != model.StatusProcessing {
			continue
		}
		if err := s.processResult(ctx, task, &results[index], imageModel, productInputs); err != nil {
			markResultFailure(results[index].ID, err)
			global.GVA_LOG.Error("详情页单张生成失败",
				zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("resultId", results[index].ID),
				zap.String("moduleCode", results[index].ModuleCode))
			if IsAccessDenied(err) {
				return err
			}
			failedSlots = append(failedSlots, slotLabel(results[index]))
		}
	}

	var completed int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Result{}).
		Where("task_id = ? AND status = ?", task.ID, model.StatusSucceeded).Count(&completed).Error; err != nil {
		return fmt.Errorf("统计已生成结果失败: %w", err)
	}
	expected := expectedResultCount(task)
	if completed != int64(expected) {
		if len(failedSlots) == 0 {
			// Nothing failed this round but the count still falls short: earlier
			// failures are waiting for a per-slot retry.
			return fmt.Errorf("共 %d 张，已完成 %d 张，其余等待重试", expected, completed)
		}
		return fmt.Errorf("共 %d 张，%d 张失败：%s", expected, len(failedSlots), strings.Join(truncateSlots(failedSlots), "、"))
	}
	now := time.Now()
	result := global.GVA_DB.WithContext(ctx).Model(task).Where("status = ?", model.StatusProcessing).
		Updates(map[string]any{
			"status": model.StatusSucceeded, "result_count": int(completed), "error_message": "", "finished_at": &now,
		})
	if result.Error != nil {
		return fmt.Errorf("完成详情页生成任务失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return fmt.Errorf("完成详情页生成任务失败: 更新行数为 %d", result.RowsAffected)
	}
	return nil
}

func (s *TaskService) processResult(ctx context.Context, task *model.Task, result *model.Result, imageModel mmModel.Model, productInputs []imageInput) error {
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	now := time.Now()
	if err := global.GVA_DB.WithContext(ctx).Model(result).Updates(map[string]any{
		"status": model.StatusProcessing, "started_at": &now, "finished_at": nil, "error_message": "",
	}).Error; err != nil {
		return fmt.Errorf("更新结果处理状态失败: %w", err)
	}
	inputs := append([]imageInput{}, productInputs...)
	// Module-mode results are composed from the product images alone; only
	// reference mode appends the reference detail page as the trailing input.
	if result.ReferenceAssetID != 0 {
		reference, err := mediaService.Service.Asset.GetAssetDelivery(ctx, result.ReferenceAssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取参考详情页失败: assetId=%d: %w", result.ReferenceAssetID, err)
		}
		inputs = append(inputs, imageInput{Content: reference.Content, MIMEType: reference.MIMEType, Filename: reference.Filename})
	}
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	charge, err := visualCore.ReserveImage(ctx, *task.OrgID, task.OwnerID, fmt.Sprintf("detail_page_generator:result:%d", result.ID), task.QueueVersion, imageModel)
	if err != nil {
		return err
	}
	defer charge.Release()
	if err := s.requireSavedAccess(ctx, task); err != nil {
		return err
	}
	generated, mimeType, err := generateImageEdit(ctx, imageModel, inputs, result.Prompt)
	if err != nil {
		return err
	}
	assetID, err := registerGeneratedAsset(generated, mimeType, task.OwnerID, *task.OrgID, *task.SourceOrgID, task.ID, result.ID)
	if err != nil {
		return err
	}
	finishedAt := time.Now()
	modelID := imageModel.ID
	if err := charge.SaveSuccess(ctx, func(tx *gorm.DB) error {
		update := tx.Model(result).Where("status = ?", model.StatusProcessing).
			Updates(map[string]any{
				"generated_asset_id": assetID, "status": model.StatusSucceeded,
				"model_id": &modelID, "model_name": imageModel.Name,
				"error_message": "", "finished_at": &finishedAt,
			})
		if update.Error != nil {
			return fmt.Errorf("保存详情页生成结果失败: %w", update.Error)
		}
		if update.RowsAffected != 1 {
			return fmt.Errorf("保存详情页生成结果失败: 更新行数为 %d", update.RowsAffected)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := global.GVA_DB.WithContext(ctx).Model(task).Update("result_count", gorm.Expr("result_count + 1")).Error; err != nil {
		return fmt.Errorf("更新任务结果计数失败: %w", err)
	}
	return nil
}

// slotLabel names a failed slot in a way the user can act on: the module code in
// module mode, the reference asset id in reference mode.
func slotLabel(result model.Result) string {
	if result.ModuleCode != "" {
		if result.SlotIndex > 0 {
			return fmt.Sprintf("%s#%d", result.ModuleCode, result.SlotIndex)
		}
		return result.ModuleCode
	}
	return fmt.Sprintf("参考图#%d", result.ReferenceAssetID)
}

// truncateSlots keeps the task-level error message bounded; the per-result rows
// still carry every individual failure reason.
func truncateSlots(slots []string) []string {
	const maxListed = 5
	if len(slots) <= maxListed {
		return slots
	}
	trimmed := append([]string{}, slots[:maxListed]...)
	return append(trimmed, fmt.Sprintf("等 %d 项", len(slots)))
}

func registerGeneratedAsset(content []byte, mimeType string, ownerID, orgID, sourceOrgID, taskID, resultID uint) (uint, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	filename := fmt.Sprintf("detail-page-%d-%d-%s%s", taskID, resultID, time.Now().Format("20060102-150405"), extensionForMIME(mimeType))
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
			global.GVA_LOG.Warn("清理详情页生成图临时文件失败", zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("resultId", resultID))
		}
	}()
	files := request.MultipartForm.File["files"]
	uploaded, err := mediaService.Service.Asset.UploadAssetsWithSource(files, nil, ownerID, orgID, sourceOrgID)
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
	if !item.Duplicate {
		description := fmt.Sprintf("详情页生成器任务 #%d 的第 #%d 张结果", taskID, resultID)
		metadata, err := json.Marshal(map[string]any{
			"source": "detail_page_generator", "taskId": taskID, "resultId": resultID,
		})
		if err != nil {
			return 0, fmt.Errorf("编码详情页生成图元数据失败: %w", err)
		}
		if err := mediaService.Service.Asset.UpdateAssetAIMetadata(item.Asset.ID, orgID, description,
			datatypes.JSON([]byte(`["AI生成","详情页"]`)), datatypes.JSON(metadata)); err != nil {
			global.GVA_LOG.Warn("生成图已入素材库但元数据更新失败", zap.Error(err), zap.Uint("assetId", item.Asset.ID), zap.Uint("taskId", taskID))
		}
	}
	return item.Asset.ID, nil
}

func markResultFailure(id uint, cause error) {
	if err := recordResultFailure(id, cause); err != nil {
		global.GVA_LOG.Error("记录详情页单图生成失败状态失败", zap.Error(err), zap.Uint("resultId", id))
	}
}

// A provider result already persisted as succeeded is immutable here.
// Parent bookkeeping errors must never turn a real image into a billable retry.
func recordResultFailure(id uint, cause error) error {
	return global.GVA_DB.Model(&model.Result{}).Where("id = ? AND status IN ?", id, []string{model.StatusQueued, model.StatusProcessing}).Updates(map[string]any{"status": model.StatusFailed, "error_message": safeError(cause), "finished_at": time.Now()}).Error
}
