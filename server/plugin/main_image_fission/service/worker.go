package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	imageGenService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkerService struct{}

var generationSlots = make(chan struct{}, 2)

func (s *WorkerService) HandleAnalyzeTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	claimed, done, err := claimTaskStage(ctx, payload.ID, payload.Version, model.TaskStatusAnalysisQueued, model.TaskStatusAnalyzing)
	if err != nil || done {
		return err
	}
	if err := s.analyze(ctx, claimed); err != nil {
		sanitized := errors.New(safeError(err))
		markTaskStageFailure(ctx, claimed.ID, AnalyzeTaskType, sanitized)
		return sanitized
	}
	return nil
}

func (s *WorkerService) analyzeReference(ctx context.Context, task *model.Task) (AnalysisPayload, mmModel.Model, error) {
	if task.OrgID == nil {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("分析任务公司标识为空")
	}
	delivery, err := mediaService.Service.Asset.GetAssetPreview(task.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("读取参考爆款图失败: assetId=%d: %w", task.ReferenceAssetID, err)
	}
	if err := validateImageBytes(delivery.Content, delivery.MIMEType); err != nil {
		return AnalysisPayload{}, mmModel.Model{}, err
	}
	visionModel, err := resolveAnalysisModel(ctx, analysisModelID(task.VisionModelID))
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("读取任务分析模型失败: %w", err)
	}
	maxTokens := 5000
	chatModel, err := agent_builder.BuildChatModel(ctx, visionModel, agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("构建视觉模型失败: %w", sanitizeVisionModelError(err, visionModel))
	}
	dataURI := "data:" + delivery.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(delivery.Content)
	modelCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	pack, err := getRulePack(task.RulePack)
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, err
	}
	result, err := chatModel.Generate(modelCtx, []*schema.Message{
		schema.SystemMessage(buildAnalysisSystemPrompt(*pack) + referenceLayoutInstructions),
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: "拆解这张电商主图，只返回约定 JSON。"},
			{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: dataURI}},
		}},
	})
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("视觉模型分析失败: %w", sanitizeVisionModelError(err, visionModel))
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return AnalysisPayload{}, mmModel.Model{}, fmt.Errorf("视觉模型返回空结果")
	}
	analysis, err := parseAnalysisPayload(result.Content)
	if err != nil {
		return AnalysisPayload{}, mmModel.Model{}, err
	}
	normalizedTemplate, templateErr := normalizeReferenceTemplate(analysis.Template, task.SpokespersonAssetID != nil)
	if templateErr != nil {
		return AnalysisPayload{}, mmModel.Model{}, templateErr
	}
	if normalizedTemplate == nil && analysis.Template != nil {
		reason := validateReferenceLayout(analysis.Template)
		if reason == nil {
			reason = fmt.Errorf("参考图代言组合不完整")
		}
		global.GVA_LOG.Warn("参考图代言布局不可用，无上传代言素材时按无模板继续", zap.Error(reason), zap.Uint("taskId", task.ID))
	}
	analysis.Template = normalizedTemplate
	return analysis, visionModel, nil
}

func (s *WorkerService) analyze(ctx context.Context, task *model.Task) error {
	analysis, visionModel, err := s.analyzeReference(ctx, task)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("序列化主图分析失败: %w", err)
	}
	now := time.Now()
	modelID := visionModel.ID
	update := global.GVA_DB.WithContext(ctx).Model(&model.Task{}).
		Where("id = ? AND org_id = ? AND queue_version = ? AND status = ?", task.ID, task.OrgID, task.QueueVersion, model.TaskStatusAnalyzing).
		Updates(map[string]any{
			"analysis": datatypes.JSON(raw), "prompt_version": model.PromptVersion, "status": model.TaskStatusAnalysisReady,
			"vision_model_id": &modelID, "vision_model_name": visionModel.Name,
			"error_message": "", "finished_at": &now,
		})
	if update.Error != nil {
		return fmt.Errorf("保存主图分析失败: %w", update.Error)
	}
	if update.RowsAffected != 1 {
		return fmt.Errorf("保存主图分析失败: 更新行数为 %d", update.RowsAffected)
	}
	return nil
}

func (s *WorkerService) HandlePlanTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	claimed, done, err := claimTaskStage(ctx, payload.ID, payload.Version, model.TaskStatusPlanning, model.TaskStatusPlanning)
	if err != nil || done {
		return err
	}
	if err := s.createPlans(ctx, claimed); err != nil {
		sanitized := errors.New(safeError(err))
		markTaskStageFailure(ctx, claimed.ID, PlanTaskType, sanitized)
		return sanitized
	}
	return nil
}

func (s *WorkerService) createPlans(ctx context.Context, task *model.Task) error {
	if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
		return err
	}
	if err := validatePlanRequest(task.RulePack, task.Direction, task.PlanCount); err != nil {
		return err
	}
	pack, err := getRulePack(task.RulePack)
	if err != nil {
		return err
	}
	if task.OrgID == nil {
		return fmt.Errorf("方案任务公司标识为空")
	}
	var analysis AnalysisPayload
	if task.PromptVersion != model.PromptVersion {
		// Refresh only when the user explicitly expands/retries; never rewrite
		// historical tasks in the background or reuse style-filtered observations.
		fresh, _, err := s.analyzeReference(ctx, task)
		if err != nil {
			return fmt.Errorf("按参考图重新拆解失败: %w", err)
		}
		analysis = fresh
	} else if err := json.Unmarshal(task.Analysis, &analysis); err != nil {
		return fmt.Errorf("读取主图分析失败: %w", err)
	}
	reference, err := mediaService.Service.Asset.GetAssetPreview(task.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取方案参考图失败: %w", err)
	}
	if err := validateImageBytes(reference.Content, reference.MIMEType); err != nil {
		return err
	}
	hasGroup := task.SpokespersonAssetID != nil || analysis.Template.complete()
	var layout *endorsementLayout
	if hasGroup {
		value := fitEndorsementLayoutToSources(ctx, decideEndorsementLayout(analysis.Template), task)
		layout = &value
	}
	userPrompt, err := buildPlanUserPrompt(analysis, *pack, task.Direction, task.PlanCount, json.RawMessage(task.CopyOptions), hasGroup)
	if err != nil {
		return err
	}
	systemPrompt, err := buildExpandSystem(*pack, task.Direction, layout)
	if err != nil {
		return err
	}
	visionModel, err := resolveAnalysisModel(ctx, analysisModelID(task.VisionModelID))
	if err != nil {
		return fmt.Errorf("读取任务方案模型失败: %w", err)
	}
	systemPrompt += "\n【参考图最终约束】继承原图的人群、场景、痛点、卖点逻辑、构图、主体数量、文字层级和每处文字任务；当前方向只调整表达重点，用户明确选项之外不改变原有场景及分区，上传素材每张必用。\n" + templatePrompt(analysis.Template, hasGroup)
	maxTokens := 10000
	if task.PlanCount == 3 {
		maxTokens = 8000
	}
	chatModel, err := agent_builder.BuildChatModel(ctx, visionModel, agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return fmt.Errorf("构建方案模型失败: %w", sanitizeVisionModelError(err, visionModel))
	}
	modelCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	result, err := chatModel.Generate(modelCtx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		{Role: schema.User, MultiContent: []schema.ChatMessagePart{
			{Type: schema.ChatMessagePartTypeText, Text: userPrompt},
			{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: "data:" + reference.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(reference.Content)}},
		}},
	})
	if err != nil {
		return fmt.Errorf("方案扩展模型调用失败: %w", sanitizeVisionModelError(err, visionModel))
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return fmt.Errorf("方案扩展模型返回空结果")
	}
	payloads, err := parsePlansPayload(result.Content, task.PlanCount)
	if err != nil {
		return err
	}
	for index := range payloads {
		normalizeEndorsementZones(payloads[index].TextBlocks, layout)
		payloads[index].TextOverlay = textOverlayFromBlocks(payloads[index].TextBlocks)
		payloads[index].ImagePrompt = compileImagePrompt(*pack, payloads[index], layout)
	}
	analysisRaw, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("序列化方案参考分析失败: %w", err)
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ? AND queue_version = ? AND status = ?", task.ID, task.OrgID, task.QueueVersion, model.TaskStatusPlanning).First(&locked).Error; err != nil {
			return fmt.Errorf("锁定方案扩展任务失败: %w", err)
		}
		// 方案位置有 (task_id, position) 唯一索引；软删仍占唯一键，重新扩展必须物理删除旧方案。
		// 生成素材独立保存在素材库，不随方案行删除。
		if err := tx.Unscoped().Where("task_id = ?", task.ID).Delete(&model.Plan{}).Error; err != nil {
			return fmt.Errorf("清理旧方案失败: %w", err)
		}
		plans := make([]model.Plan, 0, len(payloads))
		for _, payload := range payloads {
			orgID := *task.OrgID
			violations := validatePlanBrief(*pack, payload, payload.ImagePrompt, analysisHasFooter(analysis))
			validationRaw, err := json.Marshal(violations)
			if err != nil {
				return fmt.Errorf("序列化第 %d 个方案校验结果失败: %w", payload.Index, err)
			}
			status := model.PlanStatusDraft
			if hasBlockingViolation(violations) {
				status = model.PlanStatusBlocked
			}
			textBlocksRaw, err := json.Marshal(payload.TextBlocks)
			if err != nil {
				return fmt.Errorf("序列化第 %d 个方案文字块失败: %w", payload.Index, err)
			}
			plans = append(plans, model.Plan{
				OrgID: &orgID, TaskID: task.ID, Position: payload.Index,
				NewFormula: payload.NewFormula, Title: payload.Title, Inherited: payload.Inherited,
				Changed: payload.Changed, TargetsWeakness: payload.TargetsWeakness, SceneDesc: payload.SceneDesc,
				SubjectDesc: payload.SubjectDesc, Atmosphere: payload.Atmosphere, Composition: payload.Composition,
				TextOverlay: payload.TextOverlay, TextBlocks: datatypes.JSON(textBlocksRaw), ImagePrompt: payload.ImagePrompt, Validation: datatypes.JSON(validationRaw),
				PromptEditVersion: 1, Status: status, QueueVersion: 1,
			})
		}
		if err := tx.Create(&plans).Error; err != nil {
			return fmt.Errorf("保存主图方案失败: %w", err)
		}
		now := time.Now()
		if err := tx.Model(&locked).Updates(map[string]any{
			"status": model.TaskStatusPlansReady, "analysis": datatypes.JSON(analysisRaw), "prompt_version": model.PromptVersion, "vision_model_id": visionModel.ID,
			"vision_model_name": visionModel.Name, "error_message": "", "finished_at": &now,
		}).Error; err != nil {
			return fmt.Errorf("完成方案扩展任务失败: %w", err)
		}
		return nil
	})
}

func (s *WorkerService) HandleGenerateTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	plan, parent, done, err := claimPlan(ctx, payload.ID, payload.Version)
	if err != nil || done {
		return err
	}
	select {
	case generationSlots <- struct{}{}:
		defer func() { <-generationSlots }()
	case <-ctx.Done():
		sanitized := errors.New("等待图片生成并发槽超时，尚未调用供应商；请显式重试")
		markPlanFailure(plan.ID, parent.ID, plan.QueueVersion, sanitized)
		return sanitized
	}
	return handleGenerateAttempt(func() error {
		if err := s.generatePlan(ctx, parent, plan); err != nil {
			return errors.New(safeError(err))
		}
		return nil
	}, func(err error) {
		markPlanFailure(plan.ID, parent.ID, plan.QueueVersion, err)
	})
}

func (s *WorkerService) generatePlan(ctx context.Context, task *model.Task, plan *model.Plan) error {
	if err := requireCurrentReferencePlan(task); err != nil {
		return err
	}
	if err := validateTaskAssets(task.ProductAssetID, task.ReferenceAssetID, task.SpokespersonAssetID, task.SpokespersonSignatureAssetID); err != nil {
		return err
	}
	if task.OrgID == nil || task.SourceOrgID == nil {
		return fmt.Errorf("任务组织标识为空")
	}
	imageModel, err := resolveImageModel(ctx)
	if err != nil {
		return fmt.Errorf("读取主图裂变图片模型失败: %w", err)
	}
	if err := validateImageEditModel(imageModel); err != nil {
		return err
	}
	product, err := mediaService.Service.Asset.GetAssetDelivery(ctx, task.ProductAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取产品白底图失败: assetId=%d: %w", task.ProductAssetID, err)
	}
	reference, err := mediaService.Service.Asset.GetAssetDelivery(ctx, task.ReferenceAssetID, *task.OrgID)
	if err != nil {
		return fmt.Errorf("读取参考爆款图失败: assetId=%d: %w", task.ReferenceAssetID, err)
	}
	inputs := []imageInput{
		{Content: product.Content, MIMEType: product.MIMEType, Filename: "product" + extensionForMIME(product.MIMEType), Role: "product"},
		{Content: reference.Content, MIMEType: reference.MIMEType, Filename: "reference" + extensionForMIME(reference.MIMEType), Role: "reference"},
	}
	var analysis AnalysisPayload
	if len(task.Analysis) > 2 {
		if err := json.Unmarshal(task.Analysis, &analysis); err != nil {
			return fmt.Errorf("读取参考格式失败: %w", err)
		}
	}
	template := analysis.Template
	template, err = normalizeReferenceTemplate(template, task.SpokespersonAssetID != nil)
	if err != nil {
		return err
	}
	if template == nil && analysis.Template != nil {
		reason := validateReferenceLayout(analysis.Template)
		if reason == nil {
			reason = fmt.Errorf("参考图代言组合不完整")
		}
		global.GVA_LOG.Warn("生成阶段忽略不可用的参考图代言布局", zap.Error(reason), zap.Uint("taskId", task.ID), zap.Uint("planId", plan.ID))
	}
	if template != nil && (template.Portrait != nil || template.Identity != nil) {
		masked, err := maskReferenceIdentity(reference.Content, reference.MIMEType, template)
		if err != nil {
			return err
		}
		inputs[1] = imageInput{Content: masked, MIMEType: "image/png", Filename: "reference.png", Role: "reference"}
	}
	var preserved *referenceGroup
	if task.SpokespersonAssetID == nil && template.complete() {
		preserved, err = prepareReferenceGroup(reference.Content, reference.MIMEType, template)
		if err != nil {
			return err
		}
	}
	var layers *lockedLayers
	if task.SpokespersonAssetID != nil {
		spokesperson, err := mediaService.Service.Asset.GetAssetDelivery(ctx, *task.SpokespersonAssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取代言人图失败: assetId=%d: %w", *task.SpokespersonAssetID, err)
		}
		signature, err := mediaService.Service.Asset.GetAssetDelivery(ctx, *task.SpokespersonSignatureAssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取代言人签名失败: %w", err)
		}
		layers, err = prepareLockedLayers(spokesperson.Content, spokesperson.MIMEType, signature.Content, signature.MIMEType)
		if err != nil {
			return err
		}
	}
	hasGroup := layers != nil || preserved != nil
	layout := decideEndorsementLayout(template)
	if layers != nil {
		layout = layout.fitSources(layers.portrait, layers.signature)
	}
	visionModel := mmModel.Model{}
	if hasGroup {
		visionModel, err = resolveAnalysisModel(ctx, analysisModelID(task.VisionModelID))
		if err != nil {
			return fmt.Errorf("读取代言组合定位模型失败: %w", err)
		}
	}
	textBlocks := make([]PlanTextBlock, 0)
	if len(plan.TextBlocks) > 0 {
		if err := json.Unmarshal(plan.TextBlocks, &textBlocks); err != nil {
			return fmt.Errorf("读取方案文字块失败: %w", err)
		}
	}
	expected := make([]string, 0, len(textBlocks))
	for _, block := range textBlocks {
		expected = append(expected, block.Content)
	}
	result, err := generateDirectImage(ctx, imageModel, inputs, referencePreamble(hasGroup)+plan.ImagePrompt, hasGroup, visionModel, layout, template, layers, preserved, expected, generateImageEdit, locateAndCompose)
	if err != nil {
		return err
	}
	rawReview, err := json.Marshal(result.Metadata)
	if err != nil {
		return err
	}
	generated, mimeType, lockVersion := result.Content, result.MIMEType, result.LockVersion
	reviewData := datatypes.JSON(rawReview)
	assetID, err := registerGeneratedAsset(generated, mimeType, task.OwnerID, *task.OrgID, *task.SourceOrgID, task.ID, plan.ID)
	if err != nil {
		return err
	}
	if err := persistGeneratedPlan(ctx, task, plan, assetID, imageModel, lockVersion, reviewData); err != nil {
		return err
	}
	orgID := *task.OrgID
	ownerID := task.OwnerID
	imageGenService.DeductImage(&orgID, &ownerID, imageModel.ID, imageModel.Name, 1, fmt.Sprintf("爆款主图裂变 task=%d plan=%d", task.ID, plan.ID))
	return nil
}

// Once paid image bytes are stored, request cancellation must not orphan the asset.
// Bounded finalization survives cancellation, but a stale worker cannot replace a newer plan.
func persistGeneratedPlan(ctx context.Context, task *model.Task, plan *model.Plan, assetID uint, imageModel mmModel.Model, lockVersion string, reviewData datatypes.JSON) error {
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	now := time.Now()
	modelID := imageModel.ID
	if err := global.GVA_DB.WithContext(saveCtx).Transaction(func(tx *gorm.DB) error {
		update := tx.Model(&model.Plan{}).Where("id = ? AND task_id = ? AND org_id = ? AND queue_version = ? AND status = ?", plan.ID, task.ID, task.OrgID, plan.QueueVersion, model.PlanStatusProcessing).Updates(map[string]any{
			"generated_asset_id": assetID, "asset_lock_version": lockVersion, "layout_review": reviewData, "status": model.PlanStatusSucceeded, "model_id": &modelID, "model_name": imageModel.Name, "prompt_dirty": false, "error_message": "", "finished_at": &now,
		})
		if update.Error != nil {
			return fmt.Errorf("保存主图生成结果失败: %w", update.Error)
		}
		if update.RowsAffected != 1 {
			return fmt.Errorf("主图方案状态已变化，未覆盖新结果")
		}
		update = tx.Model(&model.Task{}).Where("id = ? AND org_id = ?", task.ID, task.OrgID).Updates(map[string]any{"image_model_id": &modelID, "image_model_name": imageModel.Name})
		if update.Error != nil {
			return fmt.Errorf("记录任务图片模型失败: %w", update.Error)
		}
		if update.RowsAffected != 1 {
			return fmt.Errorf("所属任务已变化，未关联结果")
		}
		return reconcileTaskStatusInDB(tx, task.ID)
	}); err != nil {
		return err
	}
	return nil
}

func claimTaskStage(ctx context.Context, id uint, version int, expected, processing string) (*model.Task, bool, error) {
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("领取主图裂变任务失败: %w", err)
		}
		if task.QueueVersion != version {
			done = true
			return nil
		}
		if expected == model.TaskStatusPlanning && task.Status == model.TaskStatusPlanning && task.StartedAt != nil {
			done = true
			return nil
		}
		if task.Status != expected {
			if task.Status == model.TaskStatusAnalysisReady || task.Status == model.TaskStatusPlansReady || task.Status == model.TaskStatusCompleted {
				done = true
				return nil
			}
			return fmt.Errorf("主图裂变任务状态不可执行: %s", task.Status)
		}
		now := time.Now()
		updates := map[string]any{"status": processing, "error_message": "", "finished_at": nil}
		if task.StartedAt == nil || expected == model.TaskStatusPlanning {
			updates["started_at"] = &now
		}
		if err := tx.Model(&task).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新主图裂变任务处理状态失败: %w", err)
		}
		task.Status = processing
		return nil
	})
	return &task, done, err
}

func claimPlan(ctx context.Context, id uint, version int) (*model.Plan, *model.Task, bool, error) {
	var plan model.Plan
	var task model.Task
	done := false
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&plan).Error; err != nil {
			return fmt.Errorf("领取主图方案失败: %w", err)
		}
		if plan.QueueVersion != version {
			done = true
			return nil
		}
		if plan.Status == model.PlanStatusSucceeded {
			done = true
			return nil
		}
		if plan.Status != model.PlanStatusQueued {
			return fmt.Errorf("主图方案状态不可执行: %s", plan.Status)
		}
		if err := tx.Where("id = ? AND org_id = ?", plan.TaskID, plan.OrgID).First(&task).Error; err != nil {
			return fmt.Errorf("读取主图方案所属任务失败: %w", err)
		}
		now := time.Now()
		if err := tx.Model(&plan).Updates(map[string]any{"status": model.PlanStatusProcessing, "started_at": &now, "finished_at": nil, "error_message": "", "layout_review": plan.LayoutReview}).Error; err != nil {
			return fmt.Errorf("更新主图方案处理状态失败: %w", err)
		}
		plan.Status = model.PlanStatusProcessing
		return nil
	})
	return &plan, &task, done, err
}

func markTaskStageFailure(_ context.Context, id uint, taskType string, cause error) {
	now := time.Now()
	updates := map[string]any{"status": model.TaskStatusFailed, "error_message": safeError(cause), "finished_at": &now}
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录主图裂变任务失败状态失败", zap.Error(err), zap.Uint("taskId", id))
	}
	notifyFailure("爆款主图裂变任务失败", fmt.Sprintf("taskId=%d error=%s", id, safeError(cause)), fmt.Sprintf("main-image-fission:%s:%d", taskType, id))
}

func sanitizeVisionModelError(err error, value mmModel.Model) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	message = redactKnownSecret(message, value.Provider.ApiKey)
	message = redactKnownSecret(message, value.Provider.ApiSecret)
	return errors.New(safeError(errors.New(message)))
}

func markPlanFailure(planID, taskID uint, version int, cause error) {
	now := time.Now()
	update := global.GVA_DB.Model(&model.Plan{}).Where("id = ? AND task_id = ? AND queue_version = ? AND status = ?", planID, taskID, version, model.PlanStatusProcessing).Updates(map[string]any{
		"status": model.PlanStatusFailed, "error_message": safeError(cause), "finished_at": &now,
	})
	if err := update.Error; err != nil {
		global.GVA_LOG.Error("记录主图方案失败状态失败", zap.Error(err), zap.Uint("planId", planID))
	}
	if update.RowsAffected == 0 {
		return
	}
	if err := reconcileTaskStatus(context.Background(), taskID); err != nil {
		global.GVA_LOG.Error("回写主图任务状态失败", zap.Error(err), zap.Uint("taskId", taskID))
	}
	notifyFailure("爆款主图方案生成失败", fmt.Sprintf("taskId=%d planId=%d error=%s", taskID, planID, safeError(cause)), fmt.Sprintf("main-image-fission:generate:%d", planID))
}

func reconcileTaskStatus(ctx context.Context, taskID uint) error {
	return reconcileTaskStatusInDB(global.GVA_DB.WithContext(ctx), taskID)
}

func reconcileTaskStatusInDB(db *gorm.DB, taskID uint) error {
	var total, succeeded, active int64
	counts := db.Model(&model.Plan{}).Where("task_id = ? AND status <> ?", taskID, model.PlanStatusBlocked)
	if err := counts.Count(&total).Error; err != nil {
		return fmt.Errorf("统计主图方案失败: %w", err)
	}
	if err := counts.Where("status = ?", model.PlanStatusSucceeded).Count(&succeeded).Error; err != nil {
		return fmt.Errorf("统计成功主图方案失败: %w", err)
	}
	if err := db.Model(&model.Plan{}).Where("task_id = ? AND status IN ?", taskID, []string{model.PlanStatusQueued, model.PlanStatusProcessing}).Count(&active).Error; err != nil {
		return fmt.Errorf("统计在途主图方案失败: %w", err)
	}
	status := model.TaskStatusPlansReady
	updates := map[string]any{"status": status}
	if total > 0 && succeeded == total {
		status = model.TaskStatusCompleted
		now := time.Now()
		updates["finished_at"] = &now
	} else if active > 0 {
		status = model.TaskStatusGenerating
		updates["finished_at"] = nil
	}
	updates["status"] = status
	if err := db.Model(&model.Task{}).Where("id = ?", taskID).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新主图任务汇总状态失败: %w", err)
	}
	return nil
}

// fitEndorsementLayoutToSources loads the uploaded portrait and signature so the
// brief and image prompt reserve the width this specific half-body needs. Any
// read/decode failure keeps the default layout and is logged; generation still
// validates the same assets strictly before the paid call.
func fitEndorsementLayoutToSources(ctx context.Context, layout endorsementLayout, task *model.Task) endorsementLayout {
	if task == nil || task.SpokespersonAssetID == nil || task.SpokespersonSignatureAssetID == nil || task.OrgID == nil {
		return layout
	}
	decode := func(id uint, label string) image.Image {
		asset, err := mediaService.Service.Asset.GetAssetDelivery(ctx, id, *task.OrgID)
		if err != nil {
			global.GVA_LOG.Warn("读取"+label+"素材失败，版面按默认比例", zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("assetId", id))
			return nil
		}
		img, err := decodeCompositionImage(asset.Content, asset.MIMEType)
		if err != nil {
			global.GVA_LOG.Warn("解码"+label+"素材失败，版面按默认比例", zap.Error(err), zap.Uint("taskId", task.ID), zap.Uint("assetId", id))
			return nil
		}
		return img
	}
	return layout.fitSources(decode(*task.SpokespersonAssetID, "代言人"), decode(*task.SpokespersonSignatureAssetID, "签名"))
}
