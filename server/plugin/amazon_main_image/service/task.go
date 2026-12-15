package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model/response"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct{}

func (s *TaskService) GetConfig(ctx context.Context, actor Actor) (modelResponse.Config, error) {
	if err := validateActor(actor); err != nil {
		return modelResponse.Config{}, err
	}
	config := modelResponse.Config{
		MaxProductImages: model.MaxProductImages, MaxReferenceImages: model.MaxReferenceImages,
		OutputCount: model.OutputCount, OutputWidth: model.OutputWidth, OutputHeight: model.OutputHeight,
		Marketplace: model.Marketplace, OutputLocale: model.OutputLocale, SkillVersion: model.SkillVersion,
	}
	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		config.PlanningUnavailableReason = "请先在模型管理中配置默认视觉模型: " + err.Error()
	} else if err := validatePlanningModel(ctx, visionModel); err != nil {
		config.PlanningUnavailableReason = err.Error()
	} else {
		config.PlanningAvailable = true
		config.VisionModel = modelDisplayName(visionModel)
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		config.GenerationUnavailableReason = "请先在模型管理中配置默认图片模型: " + err.Error()
	} else if err := validateImageEditModel(imageModel); err != nil {
		config.GenerationUnavailableReason = err.Error()
	} else {
		config.GenerationAvailable = true
		config.ImageModel = modelDisplayName(imageModel)
	}
	return config, nil
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if err := validateProductMetadata(req.ProductName, req.AmazonCategory); err != nil {
		return nil, err
	}
	if err := validateTaskInput(req.ProductAssetIDs, req.ReferenceAssetIDs); err != nil {
		return nil, err
	}
	var totalInputBytes int64
	for _, assetID := range append(append([]uint{}, req.ProductAssetIDs...), req.ReferenceAssetIDs...) {
		asset, err := mediaService.Service.Asset.FindAsset(assetID, actor.CompanyID)
		if err != nil {
			return nil, fmt.Errorf("素材不可用: assetId=%d: %w", assetID, err)
		}
		if err := validateSourceAsset(asset); err != nil {
			return nil, fmt.Errorf("素材不可用: assetId=%d: %w", assetID, err)
		}
		totalInputBytes += asset.FileSize
	}
	if err := validateTaskInputBytes(totalInputBytes); err != nil {
		return nil, err
	}
	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认视觉模型: %w", err)
	}
	if err := validatePlanningModel(ctx, visionModel); err != nil {
		return nil, err
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认图片模型: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, err
	}
	assignedReferences, err := assignReferenceIDs(req.ReferenceAssetIDs, model.OutputCount)
	if err != nil {
		return nil, err
	}

	orgIDCopy := actor.CompanyID
	sourceOrgIDCopy := actor.SourceOrgID
	visionID := visionModel.ID
	imageID := imageModel.ID
	task := model.Task{
		OrgID: &orgIDCopy, SourceOrgID: &sourceOrgIDCopy, OwnerID: actor.UserID, Status: model.TaskStatusQueued,
		ProductCount: len(req.ProductAssetIDs), ReferenceCount: len(req.ReferenceAssetIDs),
		OutputCount: model.OutputCount, ProductName: trimText(req.ProductName, 200),
		AmazonCategory: trimText(req.AmazonCategory, 200), ProductFacts: trimText(req.ProductFacts, 4000),
		TargetAudience: trimText(req.TargetAudience, 1000), UseScenarios: trimText(req.UseScenarios, 1000),
		StyleInstruction: trimText(req.StyleInstruction, 1000), Plan: datatypes.JSON([]byte(`{}`)),
		PlanVersion: model.PlanVersion, VisionModelID: &visionID, VisionModelName: modelDisplayName(visionModel),
		ImageModelID: &imageID, ImageModelName: modelDisplayName(imageModel), QueueVersion: 1,
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID, 0); err != nil {
			return err
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建亚马逊主图任务失败: %w", err)
		}
		assets := make([]model.TaskAsset, 0, len(req.ProductAssetIDs)+len(req.ReferenceAssetIDs))
		for index, assetID := range req.ProductAssetIDs {
			assets = append(assets, model.TaskAsset{TaskID: task.ID, AssetID: assetID, Role: model.AssetRoleProduct, Position: index + 1})
		}
		for index, assetID := range req.ReferenceAssetIDs {
			assets = append(assets, model.TaskAsset{TaskID: task.ID, AssetID: assetID, Role: model.AssetRoleReference, Position: index + 1})
		}
		if err := tx.Create(&assets).Error; err != nil {
			return fmt.Errorf("保存任务素材关系失败: %w", err)
		}
		results := make([]model.Result, 0, model.OutputCount)
		for index, referenceID := range assignedReferences {
			results = append(results, model.Result{
				TaskID: task.ID, Slot: index + 1, ReferenceAssetID: referenceID,
				VisualRole: defaultVisualRole(index + 1), Status: model.ResultStatusQueued, QueueVersion: 1,
			})
		}
		if err := tx.Create(&results).Error; err != nil {
			return fmt.Errorf("创建七个 Listing 结果槽位失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := enqueuePlanTask(&task); err != nil {
		markPlanEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskSearch, actor Actor) ([]model.Task, int64, error) {
	list := make([]model.Task, 0)
	if global.GVA_DB == nil {
		return list, 0, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return list, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ? AND owner_id = ?", actor.CompanyID, actor.UserID)
	if status := strings.TrimSpace(req.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计亚马逊主图任务失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询亚马逊主图任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id uint, actor Actor) (*modelResponse.TaskDetail, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("任务ID或数据库无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
		return nil, fmt.Errorf("任务不存在或无权访问: id=%d: %w", id, err)
	}
	detail := &modelResponse.TaskDetail{
		Task: task, Products: make([]modelResponse.AssetSummary, 0),
		References: make([]modelResponse.AssetSummary, 0), Results: make([]modelResponse.ResultItem, 0),
	}
	relations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("role ASC, position ASC").Find(&relations).Error; err != nil {
		return nil, fmt.Errorf("查询任务素材失败: %w", err)
	}
	assetCache := make(map[uint]modelResponse.AssetSummary)
	for _, relation := range relations {
		summary, err := findAssetSummary(relation.AssetID, actor.CompanyID, assetCache)
		if err != nil {
			return nil, err
		}
		if relation.Role == model.AssetRoleProduct {
			detail.Products = append(detail.Products, summary)
		} else if relation.Role == model.AssetRoleReference {
			detail.References = append(detail.References, summary)
		}
	}
	results := make([]model.Result, 0, model.OutputCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("slot ASC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("查询生成结果失败: %w", err)
	}
	for _, result := range results {
		item := modelResponse.ResultItem{Result: result}
		if result.ReferenceAssetID != nil {
			reference, err := findAssetSummary(*result.ReferenceAssetID, actor.CompanyID, assetCache)
			if err != nil {
				return nil, err
			}
			item.Reference = &reference
		}
		if result.GeneratedAssetID != nil {
			generated, err := findAssetSummary(*result.GeneratedAssetID, actor.CompanyID, assetCache)
			if err != nil {
				return nil, err
			}
			item.Generated = &generated
		}
		detail.Results = append(detail.Results, item)
	}
	return detail, nil
}

func (s *TaskService) RetryTask(ctx context.Context, id uint, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	planReady := false
	resultsToEnqueue := make([]model.Result, 0)
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重试: %w", err)
		}
		if task.Status != model.TaskStatusFailed && task.Status != model.TaskStatusPartialSucceeded {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID, task.ID); err != nil {
			return err
		}
		planReady = hasCompletePlan(task.Plan)
		if !planReady {
			if err := tx.Model(&model.Result{}).Where("task_id = ?", task.ID).Updates(map[string]any{
				"status": model.ResultStatusQueued, "error_message": "", "started_at": nil, "finished_at": nil,
				"queue_version": gorm.Expr("queue_version + 1"),
			}).Error; err != nil {
				return fmt.Errorf("重置结果槽位失败: %w", err)
			}
			if err := tx.Model(&task).Updates(map[string]any{
				"status": model.TaskStatusQueued, "error_message": "", "started_at": nil, "finished_at": nil,
				"queue_version": gorm.Expr("queue_version + 1"),
			}).Error; err != nil {
				return fmt.Errorf("重置规划任务失败: %w", err)
			}
		} else {
			if err := tx.Model(&model.Result{}).Where("task_id = ? AND status = ?", task.ID, model.ResultStatusFailed).
				Updates(map[string]any{
					"status": model.ResultStatusQueued, "error_message": "", "started_at": nil, "finished_at": nil,
					"queue_version": gorm.Expr("queue_version + 1"),
				}).Error; err != nil {
				return fmt.Errorf("重置失败结果失败: %w", err)
			}
			if err := tx.Where("task_id = ? AND status = ?", task.ID, model.ResultStatusQueued).Order("slot ASC").Find(&resultsToEnqueue).Error; err != nil {
				return fmt.Errorf("查询待重试结果失败: %w", err)
			}
			if len(resultsToEnqueue) == 0 {
				return fmt.Errorf("没有可重试的失败结果")
			}
			if err := tx.Model(&task).Updates(map[string]any{
				"status": model.TaskStatusGenerating, "error_message": "", "finished_at": nil,
			}).Error; err != nil {
				return fmt.Errorf("重置生成任务失败: %w", err)
			}
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	if !planReady {
		if err := enqueuePlanTask(&task); err != nil {
			markPlanEnqueueFailed(task.ID, actor.CompanyID, err)
			return nil, err
		}
	} else {
		enqueueErrors := make([]error, 0)
		for index := range resultsToEnqueue {
			if err := enqueueResultTask(&resultsToEnqueue[index], actor.CompanyID); err != nil {
				markResultEnqueueFailed(resultsToEnqueue[index].ID, task.ID, err)
				enqueueErrors = append(enqueueErrors, err)
			}
		}
		if err := errors.Join(enqueueErrors...); err != nil {
			return nil, err
		}
	}
	return &task, nil
}

func (s *TaskService) RetryResult(ctx context.Context, id uint, actor Actor) (*model.Result, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var result model.Result
	var task model.Task
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&result).Error; err != nil {
			return fmt.Errorf("结果槽位不存在: %w", err)
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where(
			"id = ? AND org_id = ? AND owner_id = ?", result.TaskID, actor.CompanyID, actor.UserID,
		).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重做该图片: %w", err)
		}
		if task.Status != model.TaskStatusSucceeded && task.Status != model.TaskStatusPartialSucceeded && task.Status != model.TaskStatusFailed {
			return fmt.Errorf("任务仍在处理中，暂不能重做单图: %s", task.Status)
		}
		if !hasCompletePlan(task.Plan) || strings.TrimSpace(result.Prompt) == "" {
			return fmt.Errorf("任务缺少完整视觉方案，不能直接重做单图")
		}
		if result.Status != model.ResultStatusSucceeded && result.Status != model.ResultStatusFailed {
			return fmt.Errorf("当前槽位状态不允许重做: %s", result.Status)
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID, task.ID); err != nil {
			return err
		}
		updated := tx.Model(&result).Updates(map[string]any{
			"status": model.ResultStatusQueued, "generated_asset_id": nil, "error_message": "",
			"started_at": nil, "finished_at": nil, "queue_version": gorm.Expr("queue_version + 1"),
		})
		if updated.Error != nil {
			return fmt.Errorf("重置单图槽位失败: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("重置单图槽位失败: 更新行数为 %d", updated.RowsAffected)
		}
		var succeeded int64
		if err := tx.Model(&model.Result{}).Where("task_id = ? AND status = ?", task.ID, model.ResultStatusSucceeded).Count(&succeeded).Error; err != nil {
			return fmt.Errorf("统计已完成图片失败: %w", err)
		}
		if err := tx.Model(&task).Updates(map[string]any{
			"status": model.TaskStatusGenerating, "result_count": succeeded, "error_message": "", "finished_at": nil,
		}).Error; err != nil {
			return fmt.Errorf("重置亚马逊主图任务状态失败: %w", err)
		}
		return tx.Where("id = ?", result.ID).First(&result).Error
	})
	if err != nil {
		return nil, err
	}
	if err := enqueueResultTask(&result, actor.CompanyID); err != nil {
		markResultEnqueueFailed(result.ID, task.ID, err)
		return nil, err
	}
	return &result, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id uint, actor Actor) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return err
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND owner_id = ?", id, actor.CompanyID, actor.UserID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权删除: %w", err)
		}
		if task.Status == model.TaskStatusQueued || task.Status == model.TaskStatusPlanning || task.Status == model.TaskStatusGenerating {
			return fmt.Errorf("任务正在处理中，暂不能删除")
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.Result{}).Error; err != nil {
			return fmt.Errorf("删除任务结果关系失败: %w", err)
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.TaskAsset{}).Error; err != nil {
			return fmt.Errorf("删除任务素材关系失败: %w", err)
		}
		deleted := tx.Where("id = ? AND org_id = ? AND owner_id = ?", task.ID, actor.CompanyID, actor.UserID).Delete(&model.Task{})
		if deleted.Error != nil {
			return fmt.Errorf("删除任务失败: %w", deleted.Error)
		}
		if deleted.RowsAffected != 1 {
			return fmt.Errorf("任务不存在或无权删除: id=%d", id)
		}
		return nil
	})
}

func findAssetSummary(id, orgID uint, cache map[uint]modelResponse.AssetSummary) (modelResponse.AssetSummary, error) {
	if value, ok := cache[id]; ok {
		return value, nil
	}
	asset, err := mediaService.Service.Asset.FindAsset(id, orgID)
	if err != nil {
		return modelResponse.AssetSummary{}, err
	}
	summary := assetSummary(*asset)
	cache[id] = summary
	return summary, nil
}

func assetSummary(asset mediaModel.MediaAsset) modelResponse.AssetSummary {
	return modelResponse.AssetSummary{
		ID: asset.ID, Name: asset.Name, OriginalFilename: asset.OriginalFilename,
		MIMEType: asset.MIMEType, FileSize: asset.FileSize, Width: asset.Width, Height: asset.Height,
		ProcessingStatus: asset.ProcessingStatus,
	}
}

func hasCompletePlan(raw datatypes.JSON) bool {
	var plan model.VisualPlan
	return len(raw) > 2 && json.Unmarshal(raw, &plan) == nil && len(plan.Slots) == model.OutputCount
}

func modelDisplayName(value mmModel.Model) string {
	if display := strings.TrimSpace(value.DisplayName); display != "" {
		return display
	}
	return value.Name
}
