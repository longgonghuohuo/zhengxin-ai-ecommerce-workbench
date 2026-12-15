package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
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

type referenceSpec struct {
	Position     int
	Width        int
	Height       int
	OutputWidth  int
	OutputHeight int
	AspectRatio  string
	Orientation  string
}

func (s *TaskService) HandlePlanTask(ctx context.Context, asyncTask *asynq.Task) error {
	payload, err := decodeAsyncPayload(asyncTask)
	if err != nil {
		return err
	}
	mode, task, err := claimPlanTask(ctx, payload.ID, payload.Version)
	if err != nil {
		return err
	}
	if mode == "done" {
		return nil
	}
	if mode == "plan" {
		if err := s.executePlan(ctx, task); err != nil {
			markPlanFailure(task.ID, mode, err)
			return err
		}
	}
	if err := dispatchResultTasks(ctx, task.ID, *task.OrgID); err != nil {
		markPlanFailure(task.ID, "dispatch", err)
		return err
	}
	return nil
}

func validatePlanningModel(ctx context.Context, visionModel mmModel.Model) error {
	if strings.TrimSpace(visionModel.Name) == "" {
		return fmt.Errorf("默认视觉模型名称为空")
	}
	maxTokens := 8000
	if _, err := agent_builder.BuildChatModel(ctx, visionModel, agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff); err != nil {
		return fmt.Errorf("默认视觉模型不可用: %w", err)
	}
	return nil
}

func claimPlanTask(ctx context.Context, id uint, version int) (string, *model.Task, error) {
	var task model.Task
	mode := "done"
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("领取主图规划任务失败: %w", err)
		}
		if task.QueueVersion != version {
			mode = "done"
			return nil
		}
		switch task.Status {
		case model.TaskStatusPlanning:
			if task.StartedAt != nil {
				mode = "done"
				return nil
			}
			fallthrough
		case model.TaskStatusQueued:
			mode = "plan"
			now := time.Now()
			updates := map[string]any{"status": model.TaskStatusPlanning, "error_message": "", "finished_at": nil}
			if task.StartedAt == nil {
				updates["started_at"] = &now
				task.StartedAt = &now
			}
			if err := tx.Model(&task).Updates(updates).Error; err != nil {
				return fmt.Errorf("更新主图规划状态失败: %w", err)
			}
			task.Status = model.TaskStatusPlanning
			return nil
		case model.TaskStatusGenerating:
			if !hasCompletePlan(task.Plan) {
				return fmt.Errorf("任务处于生成状态但缺少完整视觉规划")
			}
			mode = "dispatch"
			return nil
		case model.TaskStatusSucceeded, model.TaskStatusPartialSucceeded:
			mode = "done"
			return nil
		default:
			return fmt.Errorf("主图规划任务状态不可执行: %s", task.Status)
		}
	})
	return mode, &task, err
}

func (s *TaskService) executePlan(ctx context.Context, task *model.Task) error {
	if task == nil || task.OrgID == nil {
		return fmt.Errorf("主图规划任务或组织标识无效")
	}
	if _, err := orgService.RequirePositiveAIBalance(ctx, *task.OrgID); err != nil {
		return fmt.Errorf("企业 AI 余额校验失败: %w", err)
	}
	relations := make([]model.TaskAsset, 0, task.ProductCount+task.ReferenceCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("role ASC, position ASC").Find(&relations).Error; err != nil {
		return fmt.Errorf("查询规划素材失败: %w", err)
	}
	products := make([]model.TaskAsset, 0, task.ProductCount)
	references := make([]model.TaskAsset, 0, task.ReferenceCount)
	for _, relation := range relations {
		switch relation.Role {
		case model.AssetRoleProduct:
			products = append(products, relation)
		case model.AssetRoleReference:
			references = append(references, relation)
		}
	}
	sort.Slice(products, func(i, j int) bool { return products[i].Position < products[j].Position })
	sort.Slice(references, func(i, j int) bool { return references[i].Position < references[j].Position })
	if len(products) != task.ProductCount || len(references) != task.ReferenceCount {
		return fmt.Errorf("规划素材数量不完整: products=%d/%d references=%d/%d", len(products), task.ProductCount, len(references), task.ReferenceCount)
	}
	referenceSpecs, err := loadReferenceSpecs(references, *task.OrgID)
	if err != nil {
		return err
	}

	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		return fmt.Errorf("读取默认视觉模型失败: %w", err)
	}
	maxTokens := 8000
	chatModel, err := agent_builder.BuildChatModel(ctx, visionModel, agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return fmt.Errorf("构建视觉规划模型失败: %w", err)
	}
	parts := []schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: buildPlanningPrompt(task, referenceSpecs...)}}
	for _, relation := range products {
		parts = append(parts, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeText, Text: fmt.Sprintf("以下是产品图 #%d，只能从这些图片识别真实商品：", relation.Position)})
		part, err := planningImagePart(relation.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取产品图 #%d 失败: %w", relation.Position, err)
		}
		parts = append(parts, part)
	}
	for index, relation := range references {
		spec := referenceSpecs[index]
		parts = append(parts, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeText, Text: fmt.Sprintf(
			"以下是参考主图 #%d，原始尺寸 %dx%d、比例 %s、方向 %s。逐项拆解它的销售意图、镜头、主体占位、构图骨架、文字区域与卖点层级：",
			relation.Position, spec.Width, spec.Height, spec.AspectRatio, spec.Orientation)})
		part, err := planningImagePart(relation.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取参考主图 #%d 失败: %w", relation.Position, err)
		}
		parts = append(parts, part)
	}
	modelCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	message, err := chatModel.Generate(modelCtx, []*schema.Message{
		schema.SystemMessage("你是资深中国电商主图视觉导演。先识别商品事实，再逐张拆解参考套图的销售任务与视觉蓝图。不得用通用场景模板替代参考图逻辑，不得虚构价格、参数、功效或促销。只返回一个符合约定结构的 JSON 对象。"),
		{Role: schema.User, MultiContent: parts},
	})
	if err != nil {
		return fmt.Errorf("视觉规划模型调用失败: %w", err)
	}
	if message == nil || strings.TrimSpace(message.Content) == "" {
		return fmt.Errorf("视觉规划模型返回空结果")
	}
	plan, err := parseVisualPlan(message.Content, len(references))
	if err != nil {
		return err
	}
	if err := validateVisualPlanEvidence(task, plan); err != nil {
		return err
	}
	plan, err = applyReferenceSpecs(plan, referenceSpecs)
	if err != nil {
		return err
	}
	return persistVisualPlan(ctx, task.ID, visionModel, references, plan)
}

func loadReferenceSpecs(references []model.TaskAsset, orgID uint) ([]referenceSpec, error) {
	specs := make([]referenceSpec, 0, len(references))
	for _, relation := range references {
		asset, err := mediaService.Service.Asset.FindAsset(relation.AssetID, orgID)
		if err != nil {
			return nil, fmt.Errorf("读取参考图元数据失败: position=%d assetId=%d: %w", relation.Position, relation.AssetID, err)
		}
		outputWidth, outputHeight, err := outputSizeForReference(asset.Width, asset.Height)
		if err != nil {
			return nil, fmt.Errorf("参考图 #%d 无法保持原始比例: %w", relation.Position, err)
		}
		specs = append(specs, referenceSpec{
			Position: relation.Position,
			Width:    asset.Width, Height: asset.Height, OutputWidth: outputWidth, OutputHeight: outputHeight,
			AspectRatio: aspectRatioLabel(asset.Width, asset.Height), Orientation: imageOrientation(asset.Width, asset.Height),
		})
	}
	return specs, nil
}

func planningImagePart(assetID, orgID uint) (schema.ChatMessagePart, error) {
	delivery, err := mediaService.Service.Asset.GetAssetPreview(assetID, orgID)
	if err != nil {
		return schema.ChatMessagePart{}, err
	}
	dataURI := "data:" + delivery.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(delivery.Content)
	return schema.ChatMessagePart{
		Type:     schema.ChatMessagePartTypeImageURL,
		ImageURL: &schema.ChatMessageImageURL{URL: dataURI},
	}, nil
}

func persistVisualPlan(ctx context.Context, taskID uint, visionModel mmModel.Model, references []model.TaskAsset, plan model.VisualPlan) error {
	raw, err := json.Marshal(plan)
	if err != nil {
		return fmt.Errorf("序列化视觉规划失败: %w", err)
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", taskID).First(&task).Error; err != nil {
			return fmt.Errorf("锁定主图规划任务失败: %w", err)
		}
		if task.Status != model.TaskStatusPlanning {
			return fmt.Errorf("主图规划任务状态已变化: %s", task.Status)
		}
		for _, slot := range plan.Slots {
			referenceID := references[slot.ReferencePosition-1].AssetID
			prompt := buildGenerationPrompt(task, slot)
			summary := trimText(fmt.Sprintf("销售任务：%s；镜头：%s / %s；主体：%s / %s；构图：%s；卖点：%s（%s）；文字区：%s",
				slot.SalesIntent, slot.ShotType, slot.CameraAngle, slot.SubjectPlacement, slot.SubjectScale,
				slot.Composition, slot.SellingPoint, slot.SellingPointEvidence, slot.TextLayout), 1000)
			updated := tx.Model(&model.Result{}).Where("task_id = ? AND slot = ?", task.ID, slot.Slot).Updates(map[string]any{
				"reference_asset_id": referenceID, "visual_role": trimText(slot.VisualRole, 128),
				"reference_width": slot.ReferenceWidth, "reference_height": slot.ReferenceHeight,
				"output_width": slot.OutputWidth, "output_height": slot.OutputHeight,
				"output_aspect_ratio": slot.ReferenceAspectRatio,
				"plan_summary":        summary, "prompt": prompt, "status": model.ResultStatusQueued,
				"error_message": "", "started_at": nil, "finished_at": nil,
			})
			if updated.Error != nil {
				return fmt.Errorf("保存第 %d 个视觉方案失败: %w", slot.Slot, updated.Error)
			}
			if updated.RowsAffected != 1 {
				return fmt.Errorf("保存第 %d 个视觉方案失败: 更新行数为 %d", slot.Slot, updated.RowsAffected)
			}
		}
		visionID := visionModel.ID
		updated := tx.Model(&task).Updates(map[string]any{
			"status": model.TaskStatusGenerating, "plan": datatypes.JSON(raw), "plan_version": model.PlanVersion,
			"vision_model_id": &visionID, "vision_model_name": modelDisplayName(visionModel), "error_message": "",
		})
		if updated.Error != nil {
			return fmt.Errorf("保存主图视觉规划失败: %w", updated.Error)
		}
		return nil
	})
}

func dispatchResultTasks(ctx context.Context, taskID, orgID uint) error {
	results := make([]model.Result, 0, model.OutputCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ? AND status = ?", taskID, model.ResultStatusQueued).Order("slot ASC").Find(&results).Error; err != nil {
		return fmt.Errorf("查询待生成结果失败: %w", err)
	}
	for index := range results {
		if err := enqueueResultTask(&results[index], orgID); err != nil {
			return fmt.Errorf("提交第 %d 张生成任务失败: %w", results[index].Slot, err)
		}
	}
	return nil
}

func parseVisualPlan(content string, referenceCount int) (model.VisualPlan, error) {
	if referenceCount < 1 || referenceCount > model.MaxReferenceImages {
		return model.VisualPlan{}, fmt.Errorf("参考图数量无效: %d", referenceCount)
	}
	candidate, err := extractJSONObject(strings.TrimSpace(content))
	if err != nil {
		return model.VisualPlan{}, fmt.Errorf("解析视觉规划失败: %w", err)
	}
	decoder := json.NewDecoder(strings.NewReader(candidate))
	decoder.DisallowUnknownFields()
	var plan model.VisualPlan
	if err := decoder.Decode(&plan); err != nil {
		return plan, fmt.Errorf("解析视觉规划 JSON 失败: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return plan, fmt.Errorf("视觉规划 JSON 存在额外内容")
	}
	if strings.TrimSpace(plan.Summary) == "" || strings.TrimSpace(plan.SetStrategy) == "" || len(plan.ProductFacts) == 0 || len(plan.Slots) != model.OutputCount {
		return plan, fmt.Errorf("视觉规划必须包含摘要、套图策略、商品事实和 %d 个槽位", model.OutputCount)
	}
	sort.Slice(plan.Slots, func(i, j int) bool { return plan.Slots[i].Slot < plan.Slots[j].Slot })
	for index := range plan.Slots {
		slot := &plan.Slots[index]
		expectedSlot := index + 1
		if slot.Slot != expectedSlot {
			return plan, fmt.Errorf("视觉规划槽位不完整或重复: got=%d want=%d", slot.Slot, expectedSlot)
		}
		if slot.ReferencePosition < 1 || slot.ReferencePosition > referenceCount {
			return plan, fmt.Errorf("第 %d 个槽位参考图位置无效: %d", slot.Slot, slot.ReferencePosition)
		}
		if slot.Slot <= referenceCount && slot.ReferencePosition != slot.Slot {
			return plan, fmt.Errorf("第 %d 个槽位必须一对一绑定参考图 #%d", slot.Slot, slot.Slot)
		}
		for field, value := range map[string]string{
			"visualRole": slot.VisualRole, "salesIntent": slot.SalesIntent, "derivationReason": slot.DerivationReason,
			"shotType": slot.ShotType, "cameraAngle": slot.CameraAngle, "subjectPlacement": slot.SubjectPlacement,
			"subjectScale": slot.SubjectScale, "composition": slot.Composition, "scene": slot.Scene,
			"lighting": slot.Lighting, "colorPalette": slot.ColorPalette, "sellingPoint": slot.SellingPoint,
			"sellingPointEvidence": slot.SellingPointEvidence, "textLayout": slot.TextLayout,
			"generationPrompt": slot.GenerationPrompt,
		} {
			if strings.TrimSpace(value) == "" {
				return plan, fmt.Errorf("第 %d 个槽位缺少 %s", slot.Slot, field)
			}
		}
		if len(slot.MandatoryElements) == 0 || len(slot.ForbiddenElements) == 0 {
			return plan, fmt.Errorf("第 %d 个槽位必须列出必保留元素和禁止元素", slot.Slot)
		}
	}
	return plan, nil
}

func applyReferenceSpecs(plan model.VisualPlan, references []referenceSpec) (model.VisualPlan, error) {
	if len(references) == 0 {
		return plan, fmt.Errorf("参考图元数据不能为空")
	}
	for index := range plan.Slots {
		slot := &plan.Slots[index]
		if slot.ReferencePosition < 1 || slot.ReferencePosition > len(references) {
			return plan, fmt.Errorf("第 %d 个槽位参考图位置无效: %d", slot.Slot, slot.ReferencePosition)
		}
		spec := references[slot.ReferencePosition-1]
		slot.ReferenceWidth = spec.Width
		slot.ReferenceHeight = spec.Height
		slot.ReferenceAspectRatio = spec.AspectRatio
		slot.ReferenceOrientation = spec.Orientation
		slot.OutputWidth = spec.OutputWidth
		slot.OutputHeight = spec.OutputHeight
	}
	return plan, nil
}

func validateVisualPlanEvidence(task *model.Task, plan model.VisualPlan) error {
	if task == nil {
		return fmt.Errorf("主图规划任务不能为空")
	}
	productDescription := strings.TrimSpace(task.ProductDescription)
	for index, fact := range plan.ProductFacts {
		if err := validateEvidenceSource(fact, productDescription); err != nil {
			return fmt.Errorf("第 %d 条商品事实证据无效: %w", index+1, err)
		}
	}
	unsupportedCommercialClaims := []string{"价格", "活动价", "到手价", "折扣", "销量", "排名", "包邮", "今日买", "明日到", "物流时效"}
	for _, slot := range plan.Slots {
		if err := validateEvidenceSource(slot.SellingPointEvidence, productDescription); err != nil {
			return fmt.Errorf("第 %d 个槽位卖点证据无效: %w", slot.Slot, err)
		}
		for _, claim := range unsupportedCommercialClaims {
			if strings.Contains(slot.SellingPoint, claim) && !strings.Contains(productDescription, claim) {
				return fmt.Errorf("第 %d 个槽位包含用户未提供的商业宣称: %s", slot.Slot, claim)
			}
		}
	}
	return nil
}

func validateEvidenceSource(value, productDescription string) error {
	value = strings.TrimSpace(value)
	switch {
	case strings.HasPrefix(value, "产品图可见："):
		return nil
	case strings.HasPrefix(value, "用户提供："):
		if productDescription == "" {
			return fmt.Errorf("商品真实信息为空，不能使用“用户提供”证据")
		}
		return nil
	default:
		return fmt.Errorf("证据必须以“产品图可见：”或“用户提供：”开头")
	}
}

func extractJSONObject(content string) (string, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(content), "```"))
	start := strings.IndexByte(content, '{')
	if start < 0 {
		return "", fmt.Errorf("未找到 JSON 对象")
	}
	depth := 0
	inString := false
	escaped := false
	for index := start; index < len(content); index++ {
		char := content[index]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		switch char {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return content[start : index+1], nil
			}
		}
	}
	return "", fmt.Errorf("JSON 对象不完整")
}

func buildPlanningPrompt(task *model.Task, references ...referenceSpec) string {
	metadata := make([]string, 0, len(references))
	for _, reference := range references {
		metadata = append(metadata, fmt.Sprintf("- 参考图 #%d：%dx%d，比例 %s，方向 %s；目标输出 %dx%d",
			reference.Position, reference.Width, reference.Height, reference.AspectRatio, reference.Orientation,
			reference.OutputWidth, reference.OutputHeight))
	}
	if len(metadata) == 0 {
		metadata = append(metadata, "- 参考图宽高由系统按图片元数据补齐")
	}
	return fmt.Sprintf(`请先识别 %d 张产品图中的可验证商品事实，再逐张拆解 %d 张参考主图，并规划固定 5 张电商主图。重点不是生成五种通用场景，而是复刻参考套图每一张的销售意图和视觉方法。
商品真实信息：%s
补充视觉要求：%s
参考图元数据：
%s

严格规则：
1. 先输出 productFacts。每条事实只能来自产品图可见内容或“商品真实信息”，必须以“产品图可见：”或“用户提供：”开头，不得从参考图借用商品属性。
2. 把参考图视为一套连续销售页面，先总结 setStrategy，再逐张识别其销售意图、拍摄角度、镜头景别、主体占位、构图骨架、场景、光影、色彩、道具、文字区域、价格 / 卖点锚点和信息层级。
3. 前 %d 个槽位与参考图 #1-#%d 严格一对一。若参考图少于 5 张，剩余槽位可选择最适合延展的参考图，但必须在 derivationReason 说明它如何补齐整套销售逻辑；不得机械循环。
4. 每个槽位继承所绑定参考图的原始比例和方向。referencePosition 决定画布、镜头、构图和版式，不得改成统一方图或统一竖图。
5. 每个卖点必须提供“卖点证据” sellingPointEvidence，格式为“产品图可见：...”或“用户提供：...”。没有证据时只能写“商品外观呈现”，不得生成价格、折扣、销量、排名、功效、材质成分或参数。
6. 参考图中的其他商品、品牌 Logo、人物身份和无依据文字不能复制。可以复刻其主体区域、视觉锚点、文字块位置和层级；缺少真实文案时保留干净文字区。
7. visualRole 必须从对应参考图的真实销售任务概括，禁止套用预设五类角色。mandatoryElements 列出必须复刻的视觉骨架，forbiddenElements 列出本槽位不得出现的内容。

只返回一个 JSON 对象，不要 Markdown，不要解释，不要额外字段：
{"summary":"整套参考图的共性视觉结论","setStrategy":"五张图按顺序完成什么销售任务","productFacts":["产品图可见或用户提供的事实"],"slots":[{"slot":1,"referencePosition":1,"visualRole":"从参考图概括的视觉角色","salesIntent":"本张承担的销售任务","derivationReason":"为何绑定该参考图","shotType":"镜头景别","cameraAngle":"拍摄角度","subjectPlacement":"主体位置","subjectScale":"主体占画面比例","composition":"构图骨架与视觉动线","scene":"场景与道具关系","lighting":"光影","colorPalette":"主辅色与对比","sellingPoint":"本张承载的真实卖点","sellingPointEvidence":"产品图可见：... / 用户提供：...","textLayout":"标题、副标题、标签、价格或留白区的位置与层级；无依据内容标记为空白占位","mandatoryElements":["必须复刻的视觉结构"],"forbiddenElements":["不得出现的参考商品或虚假内容"],"generationPrompt":"本槽位针对图片编辑模型的具体视觉执行指令"}]}
slots 必须恰好 5 项，slot 为 1-5 且不重复。`, task.ProductCount, task.ReferenceCount,
		fallbackText(task.ProductDescription, "未补充，仅依据产品图可见信息"),
		fallbackText(task.StyleInstruction, "无"), strings.Join(metadata, "\n"), task.ReferenceCount, task.ReferenceCount)
}

func buildGenerationPrompt(task model.Task, slot model.VisualPlanSlot) string {
	return trimText(fmt.Sprintf(`你是资深电商主图视觉执行导演。输入图片中，前 %d 张是同一商品的产品图，最后 1 张是参考主图 #%d。

核心任务：在保持商品真实一致的前提下，复刻参考主图的销售逻辑和视觉蓝图。锁定参考图的画布比例、镜头景别、拍摄角度、主体区域与占比、构图骨架、视觉动线、场景关系、文字块位置和信息层级；只把参考商品替换为产品图中的真实商品。

画布锁定：参考图原始 %dx%d，比例 %s（%s）；目标输出 %dx%d。禁止擅自改成方图、竖图或横图，禁止裁切改变构图关系。
销售任务：%s
视觉角色：%s
绑定理由：%s
镜头景别：%s
拍摄角度：%s
主体位置：%s
主体占比：%s
构图骨架：%s
场景与道具：%s
光影：%s
色彩：%s
真实卖点：%s
卖点证据：%s
文字与信息层级：%s
必须保留：%s
禁止出现：%s
本槽位执行指令：%s
用户提供的商品信息：%s
补充要求：%s

真实性红线：保持产品图中的品类、外形、结构、材质观感、主色、接口、部件和关键细节。不得复制参考图中的其他商品、品牌 Logo、人物身份；不得虚构价格、折扣、销量、排名、功效、参数或材质。只有卖点证据中明确存在的文案才能进入画面；证据不足时复刻文字区域和视觉锚点，但保持为空白或使用无参数的商品外观描述。输出单张高质感电商主图，主体完整、边缘干净。`,
		task.ProductCount, slot.ReferencePosition,
		slot.ReferenceWidth, slot.ReferenceHeight, slot.ReferenceAspectRatio, slot.ReferenceOrientation,
		slot.OutputWidth, slot.OutputHeight, slot.SalesIntent, slot.VisualRole, slot.DerivationReason,
		slot.ShotType, slot.CameraAngle, slot.SubjectPlacement, slot.SubjectScale, slot.Composition, slot.Scene,
		slot.Lighting, slot.ColorPalette, slot.SellingPoint, slot.SellingPointEvidence, slot.TextLayout,
		fallbackText(strings.Join(slot.MandatoryElements, "；"), "参考图的比例、构图和信息层级"),
		fallbackText(strings.Join(slot.ForbiddenElements, "；"), "参考商品、品牌和无依据内容"), slot.GenerationPrompt,
		fallbackText(task.ProductDescription, "仅依据产品图"), fallbackText(task.StyleInstruction, "无")), 7000)
}

func fallbackText(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func markPlanFailure(taskID uint, mode string, cause error) {
	status := model.TaskStatusFailed
	updates := map[string]any{"status": status, "error_message": safeError(cause)}
	if status == model.TaskStatusFailed {
		now := time.Now()
		updates["finished_at"] = &now
	}
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ?", taskID).Updates(updates).Error; err != nil {
		global.GVA_LOG.Error("记录主图规划失败状态失败", zap.Error(err), zap.Uint("taskId", taskID), zap.String("mode", mode))
	}
	if status == model.TaskStatusFailed {
		if err := global.GVA_DB.Model(&model.Result{}).Where("task_id = ? AND status = ?", taskID, model.ResultStatusQueued).
			Updates(map[string]any{"status": model.ResultStatusFailed, "error_message": safeError(cause), "finished_at": time.Now()}).Error; err != nil {
			global.GVA_LOG.Error("记录主图结果失败状态失败", zap.Error(err), zap.Uint("taskId", taskID))
		}
		notifyFailure("主图视觉规划失败", fmt.Sprintf("taskId=%d mode=%s error=%s", taskID, mode, safeError(cause)), fmt.Sprintf("main-image-replicator:plan:%d", taskID))
	}
}
