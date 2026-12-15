package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/request"
	modelResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/response"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TaskService struct{}

func (s *TaskService) GetConfig(ctx context.Context) modelResponse.Config {
	config := modelResponse.Config{PromptVersion: model.PromptVersion, PlanCounts: []int{3, 4, 5}, RulePacks: listRulePacks(), AnalysisModels: make([]modelResponse.AnalysisModelOption, 0)}
	candidates, err := listAnalysisModels(ctx)
	if err != nil {
		config.AnalysisUnavailableReason = safeError(err)
	} else {
		config.AnalysisModels = candidates
	}
	visionModel, err := resolveAnalysisModel(ctx, 0)
	if err != nil {
		config.AnalysisUnavailableReason = "请在模型管理中配置可用的 Claude/GPT 视觉模型: " + safeError(err)
	} else {
		config.AnalysisAvailable = true
		config.AnalysisModel = modelDisplayName(visionModel)
		config.AnalysisModelID = visionModel.ID
	}
	imageModel, err := resolveImageModel(ctx)
	if err != nil {
		config.GenerationUnavailableReason = safeError(err)
	} else if err := validateImageEditModel(imageModel); err != nil {
		config.GenerationUnavailableReason = safeError(err)
	} else {
		config.GenerationAvailable = true
		config.GenerationModel = modelDisplayName(imageModel)
	}
	return config
}

func (s *TaskService) CreateTask(ctx context.Context, req modelRequest.CreateTaskRequest, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, actor.CompanyID); err != nil {
		return nil, err
	}
	if err := validateTaskAssets(req.ProductAssetID, req.ReferenceAssetID, req.SpokespersonAssetID, req.SpokespersonSignatureAssetID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.RulePack) != "buv-xiaolvni" {
		return nil, fmt.Errorf("当前只开放 BUV 小绿泥商品卡裂变")
	}
	if _, err := getRulePack(strings.TrimSpace(req.RulePack)); err != nil {
		return nil, err
	}
	assets := []struct {
		id   uint
		role string
	}{{req.ProductAssetID, "产品白底图"}, {req.ReferenceAssetID, "参考爆款图"}}
	if req.SpokespersonAssetID != nil {
		assets = append(assets, struct {
			id   uint
			role string
		}{*req.SpokespersonAssetID, "代言人人物画像"})
		assets = append(assets, struct {
			id   uint
			role string
		}{*req.SpokespersonSignatureAssetID, "代言人签名"})
	}
	for _, input := range assets {
		asset, err := mediaService.Service.Asset.FindAsset(input.id, actor.CompanyID)
		if err != nil {
			return nil, fmt.Errorf("%s不存在或无权访问: assetId=%d: %w", input.role, input.id, err)
		}
		if err := validateSourceAsset(asset.MIMEType, asset.FileSize); err != nil {
			return nil, fmt.Errorf("%s无效: %w", input.role, err)
		}
		if asset.ProcessingStatus != mediaModel.ProcessingStatusReady {
			return nil, fmt.Errorf("%s尚未处理完成: status=%s", input.role, asset.ProcessingStatus)
		}
	}
	visionModel, err := resolveAnalysisModel(ctx, req.AnalysisModelID)
	if err != nil {
		return nil, fmt.Errorf("请在模型管理中配置可用的 Claude/GPT 视觉模型: %w", err)
	}
	orgID := actor.CompanyID
	sourceOrgID := actor.SourceOrgID
	task := model.Task{
		OrgID: &orgID, SourceOrgID: &sourceOrgID, OwnerID: actor.UserID,
		ProductAssetID: req.ProductAssetID, ReferenceAssetID: req.ReferenceAssetID,
		SpokespersonAssetID: req.SpokespersonAssetID, SpokespersonSignatureAssetID: req.SpokespersonSignatureAssetID, VisionModelID: &visionModel.ID, VisionModelName: visionModel.Name, RulePack: strings.TrimSpace(req.RulePack),
		Status: model.TaskStatusAnalysisQueued, CopyOptions: datatypes.JSON([]byte(`{}`)),
		Analysis: datatypes.JSON([]byte(`{}`)), PromptVersion: model.PromptVersion, QueueVersion: 1,
	}
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Create(&task).Error; err != nil {
			return fmt.Errorf("创建主图裂变任务失败: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := enqueueTaskStage(AnalyzeTaskType, &task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) GetTaskDetail(ctx context.Context, id uint, actor Actor) (*modelResponse.TaskDetail, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("任务ID或数据库无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
		return nil, fmt.Errorf("任务不存在或无权访问: id=%d: %w", id, err)
	}
	product, err := mediaService.Service.Asset.FindAsset(task.ProductAssetID, actor.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("读取产品白底图失败: assetId=%d: %w", task.ProductAssetID, err)
	}
	reference, err := mediaService.Service.Asset.FindAsset(task.ReferenceAssetID, actor.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("读取参考爆款图失败: assetId=%d: %w", task.ReferenceAssetID, err)
	}
	detail := &modelResponse.TaskDetail{Task: task, Product: assetSummary(*product), Reference: assetSummary(*reference), Plans: make([]modelResponse.PlanItem, 0)}
	if task.SpokespersonAssetID != nil {
		spokesperson, err := mediaService.Service.Asset.FindAsset(*task.SpokespersonAssetID, actor.CompanyID)
		if err != nil {
			return nil, fmt.Errorf("读取代言人图失败: assetId=%d: %w", *task.SpokespersonAssetID, err)
		}
		summary := assetSummary(*spokesperson)
		detail.Spokesperson = &summary
	}
	if task.SpokespersonSignatureAssetID != nil {
		asset, err := mediaService.Service.Asset.FindAsset(*task.SpokespersonSignatureAssetID, actor.CompanyID)
		if err != nil {
			return nil, fmt.Errorf("读取代言人签名失败: %w", err)
		}
		summary := assetSummary(*asset)
		detail.SpokespersonSignature = &summary
	}
	plans := make([]model.Plan, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ? AND org_id = ?", task.ID, actor.CompanyID).Order("position ASC").Find(&plans).Error; err != nil {
		return nil, fmt.Errorf("查询主图方案失败: %w", err)
	}
	for _, plan := range plans {
		item := modelResponse.PlanItem{Plan: plan}
		if plan.GeneratedAssetID != nil {
			asset, err := mediaService.Service.Asset.FindAsset(*plan.GeneratedAssetID, actor.CompanyID)
			if err == nil {
				summary := assetSummary(*asset)
				item.Generated = &summary
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("读取生成素材失败: assetId=%d: %w", *plan.GeneratedAssetID, err)
			}
		}
		detail.Plans = append(detail.Plans, item)
	}
	return detail, nil
}

func (s *TaskService) GetTaskList(ctx context.Context, req modelRequest.TaskSearch, actor Actor) ([]model.Task, int64, error) {
	list := make([]model.Task, 0)
	if global.GVA_DB == nil {
		return list, 0, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return list, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).Where("org_id = ?", actor.CompanyID)
	if status := strings.TrimSpace(req.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if rulePack := strings.TrimSpace(req.RulePack); rulePack != "" {
		db = db.Where("rule_pack = ?", rulePack)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计主图裂变任务失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询主图裂变任务失败: %w", err)
	}
	return list, total, nil
}

func (s *TaskService) CreatePlans(ctx context.Context, req modelRequest.CreatePlansRequest, actor Actor) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", req.TaskID, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权扩展: %w", err)
		}
		if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
			return err
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以扩展方案")
		}
		if _, err := parseAnalysisPayload(string(task.Analysis)); err != nil {
			return fmt.Errorf("参考图分析尚未就绪，不能扩展方案: %w", err)
		}
		if err := validatePlanRequest(task.RulePack, req.Direction, req.Count); err != nil {
			return err
		}
		pack, err := getRulePack(task.RulePack)
		if err != nil {
			return err
		}
		normalizedOptions, err := normalizeCopyOptions(*pack, req.CopyOptions)
		if err != nil {
			return err
		}
		if task.Status != model.TaskStatusAnalysisReady && task.Status != model.TaskStatusPlansReady && task.Status != model.TaskStatusCompleted && task.Status != model.TaskStatusFailed {
			return fmt.Errorf("当前任务状态不允许扩展方案: %s", task.Status)
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID); err != nil {
			return err
		}
		var active int64
		if err := tx.Model(&model.Plan{}).Where("task_id = ? AND status IN ?", task.ID, []string{model.PlanStatusQueued, model.PlanStatusProcessing}).Count(&active).Error; err != nil {
			return fmt.Errorf("检查方案状态失败: %w", err)
		}
		if active > 0 {
			return fmt.Errorf("仍有方案正在生成，不能重新扩展")
		}
		updates := map[string]any{
			"direction": req.Direction, "plan_count": req.Count, "status": model.TaskStatusPlanning,
			"copy_options": datatypes.JSON(normalizedOptions), "queue_version": gorm.Expr("queue_version + 1"),
			"error_message": "", "started_at": nil, "finished_at": nil,
		}
		if err := tx.Model(&task).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新方案扩展状态失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	}); err != nil {
		return nil, err
	}
	if err := enqueueTaskStage(PlanTaskType, &task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return &task, nil
}

func (s *TaskService) UpdatePlanBrief(ctx context.Context, req modelRequest.UpdatePlanBriefRequest, actor Actor) (*model.Plan, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	payload := PlanPayload{
		SceneDesc: strings.TrimSpace(req.SceneDesc), SubjectDesc: strings.TrimSpace(req.SubjectDesc),
		Composition: strings.TrimSpace(req.Composition), Atmosphere: strings.TrimSpace(req.Atmosphere),
		TextBlocks: make([]PlanTextBlock, 0, len(req.TextBlocks)),
	}
	for _, block := range req.TextBlocks {
		payload.TextBlocks = append(payload.TextBlocks, PlanTextBlock{Role: strings.TrimSpace(block.Role), Content: strings.TrimSpace(block.Content), Zone: strings.TrimSpace(block.Zone)})
	}
	if payload.SceneDesc == "" || payload.SubjectDesc == "" || payload.Composition == "" || payload.Atmosphere == "" {
		return nil, fmt.Errorf("场景、主体、构图和光线描述不得为空")
	}
	if err := validatePlanTextBlocks(payload.TextBlocks); err != nil {
		return nil, err
	}
	var plan model.Plan
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", req.PlanID, actor.CompanyID).First(&plan).Error; err != nil {
			return fmt.Errorf("方案不存在或无权修改: %w", err)
		}
		var task model.Task
		if err := tx.Where("id = ? AND org_id = ?", plan.TaskID, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("所属任务不存在或无权访问: %w", err)
		}
		if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
			return err
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以修改方案简报")
		}
		if !taskAllowsPlanMutation(task.Status) {
			return fmt.Errorf("当前任务状态不允许修改方案: %s", task.Status)
		}
		if plan.Status == model.PlanStatusQueued || plan.Status == model.PlanStatusProcessing {
			return fmt.Errorf("方案正在生成，暂不能修改简报")
		}
		pack, err := getRulePack(task.RulePack)
		if err != nil {
			return err
		}
		var analysis AnalysisPayload
		if err := json.Unmarshal(task.Analysis, &analysis); err != nil {
			return fmt.Errorf("读取参考图拆解失败: %w", err)
		}
		hasGroup := task.SpokespersonAssetID != nil || analysis.Template.complete()
		var layout *endorsementLayout
		if hasGroup {
			value := fitEndorsementLayoutToSources(ctx, decideEndorsementLayout(analysis.Template), &task)
			layout = &value
		}
		normalizeEndorsementZones(payload.TextBlocks, layout)
		prompt := compileImagePrompt(*pack, payload, layout)
		overlay := textOverlayFromBlocks(payload.TextBlocks)
		violations := validatePlanBrief(*pack, payload, prompt, analysisHasFooter(analysis))
		validationRaw, err := json.Marshal(violations)
		if err != nil {
			return fmt.Errorf("序列化校验结果失败: %w", err)
		}
		status := model.PlanStatusDraft
		if hasBlockingViolation(violations) {
			status = model.PlanStatusBlocked
		}
		textBlocksRaw, err := json.Marshal(payload.TextBlocks)
		if err != nil {
			return fmt.Errorf("序列化方案文字块失败: %w", err)
		}
		updates := map[string]any{"scene_desc": payload.SceneDesc, "subject_desc": payload.SubjectDesc, "composition": payload.Composition, "atmosphere": payload.Atmosphere,
			"text_blocks": datatypes.JSON(textBlocksRaw), "image_prompt": prompt, "text_overlay": overlay, "validation": datatypes.JSON(validationRaw),
			"prompt_edit_version": gorm.Expr("prompt_edit_version + 1"), "prompt_dirty": true, "error_message": "", "status": status}
		if err := tx.Model(&plan).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新方案简报失败: %w", err)
		}
		return tx.Where("id = ?", plan.ID).First(&plan).Error
	}); err != nil {
		return nil, err
	}
	return &plan, nil
}

func (s *TaskService) GeneratePlan(ctx context.Context, planID uint, actor Actor) (*model.Plan, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	plans, err := queuePlansForGeneration(ctx, []uint{planID}, actor)
	if err != nil {
		return nil, err
	}
	if err := enqueuePlanGeneration(&plans[0]); err != nil {
		markPlanEnqueueFailed(plans[0].ID, actor.CompanyID, err)
		return nil, err
	}
	return &plans[0], nil
}

func (s *TaskService) GenerateAllPlans(ctx context.Context, taskID uint, actor Actor) ([]model.Plan, error) {
	plans := make([]model.Plan, 0)
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return plans, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	if err := validateActor(actor); err != nil {
		return plans, err
	}
	var task model.Task
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", taskID, actor.CompanyID).First(&task).Error; err != nil {
		return plans, fmt.Errorf("任务不存在或无权批量生成: %w", err)
	}
	if !actor.CanManage(task.OwnerID) {
		return plans, fmt.Errorf("只有任务发起人或公司管理员可以批量生成方案")
	}
	if !taskAllowsPlanMutation(task.Status) {
		return plans, fmt.Errorf("当前任务状态不允许批量生成方案: %s", task.Status)
	}
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ? AND org_id = ?", taskID, actor.CompanyID).Order("position ASC").Find(&plans).Error; err != nil {
		return plans, fmt.Errorf("查询批量生成方案失败: %w", err)
	}
	candidates := batchGenerationCandidates(plans)
	if len(candidates) == 0 {
		return nil, fmt.Errorf("没有可生成的方案")
	}
	ids := make([]uint, 0, len(candidates))
	for _, plan := range candidates {
		ids = append(ids, plan.ID)
	}
	queued, err := queuePlansForGeneration(ctx, ids, actor)
	if err != nil {
		return nil, fmt.Errorf("批量生成预检失败: %w", err)
	}
	enqueueErrors := make([]error, 0)
	succeeded := make([]model.Plan, 0, len(queued))
	for index := range queued {
		if err := enqueuePlanGeneration(&queued[index]); err != nil {
			markPlanEnqueueFailed(queued[index].ID, actor.CompanyID, err)
			enqueueErrors = append(enqueueErrors, fmt.Errorf("第 %d 个方案入队失败: %w", queued[index].Position, err))
			continue
		}
		succeeded = append(succeeded, queued[index])
	}
	return succeeded, errors.Join(enqueueErrors...)
}

func (s *TaskService) RetryTask(ctx context.Context, id uint, actor Actor, selected uint) (*model.Task, error) {
	if global.GVA_DB == nil || global.GVA_ASYNQ_CLIENT == nil {
		return nil, fmt.Errorf("数据库或 Redis/Asynq 未初始化")
	}
	task, taskType, err := prepareTaskRetry(ctx, id, actor, selected)
	if err != nil {
		return nil, err
	}
	if err := enqueueTaskStage(taskType, task); err != nil {
		markTaskEnqueueFailed(task.ID, actor.CompanyID, err)
		return nil, err
	}
	return task, nil
}

// Persist the selected model and queue version together before enqueueing.
func prepareTaskRetry(ctx context.Context, id uint, actor Actor, selected uint) (*model.Task, string, error) {
	if err := validateActor(actor); err != nil {
		return nil, "", err
	}
	var task model.Task
	taskType := AnalyzeTaskType
	if err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("任务不存在或无权重试: %w", err)
		}
		if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
			return err
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以重试任务")
		}
		if task.Status != model.TaskStatusFailed {
			return fmt.Errorf("当前任务状态不允许重试: %s", task.Status)
		}
		if err := ensureTaskCapacity(tx, actor.CompanyID); err != nil {
			return err
		}
		status := model.TaskStatusAnalysisQueued
		var analysis AnalysisPayload
		if len(task.Analysis) > 2 && json.Unmarshal(task.Analysis, &analysis) == nil && strings.TrimSpace(analysis.Formula) != "" && task.PlanCount > 0 {
			taskType = PlanTaskType
			status = model.TaskStatusPlanning
		}
		updates := map[string]any{
			"status": status, "queue_version": gorm.Expr("queue_version + 1"), "error_message": "", "started_at": nil, "finished_at": nil,
		}
		if selected != 0 {
			var chosen mmModel.Model
			if err := tx.Preload("Provider").First(&chosen, selected).Error; err != nil {
				return fmt.Errorf("所选分析模型不可用: %w", err)
			}
			if err := validateAnalysisModel(chosen); err != nil {
				return err
			}
			updates["vision_model_id"] = chosen.ID
			updates["vision_model_name"] = chosen.Name
		}
		if err := tx.Model(&task).Updates(updates).Error; err != nil {
			return fmt.Errorf("重置任务失败: %w", err)
		}
		return tx.Where("id = ?", task.ID).First(&task).Error
	}); err != nil {
		return nil, "", err
	}
	return &task, taskType, nil
}

func (s *TaskService) RetryPlan(ctx context.Context, id uint, actor Actor) (*model.Plan, error) {
	var plan model.Plan
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&plan).Error; err != nil {
		return nil, fmt.Errorf("方案不存在或无权重试: %w", err)
	}
	if plan.Status != model.PlanStatusFailed {
		return nil, fmt.Errorf("只有失败方案可以重试")
	}
	return s.GeneratePlan(ctx, id, actor)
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
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以删除任务")
		}
		if task.Status == model.TaskStatusAnalysisQueued || task.Status == model.TaskStatusAnalyzing || task.Status == model.TaskStatusPlanning || task.Status == model.TaskStatusGenerating {
			return fmt.Errorf("任务正在处理中，暂不能删除")
		}
		var active int64
		if err := tx.Model(&model.Plan{}).Where("task_id = ? AND status IN ?", task.ID, []string{model.PlanStatusQueued, model.PlanStatusProcessing}).Count(&active).Error; err != nil {
			return fmt.Errorf("检查方案状态失败: %w", err)
		}
		if active > 0 {
			return fmt.Errorf("仍有方案正在生成，暂不能删除")
		}
		if err := tx.Where("task_id = ?", task.ID).Delete(&model.Plan{}).Error; err != nil {
			return fmt.Errorf("删除方案失败: %w", err)
		}
		result := tx.Where("id = ? AND org_id = ?", task.ID, actor.CompanyID).Delete(&model.Task{})
		if result.Error != nil {
			return fmt.Errorf("删除任务失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("删除任务失败: 更新行数为 %d", result.RowsAffected)
		}
		return nil
	})
}

func lockCompany(tx *gorm.DB, companyID uint) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	const namespace int64 = 447251
	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", namespace*1_000_000_000+int64(companyID)).Error; err != nil {
		return fmt.Errorf("锁定企业主图裂变任务失败: %w", err)
	}
	return nil
}

func ensureTaskCapacity(tx *gorm.DB, companyID uint) error {
	inFlight := []string{model.TaskStatusAnalysisQueued, model.TaskStatusAnalyzing, model.TaskStatusPlanning, model.TaskStatusGenerating}
	var count int64
	if err := tx.Model(&model.Task{}).Where("org_id = ? AND status IN ?", companyID, inFlight).Count(&count).Error; err != nil {
		return fmt.Errorf("检查在途主图裂变任务失败: %w", err)
	}
	if count >= model.MaxInFlightTasks {
		return fmt.Errorf("当前企业已有 %d 个主图裂变任务在处理中，请稍后再试", count)
	}
	return nil
}

func assetSummary(asset mediaModel.MediaAsset) modelResponse.AssetSummary {
	return modelResponse.AssetSummary{
		ID: asset.ID, Name: asset.Name, OriginalFilename: asset.OriginalFilename,
		MIMEType: asset.MIMEType, FileSize: asset.FileSize, Width: asset.Width, Height: asset.Height,
		ProcessingStatus: asset.ProcessingStatus,
	}
}

func modelDisplayName(value mmModel.Model) string {
	if strings.TrimSpace(value.DisplayName) != "" {
		return value.DisplayName
	}
	return value.Name
}

func taskAllowsPlanMutation(status string) bool {
	return status == model.TaskStatusPlansReady || status == model.TaskStatusGenerating || status == model.TaskStatusCompleted
}

func normalizeJSON(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 || string(value) == "null" {
		return datatypes.JSON([]byte(`{}`))
	}
	return value
}

func ensurePointsAvailable(ctx context.Context, orgID, ownerID uint, points int) error {
	if _, err := orgService.RequirePositiveAIBalance(ctx, orgID); err != nil {
		return err
	}
	if err := orgService.PointTransactionService.CheckMemberQuota(ctx, orgID, ownerID, points); err != nil {
		return err
	}
	balance, err := orgService.PointTransactionService.GetOrgPointsBalance(ctx, orgID)
	if err != nil {
		return fmt.Errorf("读取组织积分失败: %w", err)
	}
	if balance < points {
		return fmt.Errorf("组织积分不足：余额 %d，本次需 %d", balance, points)
	}
	return nil
}

func ensureGenerationAdmission(ctx context.Context, companyID, payerID uint, count, reservedCount int) error {
	if count <= 0 {
		return fmt.Errorf("图片生成数量必须大于 0")
	}
	if reservedCount < count {
		reservedCount = count
	}
	imageModel, err := resolveImageModel(ctx)
	if err != nil {
		return fmt.Errorf("读取主图裂变图片模型失败: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return err
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, companyID); err != nil {
		return err
	}
	// Plans are always billed to the original task owner in the worker. Admission
	// must use that same payer and include all of this owner's active reservations,
	// otherwise an administrator could pass with their own quota and charge another
	// member, or concurrent single-plan requests could each consume the same limit.
	memberReservedPoints, err := mmService.ImagePointsForModel(ctx, imageModel.ID, imageModel.Name, reservedCount)
	if err != nil {
		return fmt.Errorf("估算成员在途图片积分失败: %w", err)
	}
	if err := orgService.PointTransactionService.CheckMemberQuota(ctx, companyID, payerID, memberReservedPoints); err != nil {
		return err
	}
	reservedPoints, err := mmService.ImagePointsForModel(ctx, imageModel.ID, imageModel.Name, reservedCount)
	if err != nil {
		return fmt.Errorf("估算企业在途图片积分失败: %w", err)
	}
	balance, err := orgService.PointTransactionService.GetOrgPointsBalance(ctx, companyID)
	if err != nil {
		return fmt.Errorf("读取组织积分失败: %w", err)
	}
	if balance < reservedPoints {
		return fmt.Errorf("组织积分不足：余额 %d，在途及本次生成预计需 %d", balance, reservedPoints)
	}
	return nil
}

func queuePlansForGeneration(ctx context.Context, planIDs []uint, actor Actor) ([]model.Plan, error) {
	if len(planIDs) == 0 {
		return nil, fmt.Errorf("没有可生成的方案")
	}
	plans := make([]model.Plan, 0, len(planIDs))
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The advisory lock serializes this plugin's capacity and budget admission
		// per company. Batch status changes are committed atomically, before Redis
		// enqueue starts, so deterministic preflight failures cannot partially queue.
		if err := lockCompany(tx, actor.CompanyID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ? AND org_id = ?", planIDs, actor.CompanyID).
			Order("position ASC").Find(&plans).Error; err != nil {
			return fmt.Errorf("锁定待生成方案失败: %w", err)
		}
		if len(plans) != len(planIDs) {
			return fmt.Errorf("部分方案不存在或无权生成")
		}
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", plans[0].TaskID, actor.CompanyID).First(&task).Error; err != nil {
			return fmt.Errorf("所属任务不存在或无权访问: %w", err)
		}
		if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
			return err
		}
		if !actor.CanManage(task.OwnerID) {
			return fmt.Errorf("只有任务发起人或公司管理员可以生成方案")
		}
		if !taskAllowsPlanMutation(task.Status) {
			return fmt.Errorf("当前任务状态不允许生成方案: %s", task.Status)
		}
		if err := requireCurrentReferencePlan(&task); err != nil {
			return err
		}
		for _, plan := range plans {
			if plan.TaskID != task.ID {
				return fmt.Errorf("批量生成只能包含同一任务的方案")
			}
			if err := validatePlanForGeneration(plan); err != nil {
				return fmt.Errorf("第 %d 个方案不可生成: %w", plan.Position, err)
			}
		}
		var active int64
		if err := tx.Model(&model.Plan{}).Where("org_id = ? AND status IN ?", actor.CompanyID, []string{model.PlanStatusQueued, model.PlanStatusProcessing}).Count(&active).Error; err != nil {
			return fmt.Errorf("检查企业在途生图方案失败: %w", err)
		}
		if err := validateGenerationCapacity(active, len(plans)); err != nil {
			return err
		}
		var ownerActive int64
		if err := tx.Model(&model.Plan{}).Joins("JOIN main_image_fission_tasks ON main_image_fission_tasks.id = main_image_fission_plans.task_id").
			Where("main_image_fission_plans.org_id = ? AND main_image_fission_tasks.owner_id = ? AND main_image_fission_plans.status IN ?", actor.CompanyID, task.OwnerID, []string{model.PlanStatusQueued, model.PlanStatusProcessing}).
			Count(&ownerActive).Error; err != nil {
			return fmt.Errorf("检查成员在途生图方案失败: %w", err)
		}
		if err := ensureGenerationAdmission(ctx, actor.CompanyID, task.OwnerID, len(plans), int(ownerActive)+len(plans)); err != nil {
			return err
		}
		for index := range plans {
			if err := tx.Model(&plans[index]).Updates(map[string]any{
				"status": model.PlanStatusQueued, "queue_version": gorm.Expr("queue_version + 1"),
				"error_message": "", "started_at": nil, "finished_at": nil,
			}).Error; err != nil {
				return fmt.Errorf("更新第 %d 个方案排队状态失败: %w", plans[index].Position, err)
			}
		}
		if err := tx.Model(&task).Updates(map[string]any{"status": model.TaskStatusGenerating, "finished_at": nil, "error_message": ""}).Error; err != nil {
			return fmt.Errorf("更新任务生成状态失败: %w", err)
		}
		plans = plans[:0]
		return tx.Where("id IN ?", planIDs).Order("position ASC").Find(&plans).Error
	})
	return plans, err
}

func validatePlanForGeneration(plan model.Plan) error {
	if !canQueuePlan(plan.Status) {
		return fmt.Errorf("当前方案状态不允许生成: %s", plan.Status)
	}
	var violations []Violation
	if len(plan.Validation) > 0 {
		if err := json.Unmarshal(plan.Validation, &violations); err != nil {
			return fmt.Errorf("方案校验结果损坏，请重新编辑提示词触发校验: %w", err)
		}
	}
	if hasBlockingViolation(violations) {
		return fmt.Errorf("方案存在阻断错误，不能生成")
	}
	if strings.TrimSpace(plan.ImagePrompt) == "" {
		return fmt.Errorf("图片提示词为空")
	}
	return nil
}

// Old images remain readable; explicitly re-expand before spending on a prompt
// that still contains the removed fixed-template rules.
func requireCurrentReferencePlan(task *model.Task) error {
	if task.RulePack == "buv-xiaolvni" && task.PromptVersion != model.PromptVersion {
		return fmt.Errorf("此任务方案尚未应用新版参考图与排版规范，请先在裂变设置中点击重新扩展，再生成图片；已有图片保留")
	}
	return nil
}
