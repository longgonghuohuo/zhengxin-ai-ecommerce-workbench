package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model/response"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct{}

func (s *TaskService) GetConfig(ctx context.Context) modelResponse.Config {
	config := modelResponse.Config{
		MaxProductImages: model.MaxProductImages, OutputCount: model.OutputCount,
		OutputWidth: model.OutputWidth, OutputHeight: model.OutputHeight,
		Scenes: SceneOptions(), VisualRoles: VisualRoles(),
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		config.GenerationUnavailableReason = "请先在模型管理中配置默认图片模型: " + err.Error()
		return config
	}
	if err := validateImageEditModel(imageModel); err != nil {
		config.GenerationUnavailableReason = err.Error()
		return config
	}
	config.GenerationAvailable = true
	config.ImageModel = modelDisplayName(imageModel)
	return config
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, ownerID, orgID uint) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if ownerID == 0 || orgID == 0 {
		return nil, fmt.Errorf("用户或组织身份无效")
	}
	if err := validateTaskInput(req.ProductAssetIDs); err != nil {
		return nil, err
	}
	if _, err := sceneByValue(req.Scene); err != nil {
		return nil, err
	}
	for _, assetID := range req.ProductAssetIDs {
		if _, err := mediaService.Service.Asset.FindAsset(assetID, orgID); err != nil {
			return nil, fmt.Errorf("素材不可用: assetId=%d: %w", assetID, err)
		}
	}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认图片模型: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return nil, err
	}

	orgIDCopy := orgID
	imageID := imageModel.ID
	task := model.Task{
		OrgID: &orgIDCopy, OwnerID: ownerID, Status: model.TaskStatusGenerating, Scene: req.Scene,
		ProductCount: len(req.ProductAssetIDs), OutputCount: model.OutputCount,
		ProductDescription: trimText(req.ProductDescription, 2000),
		StyleInstruction:   trimText(req.StyleInstruction, 1000),
		PromptVersion:      model.PromptVersion,
		ImageModelID:       &imageID, ImageModelName: modelDisplayName(imageModel),
	}
	// 提示词在事务外先算好：构造失败属于输入问题，不应留下半截任务记录。
	prompts := make([]string, 0, model.OutputCount)
	for slot := 1; slot <= model.OutputCount; slot++ {
		prompt, err := buildDirectBuyerShowPrompt(task, defaultVisualRole(slot))
		if err != nil {
			return nil, err
		}
		prompts = append(prompts, prompt)
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建买家秀任务失败: %w", err)
		}
		assets := make([]model.TaskAsset, 0, len(req.ProductAssetIDs))
		for index, assetID := range req.ProductAssetIDs {
			assets = append(assets, model.TaskAsset{TaskID: task.ID, AssetID: assetID, Role: model.AssetRoleProduct, Position: index + 1})
		}
		if err := tx.Create(&assets).Error; err != nil {
			return fmt.Errorf("保存任务素材关系失败: %w", err)
		}
		results := make([]model.Result, 0, model.OutputCount)
		for index, prompt := range prompts {
			results = append(results, model.Result{
				TaskID: task.ID, Slot: index + 1, VisualRole: defaultVisualRole(index + 1),
				Prompt: prompt, Status: model.ResultStatusQueued, QueueVersion: 1,
			})
		}
		if err := tx.Create(&results).Error; err != nil {
			return fmt.Errorf("创建买家秀结果槽位失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	results := make([]model.Result, 0, model.OutputCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("slot ASC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("查询买家秀结果槽位失败: %w", err)
	}
	for index := range results {
		if err := enqueueResultTask(&results[index], orgID); err != nil {
			markResultEnqueueFailed(results[index].ID, task.ID, err)
			return nil, err
		}
	}
	return &task, nil
}

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskSearch, ownerID, orgID uint) ([]model.Task, int64, error) {
	list := make([]model.Task, 0)
	if global.GVA_DB == nil || ownerID == 0 || orgID == 0 {
		return list, 0, fmt.Errorf("用户、组织身份或数据库无效")
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ? AND owner_id = ?", orgID, ownerID)
	if status := strings.TrimSpace(req.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计买家秀任务失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询买家秀任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id, ownerID, orgID uint) (*modelResponse.TaskDetail, error) {
	if global.GVA_DB == nil || id == 0 || ownerID == 0 || orgID == 0 {
		return nil, fmt.Errorf("任务ID、用户、组织身份或数据库无效")
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND owner_id = ?", id, orgID, ownerID).First(&task).Error; err != nil {
		return nil, fmt.Errorf("任务不存在或无权访问: id=%d: %w", id, err)
	}
	detail := &modelResponse.TaskDetail{
		Task: task, Products: make([]modelResponse.AssetSummary, 0),
		Results: make([]modelResponse.ResultItem, 0),
	}
	relations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ? AND role = ?", task.ID, model.AssetRoleProduct).
		Order("position ASC").Find(&relations).Error; err != nil {
		return nil, fmt.Errorf("查询任务素材失败: %w", err)
	}
	assetCache := make(map[uint]modelResponse.AssetSummary)
	for _, relation := range relations {
		summary, err := findAssetSummary(relation.AssetID, orgID, assetCache)
		if err != nil {
			return nil, err
		}
		detail.Products = append(detail.Products, summary)
	}
	results := make([]model.Result, 0, model.OutputCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("slot ASC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("查询生成结果失败: %w", err)
	}
	for _, result := range results {
		item := modelResponse.ResultItem{Result: result}
		if result.GeneratedAssetID != nil {
			generated, err := findAssetSummary(*result.GeneratedAssetID, orgID, assetCache)
			if err != nil {
				return nil, err
			}
			item.Generated = &generated
		}
		detail.Results = append(detail.Results, item)
	}
	return detail, nil
}

// RetryTask 只重新入队未成功的槽位，已成功的结果和素材不受影响。
func (s *TaskService) RetryTask(ctx context.Context, id, ownerID, orgID uint) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	var task model.Task
	resultsToEnqueue := make([]model.Result, 0, model.OutputCount)
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND owner_id = ?", id, orgID, ownerID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重试: %w", err)
		}
		if task.Status != model.TaskStatusFailed && task.Status != model.TaskStatusPartialSucceeded {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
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
			return fmt.Errorf("重置买家秀任务失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	enqueueErrors := make([]error, 0)
	for index := range resultsToEnqueue {
		if err := enqueueResultTask(&resultsToEnqueue[index], orgID); err != nil {
			markResultEnqueueFailed(resultsToEnqueue[index].ID, task.ID, err)
			enqueueErrors = append(enqueueErrors, err)
		}
	}
	if err := errors.Join(enqueueErrors...); err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id, ownerID, orgID uint) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND owner_id = ?", id, orgID, ownerID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权删除: %w", err)
		}
		if task.Status == model.TaskStatusQueued || task.Status == model.TaskStatusGenerating {
			return fmt.Errorf("任务正在处理中，暂不能删除")
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.Result{}).Error; err != nil {
			return fmt.Errorf("删除任务结果关系失败: %w", err)
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.TaskAsset{}).Error; err != nil {
			return fmt.Errorf("删除任务素材关系失败: %w", err)
		}
		deleted := tx.Where("id = ? AND org_id = ? AND owner_id = ?", task.ID, orgID, ownerID).Delete(&model.Task{})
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

func modelDisplayName(value mmModel.Model) string {
	if display := strings.TrimSpace(value.DisplayName); display != "" {
		return display
	}
	return value.Name
}
