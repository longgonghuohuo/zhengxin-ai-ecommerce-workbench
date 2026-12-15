package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/response"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	visualCore "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_core/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct {
	requireCompanyAPI   func(context.Context, uint, uint, uint, string) error
	enqueueResultFn     func(*model.Result, uint) error
	markResultFailureFn func(uint, uint, error)
}

func (s *TaskService) enqueueResult(result *model.Result, companyID uint) error {
	if s.enqueueResultFn != nil {
		return s.enqueueResultFn(result, companyID)
	}
	return enqueueResultTask(result, companyID)
}

func (s *TaskService) failResult(resultID, taskID uint, cause error) {
	if s.markResultFailureFn != nil {
		s.markResultFailureFn(resultID, taskID, cause)
		return
	}
	markResultFailure(resultID, taskID, cause)
}

// ListOperations 下发操作契约与生图可用性。
// 上传槽的角色、数量与必填由后端说了算，前端照此渲染；新增原子操作时前端无需改代码。
func (s *TaskService) ListOperations(ctx context.Context, actor Actor) (modelResponse.OperationCatalog, error) {
	if err := validateActor(actor); err != nil {
		return modelResponse.OperationCatalog{}, err
	}
	catalog := modelResponse.OperationCatalog{Operations: buildOperationSpecs()}
	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		catalog.Availability.UnavailableReason = "请先在模型管理中配置默认图片模型: " + err.Error()
		return catalog, nil
	}
	if err := visualCore.ValidateImageEditModel(imageModel); err != nil {
		catalog.Availability.UnavailableReason = err.Error()
		return catalog, nil
	}
	catalog.Availability.GenerationAvailable = true
	catalog.Availability.ImageModel = modelDisplayName(imageModel)
	return catalog, nil
}

// CreateTask 创建任务并把每个输出槽位投进队列。
// 所有会让任务注定失败的条件（模型未配置、素材不可用、角色不满足契约）都在这里拦掉，
// 不进队列、不烧额度。
func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateApparelTaskRequest, actor Actor) (*model.Task, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	rule, err := lookupOperation(req.Operation)
	if err != nil {
		return nil, err
	}
	if err := s.requireOperationAccess(ctx, actor, rule.Operation); err != nil {
		return nil, err
	}
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	assets, err := normalizeAssetBindings(rule, req.Assets)
	if err != nil {
		return nil, err
	}

	var totalInputBytes int64
	for _, assetID := range sortedAssetIDs(assets) {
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

	imageModel, err := mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
	if err != nil {
		return nil, fmt.Errorf("请先在模型管理中配置默认图片模型: %w", err)
	}
	if err := visualCore.ValidateImageEditModel(imageModel); err != nil {
		return nil, err
	}
	if err := visualCore.ValidateOutputSize(rule.OutputWidth, rule.OutputHeight); err != nil {
		return nil, fmt.Errorf("操作 %s 的输出尺寸配置无效: %w", rule.Operation, err)
	}
	outputCount, err := resolveOutputCount(rule, req.OutputCount)
	if err != nil {
		return nil, err
	}

	constraintText := buildConstraintText(rule, req.UserInstruction)
	orgIDCopy, sourceOrgIDCopy, imageID := actor.CompanyID, actor.SourceOrgID, imageModel.ID
	task := model.Task{
		OrgID: &orgIDCopy, SourceOrgID: &sourceOrgIDCopy, OwnerID: actor.UserID,
		Operation: rule.Operation, Status: model.TaskStatusQueued,
		OutputCount: outputCount, OutputWidth: rule.OutputWidth, OutputHeight: rule.OutputHeight,
		UserInstruction: TrimText(req.UserInstruction, model.MaxUserInstructionRunes),
		ConstraintText:  constraintText, ConstraintVersion: model.ConstraintVersion,
		ImageModelID: &imageID, ImageModelName: modelDisplayName(imageModel), QueueVersion: 1,
	}
	results := make([]model.Result, 0, outputCount)
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID, 0); err != nil {
			return err
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建服饰生图任务失败: %w", err)
		}
		for index := range assets {
			assets[index].TaskID = task.ID
		}
		if err := tx.Create(&assets).Error; err != nil {
			return fmt.Errorf("保存服饰生图输入素材失败: %w", err)
		}
		for slot := 1; slot <= outputCount; slot++ {
			results = append(results, model.Result{
				TaskID: task.ID, Slot: slot, Prompt: buildPrompt(rule, constraintText, slot, assets),
				Status: model.ResultStatusQueued, ModelID: &imageID,
				ModelName: modelDisplayName(imageModel), QueueVersion: 1,
			})
		}
		if err := tx.Create(&results).Error; err != nil {
			return fmt.Errorf("创建服饰生图结果槽位失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for index := range results {
		if err := s.enqueueResult(&results[index], actor.CompanyID); err != nil {
			// 入队失败不能静默：把该槽位标记为失败，父任务状态随之聚合，用户能在页面看到并重试。
			markResultFailure(results[index].ID, task.ID, fmt.Errorf("投递生成任务失败: %w", err))
		}
	}
	return &task, nil
}

// GetTaskList 分页查询任务，只返回当前公司租户的数据。
func (s *TaskService) GetTaskList(ctx context.Context, search modelRequest.ApparelTaskSearch, actor Actor) ([]modelResponse.TaskListItem, int64, error) {
	if err := validateActor(actor); err != nil {
		return nil, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ?", actor.CompanyID)
	if search.Operation != "" {
		db = db.Where("operation = ?", search.Operation)
	}
	if search.Status != "" {
		db = db.Where("status = ?", search.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计服饰生图任务失败: %w", err)
	}
	tasks := make([]model.Task, 0)
	if err := db.Scopes(search.Paginate()).Order("id DESC").Find(&tasks).Error; err != nil {
		return nil, 0, fmt.Errorf("查询服饰生图任务失败: %w", err)
	}
	items := make([]modelResponse.TaskListItem, 0, len(tasks))
	if len(tasks) == 0 {
		return items, total, nil
	}
	taskIDs := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.ID)
	}
	previews := make([]model.Result, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Where("task_id IN ? AND status = ? AND generated_asset_id IS NOT NULL", taskIDs, model.ResultStatusSucceeded).
		Order("task_id ASC, slot ASC").Find(&previews).Error; err != nil {
		return nil, 0, fmt.Errorf("查询服饰生图缩略图失败: %w", err)
	}
	firstAsset := make(map[uint]*uint, len(previews))
	for index := range previews {
		if _, exists := firstAsset[previews[index].TaskID]; !exists {
			firstAsset[previews[index].TaskID] = previews[index].GeneratedAssetID
		}
	}
	for _, task := range tasks {
		items = append(items, modelResponse.TaskListItem{Task: task, PreviewAssetID: firstAsset[task.ID], CanManage: actor.CanManage(task.OwnerID)})
	}
	return items, total, nil
}

// FindTask 返回任务详情，含输入素材与全部结果槽位。
func (s *TaskService) FindTask(ctx context.Context, taskID uint, actor Actor) (modelResponse.TaskDetail, error) {
	detail := modelResponse.TaskDetail{}
	if err := validateActor(actor); err != nil {
		return detail, err
	}
	task, err := s.loadOwnedTask(ctx, taskID, actor.CompanyID)
	if err != nil {
		return detail, err
	}
	detail.Task = *task
	detail.CanManage = actor.CanManage(task.OwnerID)

	relations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", taskID).
		Order("role ASC, position ASC").Find(&relations).Error; err != nil {
		return detail, fmt.Errorf("查询服饰生图输入素材失败: %w", err)
	}
	// 历史任务的操作类型理论上一定在契约表里；万一契约被删了也只是角色名回落成原始枚举，
	// 详情页不该因此整页失败。
	roleTitles := make(map[string]string)
	if rule, ruleErr := lookupOperation(task.Operation); ruleErr == nil {
		for _, slot := range rule.Slots {
			roleTitles[slot.Role] = slot.Title
		}
	} else {
		global.GVA_LOG.Warn("服饰生图任务的操作契约已不存在",
			zap.Error(ruleErr), zap.Uint("taskId", taskID), zap.String("operation", task.Operation))
	}
	detail.Assets = make([]modelResponse.TaskAssetView, 0, len(relations))
	for _, relation := range relations {
		roleTitle := roleTitles[relation.Role]
		if roleTitle == "" {
			roleTitle = relation.Role
		}
		view := modelResponse.TaskAssetView{
			AssetID: relation.AssetID, Role: relation.Role,
			RoleTitle: roleTitle, Position: relation.Position,
		}
		asset, err := mediaService.Service.Asset.FindAsset(relation.AssetID, actor.CompanyID)
		if err != nil {
			// 素材可能已被删除。详情页不应因此整页失败，但必须留下可查的日志。
			global.GVA_LOG.Warn("服饰生图输入素材已不可读",
				zap.Error(err), zap.Uint("taskId", taskID), zap.Uint("assetId", relation.AssetID), zap.Uint("orgId", actor.CompanyID))
		} else {
			view.Name, view.MIMEType = asset.Name, asset.MIMEType
			view.Width, view.Height = asset.Width, asset.Height
		}
		detail.Assets = append(detail.Assets, view)
	}

	results := make([]model.Result, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", taskID).
		Order("slot ASC").Find(&results).Error; err != nil {
		return detail, fmt.Errorf("查询服饰生图结果失败: %w", err)
	}
	detail.Results = results
	return detail, nil
}

// RetryResult 重试单个失败槽位，不重跑整个任务。
func (s *TaskService) RetryResult(ctx context.Context, resultID uint, actor Actor) error {
	if global.GVA_DB == nil || (global.GVA_ASYNQ_CLIENT == nil && s.enqueueResultFn == nil) {
		return fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return err
	}
	var result model.Result
	var task model.Task
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Share the creation lock so concurrent retries cannot each observe the
		// same free company slot and exceed the in-flight limit.
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", resultID).First(&result).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("结果不存在: resultId=%d", resultID)
			}
			return fmt.Errorf("锁定服饰生图结果失败: %w", err)
		}
		if err := tx.Where("id = ? AND org_id = ?", result.TaskID, actor.CompanyID).First(&task).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("任务不存在或无权访问: resultId=%d", resultID)
			}
			return fmt.Errorf("查询服饰生图任务失败: %w", err)
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以重试任务")
		}
		if err := s.requireOperationAccess(ctx, actor, task.Operation); err != nil {
			return err
		}
		if err := s.requireSavedAccess(ctx, &task); err != nil {
			return err
		}
		if result.Status != model.ResultStatusFailed && result.Status != model.ResultStatusCanceled {
			return fmt.Errorf("仅失败或已取消的结果可以重试，当前状态: %s", result.Status)
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID, task.ID); err != nil {
			return err
		}
		// QueueVersion 自增让上一轮的残留任务 ID 失效，避免同一槽位被并发执行两次。
		result.QueueVersion++
		updated := tx.Model(&result).Where("status = ?", result.Status).Updates(map[string]any{
			"status": model.ResultStatusQueued, "error_message": "",
			"queue_version": result.QueueVersion, "finished_at": nil, "started_at": nil,
		})
		if updated.Error != nil {
			return fmt.Errorf("重置服饰生图结果状态失败: %w", updated.Error)
		}
		if updated.RowsAffected != 1 {
			return fmt.Errorf("重置服饰生图结果状态失败: 更新行数为 %d", updated.RowsAffected)
		}
		result.Status = model.ResultStatusQueued
		if err := tx.Model(&task).Updates(map[string]any{
			"status": model.TaskStatusGenerating, "finished_at": nil, "error_message": "",
		}).Error; err != nil {
			return fmt.Errorf("重置服饰生图任务状态失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.enqueueResult(&result, actor.CompanyID); err != nil {
		markResultFailure(result.ID, task.ID, fmt.Errorf("投递重试任务失败: %w", err))
		return fmt.Errorf("投递重试任务失败: %w", err)
	}
	return nil
}

// CancelTask 取消任务中尚未开始的槽位。已在执行中的槽位不强杀，等它自然结束。
func (s *TaskService) CancelTask(ctx context.Context, taskID uint, actor Actor) error {
	if err := validateActor(actor); err != nil {
		return err
	}
	task, err := s.loadOwnedTask(ctx, taskID, actor.CompanyID)
	if err != nil {
		return err
	}
	if !actor.CanManage(task.OwnerID) {
		return fmt.Errorf("只有任务发起人或公司管理员可以取消任务")
	}
	now := time.Now()
	err = global.GVA_DB.WithContext(ctx).Model(&model.Result{}).
		Where("task_id = ? AND status = ?", taskID, model.ResultStatusQueued).
		Updates(map[string]any{
			"status": model.ResultStatusCanceled, "finished_at": &now,
			"error_message": "用户取消",
		}).Error
	if err != nil {
		return fmt.Errorf("取消服饰生图结果失败: %w", err)
	}
	return refreshTaskState(ctx, taskID)
}

func (s *TaskService) loadOwnedTask(ctx context.Context, taskID, companyID uint) (*model.Task, error) {
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", taskID, companyID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("任务不存在或无权访问: taskId=%d", taskID)
		}
		return nil, fmt.Errorf("查询服饰生图任务失败: %w", err)
	}
	return &task, nil
}

func modelDisplayName(value mmModel.Model) string {
	if display := strings.TrimSpace(value.DisplayName); display != "" {
		return display
	}
	return value.Name
}
