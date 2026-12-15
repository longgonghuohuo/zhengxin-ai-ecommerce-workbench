package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	modelmanager "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var llmCapabilities = map[string]bool{
	"job_definition":       true,
	"resume_screening":     true,
	"interview_assessment": true,
}

func (s *RecruitmentService) ListAIModels(ctx context.Context, capability string) ([]pluginresponse.AIModelOption, error) {
	capability = strings.TrimSpace(capability)
	modelType := "llm"
	if capability == "recording_transcription" {
		modelType = "asr"
	} else if !llmCapabilities[capability] {
		return nil, fmt.Errorf("%w: AI 能力场景无效", ErrInvalid)
	}
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("模型数据库未初始化")
	}
	models := make([]modelmanager.Model, 0)
	if err := global.GVA_DB.WithContext(ctx).
		Preload("Provider").
		Where("model_type = ? AND status = ?", modelType, true).
		Order("display_name ASC, name ASC").
		Find(&models).Error; err != nil {
		return nil, fmt.Errorf("读取可用 AI 模型失败: %w", err)
	}
	options := make([]pluginresponse.AIModelOption, 0, len(models))
	for _, item := range models {
		if item.Provider.Status == nil || !*item.Provider.Status || strings.TrimSpace(item.Provider.ApiKey) == "" || strings.TrimSpace(item.Provider.BaseUrl) == "" {
			continue
		}
		options = append(options, pluginresponse.AIModelOption{
			ModelID: item.ID, Name: item.Name, DisplayName: item.DisplayName,
			ProviderName: item.Provider.Name, ModelType: item.ModelType,
			InputPrice: item.InputPrice, OutputPrice: item.OutputPrice, HourPrice: item.HourPrice,
			Recommended: recommendedRecruitmentModel(modelType, item.Name),
		})
	}
	return options, nil
}

func recommendedRecruitmentModel(modelType, modelName string) bool {
	return (modelType == "llm" && modelName == "qwen3.7-plus") ||
		(modelType == "asr" && modelName == "qwen-audio-3.0-asr-flash-filetrans")
}

const clarificationPrefillOutputContract = `

【固定输出合同，不受可编辑提示词覆盖】
clarification 内的 hiringReason、ninetyDayOutcome、keyScenario、mustHave 等六个澄清字段必须是 JSON 字符串；即使有多个要点，也要用中文分号合并成一个字符串。uncertainties 必须是 JSON 字符串数组。不要输出 null、对象或额外字段。`

type clarificationText string

func (value *clarificationText) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*value = clarificationText(strings.TrimSpace(single))
		return nil
	}
	var items []string
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("澄清字段必须是字符串或字符串数组")
	}
	cleaned := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			cleaned = append(cleaned, item)
		}
	}
	*value = clarificationText(strings.Join(cleaned, "；"))
	return nil
}

type clarificationUncertainties []string

func (value *clarificationUncertainties) UnmarshalJSON(data []byte) error {
	var items []string
	if err := json.Unmarshal(data, &items); err == nil {
		*value = items
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err != nil {
		return fmt.Errorf("待确认信息必须是字符串或字符串数组")
	}
	*value = []string{single}
	return nil
}

type clarificationPrefillAnswers struct {
	HiringReason      clarificationText `json:"hiringReason"`
	NinetyDayOutcome  clarificationText `json:"ninetyDayOutcome"`
	KeyScenario       clarificationText `json:"keyScenario"`
	MustHave          clarificationText `json:"mustHave"`
	TrainableAndBonus clarificationText `json:"trainableAndBonus"`
	Disqualifiers     clarificationText `json:"disqualifiers"`
}

type clarificationPrefillPayload struct {
	Title         string                      `json:"title"`
	Department    string                      `json:"department"`
	Clarification clarificationPrefillAnswers `json:"clarification"`
	Uncertainties clarificationUncertainties  `json:"uncertainties"`
}

func normalizeClarificationPrefillPayload(payload *clarificationPrefillPayload) (request.JobCardClarificationInput, error) {
	payload.Title = strings.TrimSpace(payload.Title)
	payload.Department = strings.TrimSpace(payload.Department)
	clarification := request.JobCardClarificationInput{
		HiringReason:      strings.TrimSpace(string(payload.Clarification.HiringReason)),
		NinetyDayOutcome:  strings.TrimSpace(string(payload.Clarification.NinetyDayOutcome)),
		KeyScenario:       strings.TrimSpace(string(payload.Clarification.KeyScenario)),
		MustHave:          strings.TrimSpace(string(payload.Clarification.MustHave)),
		TrainableAndBonus: strings.TrimSpace(string(payload.Clarification.TrainableAndBonus)),
		Disqualifiers:     strings.TrimSpace(string(payload.Clarification.Disqualifiers)),
	}
	cleanedUncertainties := make([]string, 0, len(payload.Uncertainties))
	for index := range payload.Uncertainties {
		if item := strings.TrimSpace(payload.Uncertainties[index]); item != "" {
			cleanedUncertainties = append(cleanedUncertainties, item)
		}
	}
	payload.Uncertainties = cleanedUncertainties
	if payload.Title == "" || payload.Department == "" || clarification.HiringReason == "" ||
		clarification.NinetyDayOutcome == "" || clarification.KeyScenario == "" ||
		clarification.MustHave == "" || clarification.TrainableAndBonus == "" ||
		clarification.Disqualifiers == "" {
		return request.JobCardClarificationInput{}, fmt.Errorf("AI 生成的招聘需求澄清不完整")
	}
	return clarification, nil
}

func (s *RecruitmentService) PrefillClarification(ctx context.Context, orgID uint, input request.PrefillClarificationRequest) (pluginresponse.ClarificationPrefillResult, error) {
	input.JDText = strings.TrimSpace(input.JDText)
	input.Prompt.Content = strings.TrimSpace(input.Prompt.Content)
	if orgID == 0 || input.ModelID == 0 || input.JDText == "" {
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("%w: JD 和 AI 模型不能为空", ErrInvalid)
	}
	if len([]rune(input.JDText)) > 50000 {
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("%w: JD 不能超过 50000 字", ErrInvalid)
	}
	prompt, err := s.GetPromptVersion(ctx, orgID, model.PromptSceneClarificationPrefill)
	if err != nil {
		return pluginresponse.ClarificationPrefillResult{}, err
	}
	if input.Prompt.Version != prompt.Version || input.Prompt.Content != strings.TrimSpace(prompt.Content) {
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("%w: 需求澄清提示词已更新，请刷新后重试", ErrConflict)
	}
	if s.ai == nil {
		s.ai = newNuwaRecruitmentAI()
	}
	generated, modelName, err := s.ai.GenerateJSON(ctx, input.ModelID, prompt.Content+clarificationPrefillOutputContract, input.JDText)
	if err != nil {
		return pluginresponse.ClarificationPrefillResult{}, err
	}
	rawJSON, err := extractJSONObject(generated)
	if err != nil {
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("解析需求澄清结果失败: %w", err)
	}
	var payload clarificationPrefillPayload
	decoder := json.NewDecoder(bytes.NewReader(rawJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		if global.GVA_LOG != nil {
			global.GVA_LOG.Warn("解析需求澄清 JSON 失败", zap.Error(err))
		}
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("千问返回的招聘需求格式无法识别，请重新生成")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return pluginresponse.ClarificationPrefillResult{}, fmt.Errorf("解析需求澄清 JSON 失败: 返回了多余内容")
	}
	clarification, err := normalizeClarificationPrefillPayload(&payload)
	if err != nil {
		return pluginresponse.ClarificationPrefillResult{}, err
	}
	return pluginresponse.ClarificationPrefillResult{
		Title: payload.Title, Department: payload.Department, Clarification: clarification,
		Uncertainties: []string(payload.Uncertainties), ModelID: input.ModelID, ModelName: modelName, PromptVersion: prompt.Version,
	}, nil
}

type stageAssessmentSuggestionPayload struct {
	Summary           string                        `json:"summary"`
	Decision          model.DecisionType            `json:"decision"`
	CriterionScores   []request.CriterionScoreInput `json:"criterionScores"`
	FollowUpQuestions []string                      `json:"followUpQuestions"`
}

func (s *RecruitmentService) SuggestStageAssessment(ctx context.Context, orgID, userID uint, input request.SuggestStageAssessmentRequest) (pluginresponse.StageAssessmentSuggestion, error) {
	input.Prompt.Content = strings.TrimSpace(input.Prompt.Content)
	if orgID == 0 || userID == 0 || input.ApplicationID == 0 || input.ExpectedStage == "" || input.ModelID == 0 {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("%w: 候选人、当前阶段和 AI 模型不能为空", ErrInvalid)
	}
	prompt, err := s.GetPromptVersion(ctx, orgID, model.PromptSceneInterviewAssessment)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, err
	}
	if input.Prompt.Version != prompt.Version || input.Prompt.Content != strings.TrimSpace(prompt.Content) {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("%w: 面试分析提示词已更新，请刷新后重试", ErrConflict)
	}
	dossier, err := s.GetCandidateDossier(ctx, orgID, input.ApplicationID)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, err
	}
	if dossier.Application.Stage != input.ExpectedStage {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("%w: 候选人阶段已变化，请刷新后重试", ErrConflict)
	}
	transcripts := make([]map[string]any, 0)
	for _, asset := range dossier.Assets {
		if asset.Authorized && strings.TrimSpace(asset.Transcript) != "" {
			transcripts = append(transcripts, map[string]any{
				"stage": asset.Stage, "round": asset.Round, "transcript": asset.Transcript,
				"segments": asset.TranscriptSegments, "transcriptionModel": asset.TranscriptionModel,
			})
		}
	}
	inputPayload := map[string]any{
		"job":                   map[string]any{"title": dossier.Job.Title, "department": dossier.Job.Department, "jd": dossier.Job.RawJD},
		"candidate":             dossier.Candidate,
		"currentStage":          dossier.Application.Stage,
		"criteria":              dossier.Criteria,
		"resumeAnalysis":        dossier.ResumeAnalysis,
		"authorizedTranscripts": transcripts,
	}
	encoded, err := json.Marshal(inputPayload)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("编码面试分析材料失败: %w", err)
	}
	if s.ai == nil {
		s.ai = newNuwaRecruitmentAI()
	}
	generated, modelName, err := s.ai.GenerateJSON(ctx, input.ModelID, prompt.Content, string(encoded))
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, err
	}
	rawJSON, err := extractJSONObject(generated)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("解析面试分析结果失败: %w", err)
	}
	var payload stageAssessmentSuggestionPayload
	decoder := json.NewDecoder(bytes.NewReader(rawJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("解析面试分析 JSON 失败: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("解析面试分析 JSON 失败: 返回了多余内容")
	}
	payload.Summary = strings.TrimSpace(payload.Summary)
	if payload.Summary == "" || (payload.Decision != model.DecisionAdvance && payload.Decision != model.DecisionHold && payload.Decision != model.DecisionReject) {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("AI 生成的面试分析不完整")
	}
	criterionIDs := make(map[uint]bool, len(dossier.Criteria))
	for _, item := range dossier.Criteria {
		criterionIDs[item.Criterion.ID] = true
	}
	seen := make(map[uint]bool, len(payload.CriterionScores))
	for index := range payload.CriterionScores {
		item := &payload.CriterionScores[index]
		item.Note = strings.TrimSpace(item.Note)
		if !criterionIDs[item.CriterionID] || seen[item.CriterionID] || item.Score < 1 || item.Score > 5 || item.Note == "" {
			return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("AI 返回的第 %d 条面试评分无效", index+1)
		}
		seen[item.CriterionID] = true
	}
	for index := range payload.FollowUpQuestions {
		payload.FollowUpQuestions[index] = strings.TrimSpace(payload.FollowUpQuestions[index])
	}
	criterionScores, err := json.Marshal(payload.CriterionScores)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("编码 AI 面试分项评分失败: %w", err)
	}
	followUpQuestions, err := json.Marshal(payload.FollowUpQuestions)
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, fmt.Errorf("编码 AI 面试追问失败: %w", err)
	}
	weights := make(map[uint]int, len(dossier.Criteria))
	for _, item := range dossier.Criteria {
		weights[item.Criterion.ID] = item.Criterion.Weight
	}
	weightSum, weightedScore, plainScore := 0, 0.0, 0.0
	for _, item := range payload.CriterionScores {
		plainScore += float64(item.Score)
		if weight := weights[item.CriterionID]; weight > 0 {
			weightSum += weight
			weightedScore += float64(item.Score * weight)
		}
	}
	totalScore := 0.0
	if weightSum > 0 {
		totalScore = weightedScore / float64(weightSum)
	} else if len(payload.CriterionScores) > 0 {
		totalScore = plainScore / float64(len(payload.CriterionScores))
	}
	totalScore = math.Round(totalScore*100) / 100
	generatedAt := time.Now()
	aiAssessment := model.AIStageAssessment{
		OrgID: orgID, ApplicationID: dossier.Application.ID, Stage: dossier.Application.Stage,
		ApplicationVersion: dossier.Application.Version, CriteriaVersionID: dossier.Application.CriteriaVersionID,
		GeneratedBy: userID, ModelID: input.ModelID, ModelName: modelName,
		PromptVersionID: prompt.ID, PromptVersion: prompt.Version,
		Summary: payload.Summary, TotalScore: totalScore, SuggestedDecision: payload.Decision,
		CriterionScores: datatypes.JSON(criterionScores), FollowUpQuestions: datatypes.JSON(followUpQuestions), GeneratedAt: generatedAt,
	}
	db, err := s.database()
	if err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, err
	}
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&aiAssessment).Error; err != nil {
			return fmt.Errorf("保存 AI 面试评价失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &dossier.Job.ID, &dossier.Application.ID, "ai_stage_assessment_generated", map[string]any{
			"aiAssessmentId": aiAssessment.ID, "stage": dossier.Application.Stage,
			"applicationVersion": dossier.Application.Version, "modelId": input.ModelID, "modelName": modelName,
			"promptVersionId": prompt.ID, "totalScore": totalScore, "suggestedDecision": payload.Decision,
		})
	}); err != nil {
		return pluginresponse.StageAssessmentSuggestion{}, err
	}
	return pluginresponse.StageAssessmentSuggestion{
		ID: aiAssessment.ID, Summary: payload.Summary, TotalScore: totalScore, Decision: payload.Decision, CriterionScores: payload.CriterionScores,
		FollowUpQuestions: payload.FollowUpQuestions, ModelID: input.ModelID, ModelName: modelName, PromptVersion: prompt.Version,
		GeneratedAt: generatedAt,
	}, nil
}
