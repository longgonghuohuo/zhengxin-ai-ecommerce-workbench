package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AnalyzerService struct{}

func (s *AnalyzerService) HandleAnalyzeTask(ctx context.Context, task *asynq.Task) error {
	payload, err := decodeAsyncPayload(task)
	if err != nil {
		return err
	}
	mode, diagnosisTask, err := claimAnalysisTask(ctx, payload.ID)
	if err != nil {
		return err
	}
	if mode == "done" {
		return nil
	}
	if mode == "billing" {
		err := chargeAnalysisTask(ctx, diagnosisTask.ID)
		if err != nil && !shouldRetry(ctx) {
			notifyFailure("主图 CTR 诊断积分结算失败", fmt.Sprintf("taskId=%d error=%s", diagnosisTask.ID, safeError(err)), billingDedupKey(diagnosisTask.OrgID))
		}
		return err
	}

	if err := s.analyze(ctx, diagnosisTask); err != nil {
		markAnalysisFailure(ctx, diagnosisTask.ID, err)
		return err
	}
	err = chargeAnalysisTask(ctx, diagnosisTask.ID)
	if err != nil && !shouldRetry(ctx) {
		notifyFailure("主图 CTR 诊断积分结算失败", fmt.Sprintf("taskId=%d error=%s", diagnosisTask.ID, safeError(err)), billingDedupKey(diagnosisTask.OrgID))
	}
	return err
}

// billingDedupKey 结算告警按组织去重:积分不足时同组织的任务会批量失败,
// 按 taskId 去重等于不去重,会形成告警风暴淹掉真实故障。
func billingDedupKey(orgID *uint) string {
	org := uint(0)
	if orgID != nil {
		org = *orgID
	}
	return fmt.Sprintf("main-image-ctr:billing:org:%d", org)
}

func (s *AnalyzerService) analyze(ctx context.Context, task *model.Task) error {
	images := make([]model.TaskImage, 0, task.ImageCount)
	if err := global.GVA_DB.WithContext(ctx).Where("task_id = ?", task.ID).Order("position ASC").Find(&images).Error; err != nil {
		return fmt.Errorf("查询待诊断图片失败: %w", err)
	}
	if len(images) != task.ImageCount {
		return fmt.Errorf("待诊断图片数量不完整: got=%d want=%d", len(images), task.ImageCount)
	}
	visionModel, err := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if err != nil {
		return fmt.Errorf("读取默认视觉模型失败: %w", err)
	}
	maxTokens := 12000
	chatModel, err := agent_builder.BuildChatModel(ctx, visionModel, agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return fmt.Errorf("构建视觉模型失败: %w", err)
	}

	parts := []schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: buildAnalysisPrompt(task)}}
	for _, image := range images {
		delivery, err := mediaService.Service.Asset.GetAssetPreview(image.AssetID, *task.OrgID)
		if err != nil {
			return fmt.Errorf("读取第 %d 张图片失败: %w", image.Position, err)
		}
		dataURI := "data:" + delivery.MIMEType + ";base64," + base64.StdEncoding.EncodeToString(delivery.Content)
		parts = append(parts, schema.ChatMessagePart{
			Type:     schema.ChatMessagePartTypeImageURL,
			ImageURL: &schema.ChatMessageImageURL{URL: dataURI},
		})
	}

	modelCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	result, err := chatModel.Generate(modelCtx, []*schema.Message{
		schema.SystemMessage("你是资深中国电商主图点击潜力诊断专家。只依据图片和用户提供的商品信息判断，不虚构平台真实CTR。必须只返回约定JSON。"),
		{Role: schema.User, MultiContent: parts},
	})
	if err != nil {
		return fmt.Errorf("视觉模型诊断失败: %w", err)
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return fmt.Errorf("视觉模型返回空结果")
	}
	payload, err := parseAnalysisPayload(result.Content)
	if err != nil {
		return err
	}
	normalized, err := NormalizeAnalysis(payload, task.ImageCount)
	if err != nil {
		return err
	}
	if err := validateNormalizedText(normalized.Images); err != nil {
		return err
	}
	return persistAnalysis(ctx, task.ID, visionModel.ID, visionModel.Name, normalized)
}

func claimAnalysisTask(ctx context.Context, id uint) (string, *model.Task, error) {
	var task model.Task
	mode := "done"
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&task).Error; err != nil {
			return fmt.Errorf("领取诊断任务失败: %w", err)
		}
		switch task.Status {
		case model.StatusSucceeded:
			mode = "done"
			return nil
		case model.StatusBillingFailed:
			mode = "billing"
			return nil
		case model.StatusQueued, model.StatusProcessing:
			if task.ModelID != nil {
				mode = "billing"
				return nil
			}
			mode = "analyze"
			now := time.Now()
			return tx.Model(&task).Updates(map[string]any{
				"status": model.StatusProcessing, "started_at": now, "error_message": "",
			}).Error
		default:
			return fmt.Errorf("诊断任务状态不可执行: %s", task.Status)
		}
	})
	return mode, &task, err
}

func persistAnalysis(ctx context.Context, taskID, modelID uint, modelName string, result NormalizedAnalysis) error {
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task model.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", taskID).First(&task).Error; err != nil {
			return fmt.Errorf("锁定诊断任务失败: %w", err)
		}
		if task.Status != model.StatusProcessing {
			return fmt.Errorf("诊断任务状态已变化: %s", task.Status)
		}
		for _, image := range result.Images {
			raw, err := json.Marshal(image)
			if err != nil {
				return fmt.Errorf("序列化第 %d 张诊断结果失败: %w", image.Position, err)
			}
			updates := map[string]any{
				"role": image.Role, "confidence": image.Confidence, "score": image.Score, "grade": image.Grade,
				"primary_advice": trimText(image.PrimaryAdvice, 1000), "recognition_score": image.RecognitionScore,
				"selling_point_score": image.SellingPointScore, "platform_fit_score": image.PlatformFitScore,
				"professional_score": image.ProfessionalScore, "click_motivation_score": image.ClickMotivationScore,
				"visual_appeal_score": image.VisualAppealScore, "strengths": jsonValue(image.Strengths, "[]"),
				"suggestions": jsonValue(image.Suggestions, "[]"), "generation_prompt": trimText(image.GenerationPrompt, 6000),
				"raw_result": raw,
			}
			res := tx.Model(&model.TaskImage{}).Where("task_id = ? AND position = ?", task.ID, image.Position).Updates(updates)
			if res.Error != nil {
				return fmt.Errorf("保存第 %d 张诊断结果失败: %w", image.Position, res.Error)
			}
			if res.RowsAffected != 1 {
				return fmt.Errorf("保存第 %d 张诊断结果失败: 更新行数为 %d", image.Position, res.RowsAffected)
			}
		}
		modelIDCopy := modelID
		return tx.Model(&task).Updates(map[string]any{
			"confidence": result.Confidence, "highest_score": result.HighestScore,
			"recommended_position": result.RecommendedPosition, "model_id": &modelIDCopy,
			"model_name": modelName, "billing_status": model.BillingPending, "error_message": "",
		}).Error
	})
}

func markAnalysisFailure(ctx context.Context, taskID uint, cause error) {
	status := model.StatusFailed
	// 重入队(queued)语义上未结束,finished_at 置空;只有终态 failed 才记结束时间
	var finishedAt *time.Time
	if shouldRetry(ctx) {
		status = model.StatusQueued
	} else {
		now := time.Now()
		finishedAt = &now
	}
	message := safeError(cause)
	if err := global.GVA_DB.Model(&model.Task{}).Where("id = ?", taskID).
		Updates(map[string]any{"status": status, "error_message": message, "finished_at": finishedAt}).Error; err != nil {
		global.GVA_LOG.Error("记录诊断失败状态失败", zap.Error(err), zap.Uint("taskId", taskID))
	}
	if status == model.StatusFailed {
		notifyFailure("主图 CTR 诊断失败", fmt.Sprintf("taskId=%d error=%s", taskID, message), fmt.Sprintf("main-image-ctr:analyze:%d", taskID))
	}
}

func parseAnalysisPayload(content string) (AnalysisPayload, error) {
	trimmed := trimAnalysisEnvelope(content)
	candidate, remainder, err := extractAnalysisObject(trimmed)
	if err != nil {
		return AnalysisPayload{}, fmt.Errorf("解析视觉模型结构化结果失败: %w", err)
	}
	if containsCompleteJSONObject(remainder) {
		return AnalysisPayload{}, fmt.Errorf("解析视觉模型结构化结果失败: 返回了多个 JSON 对象")
	}

	decoder := json.NewDecoder(strings.NewReader(candidate))
	decoder.DisallowUnknownFields()
	var payload AnalysisPayload
	if err := decoder.Decode(&payload); err != nil {
		return payload, fmt.Errorf("解析视觉模型结构化结果失败: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return payload, fmt.Errorf("解析视觉模型结构化结果失败: 返回了多个 JSON 对象")
		}
		return payload, fmt.Errorf("解析视觉模型结构化结果失败: JSON 末尾存在额外内容: %w", err)
	}
	return payload, nil
}

func trimAnalysisEnvelope(content string) string {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "```json") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
	} else {
		trimmed = strings.TrimPrefix(trimmed, "```")
	}
	trimmed = strings.TrimSpace(trimmed)
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

func extractAnalysisObject(content string) (string, string, error) {
	start := strings.IndexByte(content, '{')
	if start < 0 {
		return "", "", fmt.Errorf("未找到 JSON 对象")
	}

	stack := make([]byte, 0, 4)
	inString := false
	escaped := false
	recovered := ""
	recoveredRemainder := ""
	for i := start; i < len(content); i++ {
		char := content[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
				continue
			}
			if char == '"' {
				inString = false
			}
			continue
		}

		switch char {
		case '"':
			inString = true
		case '{', '[':
			stack = append(stack, char)
		case '}', ']':
			if len(stack) == 0 || !matchingJSONDelimiter(stack[len(stack)-1], char) {
				return "", "", fmt.Errorf("JSON 括号不匹配")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return content[start : i+1], content[i+1:], nil
			}
			if char == ']' && len(stack) == 1 && stack[0] == '{' {
				remainder := strings.TrimSpace(content[i+1:])
				if remainder == "" || (!strings.HasPrefix(remainder, ",") && !strings.HasPrefix(remainder, "}")) {
					candidate := content[start:i+1] + "}"
					if json.Valid([]byte(candidate)) {
						recovered = candidate
						recoveredRemainder = content[i+1:]
					}
				}
			}
		}
	}
	if recovered != "" {
		return recovered, recoveredRemainder, nil
	}

	var raw any
	if err := json.Unmarshal([]byte(content[start:]), &raw); err != nil {
		return "", "", err
	}
	return "", "", fmt.Errorf("JSON 对象不完整")
}

func matchingJSONDelimiter(open, close byte) bool {
	return open == '{' && close == '}' || open == '[' && close == ']'
}

func containsCompleteJSONObject(content string) bool {
	for offset := 0; offset < len(content); {
		index := strings.IndexByte(content[offset:], '{')
		if index < 0 {
			return false
		}
		start := offset + index
		candidate, _, err := extractAnalysisObject(content[start:])
		if err == nil && json.Valid([]byte(candidate)) {
			return true
		}
		offset = start + 1
	}
	return false
}

func validateNormalizedText(images []AnalysisImage) error {
	for _, image := range images {
		if strings.TrimSpace(image.PrimaryAdvice) == "" || strings.TrimSpace(image.GenerationPrompt) == "" {
			return fmt.Errorf("第 %d 张图片缺少首要建议或生图 prompt", image.Position)
		}
		if len(image.Strengths) < 1 || len(image.Suggestions) != 3 {
			return fmt.Errorf("第 %d 张图片优势或三条建议不完整", image.Position)
		}
	}
	return nil
}

func buildAnalysisPrompt(task *model.Task) string {
	return fmt.Sprintf(`请按附件顺序诊断 %d 张电商主图的点击潜力。第一个附件是 position=1，依次递增。
商品：%s
类目：%s
平台：%s
价格：%s
目标人群：%s
核心卖点：%s
使用场景：%s
投放位置：%s
目标：提升点击率

只返回一个 JSON 对象，不要 Markdown，不要解释，结构必须严格如下：
{"confidence":"high|medium|low","images":[{"position":1,"confidence":"high|medium|low","score":0,"primaryAdvice":"一条最优先改图建议","recognitionScore":0,"sellingPointScore":0,"platformFitScore":0,"professionalScore":0,"clickMotivationScore":0,"visualAppealScore":0,"strengths":["具体优势"],"suggestions":["建议1","建议2","建议3"],"generationPrompt":"保留商品真实性、可直接执行的中文图生图提示词"}]}
要求：images 数量必须是 %d；position 完整且不重复；所有分数为 0-100 整数；建议必须具体且恰好三条；不要返回 role、grade 或任何额外字段。`,
		task.ImageCount, task.ProductName, task.ProductCategory, task.Platform, task.ProductPrice,
		task.TargetAudience, task.SellingPoints, task.UsageScene, task.Placement, task.ImageCount)
}

func trimText(value string, max int) string {
	// 上游响应体可能不是合法 UTF-8(二进制/GBK),先洗一遍再截断,否则 PG 拒写
	value = strings.TrimSpace(strings.ToValidUTF8(value, "�"))
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func notifyFailure(title, content, key string) {
	go func() {
		if _, err := notify.Send(notify.SendInput{
			Title: title, Content: content, Level: notify.LevelError,
			DedupKey: key, DedupWindowSec: 600,
		}); err != nil {
			global.GVA_LOG.Error("发送 main_image_ctr 告警失败", zap.Error(err), zap.String("dedupKey", key))
		}
	}()
}
