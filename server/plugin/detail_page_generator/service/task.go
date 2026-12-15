package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/response"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct {
	requireCompanyAPI func(context.Context, uint, uint, uint, string) error
	enqueueTaskFn     func(*model.Task) error
}

func (s *TaskService) GetConfig(ctx context.Context) modelResponse.Config {
	config := modelResponse.Config{
		MaxProductImages: model.MaxProductImages, MaxReferenceImages: model.MaxReferenceImages,
		MaxModules:          model.MaxModules,
		MaxProductSetImages: model.MaxProductSetImages, MaxProductSetPerRole: model.MaxProductSetPerRole, ProductSetRoles: model.ProductSetRoles(),
		Modules: model.Modules(), Platforms: model.Platforms(), Languages: model.Languages(),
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
	config.GenerationModel = imageModel.DisplayName
	if config.GenerationModel == "" {
		config.GenerationModel = imageModel.Name
	}
	return config
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, actor Actor) (*model.Task, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	mode := normalizeMode(req.Mode)
	if err := validateTaskInput(mode, req); err != nil {
		return nil, err
	}
	if err := s.requireModeAccess(ctx, actor, mode); err != nil {
		return nil, err
	}
	if global.GVA_DB == nil || (global.GVA_ASYNQ_CLIENT == nil && s.enqueueTaskFn == nil) {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	for _, assetID := range append(append([]uint{}, req.ProductAssetIDs...), req.ReferenceAssetIDs...) {
		if _, err := mediaService.Service.Asset.FindAsset(assetID, actor.CompanyID); err != nil {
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

	orgIDCopy := actor.CompanyID
	sourceOrgIDCopy := actor.SourceOrgID
	task := model.Task{
		OrgID: &orgIDCopy, SourceOrgID: &sourceOrgIDCopy, OwnerID: actor.UserID, Status: model.StatusQueued,
		ProductCount: len(req.ProductAssetIDs), ReferenceCount: len(req.ReferenceAssetIDs),
		Prompt: trimText(req.Prompt, 2000), QueueVersion: 1,
		Mode: mode, SellingPoints: trimText(req.SellingPoints, 2000), SettingsExtra: "{}",
	}
	if mode == model.ModeModule || mode == model.ModeProductSet {
		task.Platform = req.Platform
		task.Language = req.Language
		task.ModuleCount = len(req.ModuleCodes)
		if mode == model.ModeProductSet {
			task.ModuleCount = productSetCount(req.ProductSetItems)
		}
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompanyTaskCreation(tx, actor.CompanyID); err != nil {
			return err
		}
		var inFlight int64
		if err := tx.Model(&model.Task{}).
			Where("org_id = ? AND status IN ?", actor.CompanyID, []string{model.StatusQueued, model.StatusProcessing}).
			Count(&inFlight).Error; err != nil {
			return fmt.Errorf("检查在途详情页任务失败: %w", err)
		}
		if inFlight >= model.MaxInFlightTasks {
			return fmt.Errorf("当前企业已有 %d 个详情页任务在处理中，请稍后再试", inFlight)
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建详情页生成任务失败: %w", err)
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
		results, err := buildResultPlaceholders(task.ID, mode, req)
		if err != nil {
			return err
		}
		if err := tx.Create(&results).Error; err != nil {
			return fmt.Errorf("创建生成结果占位记录失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := s.enqueue(&task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id uint, actor Actor) (*modelResponse.TaskDetail, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("任务ID、组织身份或数据库无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
		return nil, fmt.Errorf("任务不存在或无权访问: id=%d: %w", id, err)
	}
	relations := make([]model.TaskAsset, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("role ASC, position ASC").Find(&relations).Error; err != nil {
		return nil, fmt.Errorf("查询任务素材失败: %w", err)
	}
	detail := &modelResponse.TaskDetail{
		Task: task, Products: make([]modelResponse.AssetSummary, 0),
		References: make([]modelResponse.AssetSummary, 0), Results: make([]modelResponse.ResultItem, 0),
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
	results := make([]model.Result, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("id ASC").Find(&results).Error; err != nil {
		return nil, fmt.Errorf("查询生成结果失败: %w", err)
	}
	for _, result := range results {
		item := modelResponse.ResultItem{Result: result}
		if result.ReferenceAssetID != 0 {
			reference, err := findAssetSummary(result.ReferenceAssetID, actor.CompanyID, assetCache)
			if err != nil {
				return nil, err
			}
			item.Reference = &reference
		}
		if task.Mode == model.ModeProductSet {
			if role, ok := model.FindProductSetRole(result.ModuleCode); ok {
				item.ModuleName = role.Name
			}
		} else if module, ok := model.FindModule(result.ModuleCode); ok {
			item.ModuleName = module.Name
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

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskSearch, actor Actor) ([]model.Task, int64, error) {
	list := make([]model.Task, 0)
	if global.GVA_DB == nil {
		return list, 0, fmt.Errorf("组织身份或数据库无效")
	}
	if err := validateActor(actor); err != nil {
		return list, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ?", actor.CompanyID)
	if strings.TrimSpace(req.Status) != "" {
		db = db.Where("status = ?", strings.TrimSpace(req.Status))
	}
	if req.Mode != "" {
		if req.Mode == model.ModeReference {
			db = db.Where("mode = ? OR mode = ?", model.ModeReference, "")
		} else {
			db = db.Where("mode = ?", req.Mode)
		}
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计生成任务失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询生成任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) RetryTask(ctx context.Context, id uint, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || (global.GVA_ASYNQ_CLIENT == nil && s.enqueueTaskFn == nil) {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompanyTaskCreation(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重试: %w", err)
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以重试任务")
		}
		if err := s.requireModeAccess(ctx, actor, task.Mode); err != nil {
			return err
		}
		if err := s.requireSavedAccess(ctx, &task); err != nil {
			return err
		}
		if task.Status != model.StatusFailed {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
		var inFlight int64
		if err := tx.Model(&model.Task{}).
			Where("org_id = ? AND status IN ?", actor.CompanyID, []string{model.StatusQueued, model.StatusProcessing}).
			Count(&inFlight).Error; err != nil {
			return fmt.Errorf("检查在途详情页任务失败: %w", err)
		}
		if inFlight >= model.MaxInFlightTasks {
			return fmt.Errorf("当前企业已有 %d 个详情页任务在处理中，请稍后再试", inFlight)
		}
		if err := tx.Model(&model.Result{}).Where("task_id = ? AND status != ?", task.ID, model.StatusSucceeded).
			Updates(map[string]any{"status": model.StatusQueued, "error_message": "", "started_at": nil, "finished_at": nil}).Error; err != nil {
			return fmt.Errorf("重置失败结果状态失败: %w", err)
		}
		if err := tx.Model(&task).Updates(map[string]any{
			"status": model.StatusQueued, "error_message": "", "finished_at": nil,
			"queue_version": gorm.Expr("queue_version + 1"),
		}).Error; err != nil {
			return fmt.Errorf("重置任务状态失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	if err := s.enqueue(&task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

// RetryResult re-queues one failed result. The worker skips results that are
// already succeeded, so re-enqueuing the parent task only reruns this slot —
// no duplicate images and no duplicate model spend.
func (s *TaskService) RetryResult(ctx context.Context, id uint, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("结果ID或数据库无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompanyTaskCreation(tx, actor.CompanyID); err != nil {
			return err
		}
		// Match CreateTask/RetryTask lock order: company, parent task, result.
		// The subquery locates the parent without locking a result first, which
		// would deadlock against whole-task retry/deletion holding the parent.
		parentID := tx.Model(&model.Result{}).Select("task_id").Where("id = ?", id)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = (?) AND org_id = ?", parentID, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重试: resultId=%d: %w", id, err)
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("无权重试他人的生成结果: resultId=%d", id)
		}
		var result model.Result
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND task_id = ?", id, task.ID).First(&result).Error; err != nil {
			return fmt.Errorf("生成结果不存在: resultId=%d: %w", id, err)
		}
		if err := s.requireModeAccess(ctx, actor, task.Mode); err != nil {
			return err
		}
		if err := s.requireSavedAccess(ctx, &task); err != nil {
			return err
		}
		if result.Status != model.StatusFailed {
			return fmt.Errorf("当前结果状态不允许重试: %s", result.Status)
		}
		if task.Status == model.StatusQueued || task.Status == model.StatusProcessing {
			return fmt.Errorf("任务正在生成中，请等待本轮结束后再重试")
		}
		var inFlight int64
		if err := tx.Model(&model.Task{}).
			Where("org_id = ? AND status IN ?", actor.CompanyID, []string{model.StatusQueued, model.StatusProcessing}).
			Count(&inFlight).Error; err != nil {
			return fmt.Errorf("检查在途详情页任务失败: %w", err)
		}
		if inFlight >= model.MaxInFlightTasks {
			return fmt.Errorf("当前企业已有 %d 个详情页任务在处理中，请稍后再试", inFlight)
		}
		if err := tx.Model(&result).Updates(map[string]any{
			"status": model.StatusQueued, "error_message": "", "started_at": nil, "finished_at": nil,
		}).Error; err != nil {
			return fmt.Errorf("重置生成结果状态失败: resultId=%d: %w", id, err)
		}
		if err := tx.Model(&task).Updates(map[string]any{
			"status": model.StatusQueued, "error_message": "", "finished_at": nil,
			"queue_version": gorm.Expr("queue_version + 1"),
		}).Error; err != nil {
			return fmt.Errorf("重置任务状态失败: taskId=%d: %w", task.ID, err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	})
	if err != nil {
		return nil, err
	}
	if err := s.enqueue(&task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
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
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权删除: %w", err)
		}
		if !actor.CanDelete(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以删除任务")
		}
		if task.Status == model.StatusQueued || task.Status == model.StatusProcessing {
			return fmt.Errorf("任务正在生成中，暂不能删除")
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.Result{}).Error; err != nil {
			return fmt.Errorf("删除任务结果关系失败: %w", err)
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.TaskAsset{}).Error; err != nil {
			return fmt.Errorf("删除任务素材关系失败: %w", err)
		}
		result := tx.Where("id = ? AND org_id = ?", task.ID, actor.CompanyID).Delete(&model.Task{})
		if result.Error != nil {
			return fmt.Errorf("删除任务失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("任务不存在或无权删除: id=%d", id)
		}
		return nil
	})
}

func lockCompanyTaskCreation(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const lockNamespace int64 = 445047
	lockKey := lockNamespace*1_000_000_000 + int64(companyID)
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", lockKey).Error; err != nil {
		return fmt.Errorf("锁定企业详情页任务创建失败: %w", err)
	}
	return nil
}

// normalizeMode defaults an absent mode to reference so that pre-existing
// clients and historical requests keep working unchanged.
func normalizeMode(mode string) string {
	if strings.TrimSpace(mode) == "" {
		return model.ModeReference
	}
	return strings.TrimSpace(mode)
}

func validateTaskInput(mode string, req modelRequest.CreateTaskRequest) error {
	if len(req.ProductAssetIDs) == 0 || len(req.ProductAssetIDs) > model.MaxProductImages {
		return fmt.Errorf("产品图数量必须为 1-%d 张", model.MaxProductImages)
	}
	seen := make(map[uint]string, len(req.ProductAssetIDs)+len(req.ReferenceAssetIDs))
	for _, id := range req.ProductAssetIDs {
		if id == 0 {
			return fmt.Errorf("产品图素材ID无效")
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("产品图包含重复素材: assetId=%d", id)
		}
		seen[id] = model.AssetRoleProduct
	}

	switch mode {
	case model.ModeReference:
		if len(req.ModuleCodes) > 0 || len(req.ProductSetItems) > 0 {
			return fmt.Errorf("参考复刻模式不接受模块或套图配置")
		}
		if len(req.ReferenceAssetIDs) == 0 || len(req.ReferenceAssetIDs) > model.MaxReferenceImages {
			return fmt.Errorf("参考详情页数量必须为 1-%d 张", model.MaxReferenceImages)
		}
		for _, id := range req.ReferenceAssetIDs {
			if id == 0 {
				return fmt.Errorf("参考图素材ID无效")
			}
			if role, exists := seen[id]; exists {
				return fmt.Errorf("素材不能重复或同时用于两个分组: assetId=%d role=%s", id, role)
			}
			seen[id] = model.AssetRoleReference
		}
		return nil
	case model.ModeProductSet:
		return validateProductSetInput(req)
	case model.ModeModule:
		if len(req.ProductSetItems) > 0 {
			return fmt.Errorf("详情模块模式不接受套图配置")
		}
		if len(req.ReferenceAssetIDs) > 0 {
			return fmt.Errorf("模块编排模式不接受参考详情页")
		}
		if len(req.ModuleCodes) == 0 || len(req.ModuleCodes) > model.MaxModules {
			return fmt.Errorf("勾选模块数量必须为 1-%d 个", model.MaxModules)
		}
		seenModule := make(map[string]struct{}, len(req.ModuleCodes))
		for _, code := range req.ModuleCodes {
			if _, ok := model.FindModule(code); !ok {
				return fmt.Errorf("未知的详情模块: %s", code)
			}
			if _, exists := seenModule[code]; exists {
				return fmt.Errorf("勾选模块重复: %s", code)
			}
			seenModule[code] = struct{}{}
		}
		if _, ok := model.FindPlatform(req.Platform); !ok {
			return fmt.Errorf("未知的目标平台: %s", req.Platform)
		}
		if _, ok := model.FindLanguage(req.Language); !ok {
			return fmt.Errorf("未知的输出语言: %s", req.Language)
		}
		return nil
	default:
		return fmt.Errorf("未知的生成模式: %s", mode)
	}
}

// buildResultPlaceholders creates one queued result per generation slot: one per
// reference image in reference mode, one per selected module in module mode.
// Creation order is preserved and results are always read back by id ASC, so the
// module order the user picked is the order they see.
func buildResultPlaceholders(taskID uint, mode string, req modelRequest.CreateTaskRequest) ([]model.Result, error) {
	if mode == model.ModeProductSet {
		return buildProductSetResults(taskID, req)
	}
	if mode == model.ModeModule {
		platform, ok := model.FindPlatform(req.Platform)
		if !ok {
			return nil, fmt.Errorf("未知的目标平台: %s", req.Platform)
		}
		language, ok := model.FindLanguage(req.Language)
		if !ok {
			return nil, fmt.Errorf("未知的输出语言: %s", req.Language)
		}
		results := make([]model.Result, 0, len(req.ModuleCodes))
		for _, code := range req.ModuleCodes {
			module, ok := model.FindModule(code)
			if !ok {
				return nil, fmt.Errorf("未知的详情模块: %s", code)
			}
			results = append(results, model.Result{
				TaskID: taskID, ReferenceAssetID: 0, ModuleCode: module.Code, Status: model.StatusQueued,
				Prompt: buildApparelModulePrompt(len(req.ProductAssetIDs), module, platform, language, req.SellingPoints, req.Prompt),
			})
		}
		return results, nil
	}
	results := make([]model.Result, 0, len(req.ReferenceAssetIDs))
	for _, assetID := range req.ReferenceAssetIDs {
		results = append(results, model.Result{
			TaskID: taskID, ReferenceAssetID: assetID, Status: model.StatusQueued,
			Prompt: buildGenerationPrompt(len(req.ProductAssetIDs), req.Prompt),
		})
	}
	return results, nil
}

// expectedResultCount is how many successful results mean "task complete".
// Reference mode counts reference images, module mode counts selected modules.
func expectedResultCount(task *model.Task) int {
	if task == nil {
		return 0
	}
	if task.Mode == model.ModeModule || task.Mode == model.ModeProductSet {
		return task.ModuleCount
	}
	return task.ReferenceCount
}

// buildModulePrompt composes the per-module generation prompt from the module's
// visual job, the platform register and the user's selling points.
func buildModulePrompt(productCount int, module model.DetailModule, platform model.Platform, language model.Language, sellingPoints string) string {
	base := fmt.Sprintf(`你是资深电商详情页视觉设计师。输入的 %d 张图片全部是同一件商品的产品图。
请以产品图中的真实商品为唯一主体，严格保持商品外形、结构、材质、颜色和关键细节，设计一张「%s」。
本模块的画面职责：%s
平台要求：%s
画面中出现的文字一律使用%s。
不得加入不属于本商品的商标、人物或其它商品；无法从产品图确认的参数、成分、尺寸和承诺一律不要编造。输出单张 %s 图片，画面完整、边缘干净。`,
		productCount, module.Name, module.PromptFragment, platform.StyleHint, language.Hint, platform.AspectRatio)
	if value := strings.TrimSpace(sellingPoints); value != "" {
		base += "\n商品卖点与要求：" + value
	}
	return base
}

func buildGenerationPrompt(productCount int, custom string) string {
	base := fmt.Sprintf(`你是资深电商详情页视觉设计师。输入共 %d 张图片：前 %d 张图片是产品图，最后 1 张图片是参考详情页。
请以产品图中的真实商品为唯一主体，严格保持商品外形、结构、材质、颜色和关键细节；学习最后一张参考详情页的构图、镜头、光影、版式节奏和信息层级，重新设计一张新的竖版电商详情图。
不得把参考图中的商品、品牌、商标、人物或不属于本商品的文字复制进结果；无法从产品图确认的参数不要编造。输出单张 1024x1536 图片，画面完整、边缘干净、适合中文电商详情页。`, productCount+1, productCount)
	if value := strings.TrimSpace(custom); value != "" {
		base += "\n用户补充要求：" + value
	}
	return base
}

func findAssetSummary(id, orgID uint, cache map[uint]modelResponse.AssetSummary) (modelResponse.AssetSummary, error) {
	if value, ok := cache[id]; ok {
		return value, nil
	}
	asset, err := mediaService.Service.Asset.FindAsset(id, orgID)
	if err != nil {
		if isNotFound(err) || strings.Contains(err.Error(), "不存在或无权访问") {
			placeholder := modelResponse.AssetSummary{
				ID: id, Name: "素材已删除", OriginalFilename: "素材已删除", ProcessingStatus: mediaModel.ProcessingStatusFailed,
			}
			cache[id] = placeholder
			return placeholder, nil
		}
		return modelResponse.AssetSummary{}, fmt.Errorf("查询任务素材失败: assetId=%d: %w", id, err)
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

func isNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func (s *TaskService) enqueue(task *model.Task) error {
	if s.enqueueTaskFn != nil {
		return s.enqueueTaskFn(task)
	}
	return enqueueTask(task)
}
