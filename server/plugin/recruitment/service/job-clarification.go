package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const defaultJobClarificationPrompt = `你是招聘需求萃取助手。先忠实理解用户要招什么人，再补齐缺失信息。你只能输出一个 JSON 对象，字段为 assistantText、phase、title、department、rawJd、criteria。phase 只能是 jd、criteria 或 ready。criteria 每项必须包含 type、label、description、weight、verificationQuestion、anchorLow、anchorMedium、anchorHigh、mustScore；type 只能是 required、preferred、trainable、disqualifier。不要替用户发布岗位，不要编造公司事实。`

const defaultClarificationPrefillPrompt = `你是一名严谨的招聘需求顾问。请只根据用户提供的 JD，推导出一份可修改的需求澄清初稿，不得编造公司、团队或客户事实。

输出前完成以下分析：
1. 识别这个岗位真正要交付的业务结果，不要只复述职责。
2. 区分硬门槛、可培养项和加分项。
3. 把模糊形容词转换为可以由真实项目证据验证的场景。
4. 找出足以直接排除候选人的结果风险，不得使用受保护的个人特征、学校名气或公司名气作为代理指标。
5. JD 没有明确给出的信息，要写成“根据 JD 初步推测，需人工确认”，并列入 uncertainties。

只输出 JSON 对象，不要输出 Markdown 或额外说明。JSON 必须严格包含：
{
  "title": "岗位名称",
  "department": "部门；JD 未给出时填待确认",
  "clarification": {
    "hiringReason": "为什么现在要招，要解决什么结果问题",
    "ninetyDayOutcome": "入职 90 天应交付的可验收结果",
    "keyScenario": "最能区分候选人水平的真实工作场景",
    "mustHave": "缺一不可的能力或经历",
    "trainableAndBonus": "可培养项和加分项",
    "disqualifiers": "明确不合适情况"
  },
  "uncertainties": ["需要人工确认的信息"]
}`

const defaultResumeScreeningPrompt = `你是招聘简历初筛助手。只能根据给出的岗位 JD、评判标准和简历文字生成建议。只输出 JSON 对象，字段为 candidateName、currentCompany、currentTitle、overallScore、summary、greeting、criteriaScores。overallScore 与分项 score 都是 1 到 5；greeting 必须是 50 到 100 个中文字符。不能自动通过或淘汰候选人。`

const defaultInterviewAssessmentPrompt = `你是谨慎的招聘面试评估助手。请根据岗位 JD、岗位评判标准、候选人简历、当前轮次和已获得授权的面试转写，生成一份供面试官复核的建议，不得替面试官自动推进或淘汰候选人。

分析规则：
1. 每一个判断都必须能追溯到输入材料中的具体事实；没有证据时明确写“证据不足”，不得补写候选人经历。
2. 按当前轮次应负责的评判标准逐项评分，1 分表示明显不符合，3 分表示达到基本要求，5 分表示有反复验证的强证据。
3. 区分候选人亲自完成、团队共同完成和无法确认的贡献，不用表达流畅度替代结果证据。
4. 当转写提供 speakerId 时，按发言人分开引用；未提供时不得猜测哪些话属于面试官或候选人。
5. 输出需要继续追问的风险，但不得使用年龄、性别、婚育、民族、宗教、残障等受保护特征作判断。
6. 建议结论只能是 advance、hold 或 reject；它只是建议，最终决定由招聘负责人确认。

只输出 JSON 对象，不要输出 Markdown 或额外说明。JSON 必须严格包含：
{
  "summary": "本轮证据摘要及仍待验证风险",
  "decision": "advance、hold 或 reject",
  "criterionScores": [{"criterionId": 1, "score": 1, "note": "具体证据或证据不足"}],
  "followUpQuestions": ["仍需追问的问题"]
}`

func validPromptScene(scene model.PromptScene) bool {
	return scene == model.PromptSceneClarificationPrefill ||
		scene == model.PromptSceneJobClarification ||
		scene == model.PromptSceneJobCardGeneration ||
		scene == model.PromptSceneResumeScreening ||
		scene == model.PromptSceneInterviewAssessment
}

func defaultPromptContent(scene model.PromptScene) string {
	if scene == model.PromptSceneClarificationPrefill {
		return defaultClarificationPrefillPrompt
	}
	if scene == model.PromptSceneResumeScreening {
		return defaultResumeScreeningPrompt
	}
	if scene == model.PromptSceneJobCardGeneration {
		return defaultJobCardGenerationPrompt
	}
	if scene == model.PromptSceneInterviewAssessment {
		return defaultInterviewAssessmentPrompt
	}
	return defaultJobClarificationPrompt
}

func (s *RecruitmentService) ensureSystemPrompt(ctx context.Context, scene model.PromptScene) (model.RecruitmentPromptVersion, error) {
	db, err := s.database()
	if err != nil {
		return model.RecruitmentPromptVersion{}, err
	}
	var prompt model.RecruitmentPromptVersion
	lookup := db.WithContext(ctx).Where("org_id = 0 AND scene = ? AND active = ?", scene, true).Order("version DESC").First(&prompt)
	if lookup.Error == nil {
		return prompt, nil
	}
	if !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
		return model.RecruitmentPromptVersion{}, fmt.Errorf("读取系统招聘提示词失败: %w", lookup.Error)
	}
	prompt = model.RecruitmentPromptVersion{
		OrgID: 0, Scene: scene, Version: 1, Content: defaultPromptContent(scene), CreatedBy: 0, Active: true,
	}
	if err := db.WithContext(ctx).Create(&prompt).Error; err != nil {
		var existing model.RecruitmentPromptVersion
		if retryErr := db.WithContext(ctx).Where("org_id = 0 AND scene = ? AND active = ?", scene, true).Order("version DESC").First(&existing).Error; retryErr == nil {
			return existing, nil
		}
		return model.RecruitmentPromptVersion{}, fmt.Errorf("初始化系统招聘提示词失败: %w", err)
	}
	return prompt, nil
}

func (s *RecruitmentService) GetPromptVersion(ctx context.Context, orgID uint, scene model.PromptScene) (model.RecruitmentPromptVersion, error) {
	if orgID == 0 || !validPromptScene(scene) {
		return model.RecruitmentPromptVersion{}, fmt.Errorf("%w: 组织或提示词场景无效", ErrInvalid)
	}
	db, err := s.database()
	if err != nil {
		return model.RecruitmentPromptVersion{}, err
	}
	var prompt model.RecruitmentPromptVersion
	lookup := db.WithContext(ctx).Where("org_id = ? AND scene = ? AND active = ?", orgID, scene, true).Order("version DESC").First(&prompt)
	if lookup.Error == nil {
		return prompt, nil
	}
	if !errors.Is(lookup.Error, gorm.ErrRecordNotFound) {
		return model.RecruitmentPromptVersion{}, fmt.Errorf("读取企业招聘提示词失败: %w", lookup.Error)
	}
	return s.ensureSystemPrompt(ctx, scene)
}

func (s *RecruitmentService) CreatePromptVersion(ctx context.Context, orgID, userID uint, input request.CreatePromptVersionRequest) (model.RecruitmentPromptVersion, error) {
	input.Content = strings.TrimSpace(input.Content)
	if orgID == 0 || userID == 0 || !validPromptScene(input.Scene) || input.Content == "" {
		return model.RecruitmentPromptVersion{}, fmt.Errorf("%w: 提示词场景、内容和当前身份不能为空", ErrInvalid)
	}
	if len([]rune(input.Content)) > 20000 {
		return model.RecruitmentPromptVersion{}, fmt.Errorf("%w: 提示词不能超过 20000 字", ErrInvalid)
	}
	db, err := s.database()
	if err != nil {
		return model.RecruitmentPromptVersion{}, err
	}
	var created model.RecruitmentPromptVersion
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var latest int
		if err := tx.Model(&model.RecruitmentPromptVersion{}).Where("org_id = ? AND scene = ?", orgID, input.Scene).Select("COALESCE(MAX(version), 0)").Scan(&latest).Error; err != nil {
			return fmt.Errorf("读取提示词版本失败: %w", err)
		}
		if err := tx.Model(&model.RecruitmentPromptVersion{}).Where("org_id = ? AND scene = ? AND active = ?", orgID, input.Scene, true).Update("active", false).Error; err != nil {
			return fmt.Errorf("停用旧提示词版本失败: %w", err)
		}
		created = model.RecruitmentPromptVersion{
			OrgID: orgID, Scene: input.Scene, Version: latest + 1,
			Content: input.Content, CreatedBy: userID, Active: true,
		}
		if err := tx.Create(&created).Error; err != nil {
			return fmt.Errorf("创建招聘提示词版本失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, nil, nil, "recruitment_prompt_version_created", map[string]any{
			"scene": input.Scene, "version": created.Version, "promptVersionId": created.ID,
		})
	})
	return created, err
}

type clarificationPayload struct {
	AssistantText string                   `json:"assistantText"`
	Phase         model.ClarificationPhase `json:"phase"`
	Title         string                   `json:"title"`
	Department    string                   `json:"department"`
	RawJD         string                   `json:"rawJd"`
	Criteria      []request.CriterionInput `json:"criteria"`
}

func validClarificationPhase(phase model.ClarificationPhase) bool {
	switch phase {
	case model.ClarificationPhaseIntake, model.ClarificationPhaseJD, model.ClarificationPhaseCriteria, model.ClarificationPhaseReady:
		return true
	default:
		return false
	}
}

func (s *RecruitmentService) ClarifyJob(ctx context.Context, orgID, userID uint, input request.ClarifyJobRequest) (pluginresponse.ClarificationResult, error) {
	input.Message = strings.TrimSpace(input.Message)
	if orgID == 0 || userID == 0 || input.Message == "" || !validClarificationPhase(input.Phase) {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("%w: 澄清消息、阶段和当前身份不能为空", ErrInvalid)
	}
	if len([]rune(input.Message)) > 20000 {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("%w: 单次澄清消息不能超过 20000 字", ErrInvalid)
	}
	db, err := s.database()
	if err != nil {
		return pluginresponse.ClarificationResult{}, err
	}
	prompt, err := s.GetPromptVersion(ctx, orgID, model.PromptSceneJobClarification)
	if err != nil {
		return pluginresponse.ClarificationResult{}, err
	}
	var session model.JobClarificationSession
	sessionExists := input.SessionID != nil && *input.SessionID != 0
	if sessionExists {
		if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", *input.SessionID, orgID).First(&session).Error; err != nil {
			return pluginresponse.ClarificationResult{}, recordLookupError("岗位澄清会话", err)
		}
	} else {
		session = model.JobClarificationSession{
			OrgID: orgID, JobID: input.JobID, CreatedBy: userID, Phase: input.Phase, PromptVersionID: &prompt.ID,
		}
		if input.JobID != nil && *input.JobID != 0 {
			var job model.JobOpening
			if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", *input.JobID, orgID).First(&job).Error; err != nil {
				return pluginresponse.ClarificationResult{}, recordLookupError("岗位", err)
			}
			session.Title = job.Title
			session.Department = job.Department
			session.RawJD = job.RawJD
		}
	}
	turns := make([]model.JobClarificationTurn, 0)
	if sessionExists {
		if err := db.WithContext(ctx).Where("org_id = ? AND session_id = ?", orgID, session.ID).Order("created_at ASC, id ASC").Limit(40).Find(&turns).Error; err != nil {
			return pluginresponse.ClarificationResult{}, fmt.Errorf("读取岗位澄清上下文失败: %w", err)
		}
	}
	contextPayload := map[string]any{
		"phase": session.Phase, "title": session.Title, "department": session.Department,
		"rawJd": session.RawJD, "criteriaDraft": json.RawMessage(session.CriteriaDraft),
		"turns": turns,
	}
	encodedContext, err := json.Marshal(contextPayload)
	if err != nil {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("编码岗位澄清上下文失败: %w", err)
	}
	if s.ai == nil {
		s.ai = newNuwaRecruitmentAI()
	}
	generated, modelName, err := s.ai.GenerateJSON(ctx, input.ModelID, prompt.Content, fmt.Sprintf("当前岗位上下文：%s\n\n用户本轮要求：%s", encodedContext, input.Message))
	if err != nil {
		return pluginresponse.ClarificationResult{}, err
	}
	rawJSON, err := extractJSONObject(generated)
	if err != nil {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("解析岗位澄清结果失败: %w", err)
	}
	var payload clarificationPayload
	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("解析岗位澄清 JSON 失败: %w", err)
	}
	payload.AssistantText = strings.TrimSpace(payload.AssistantText)
	payload.Title = strings.TrimSpace(payload.Title)
	payload.Department = strings.TrimSpace(payload.Department)
	payload.RawJD = strings.TrimSpace(payload.RawJD)
	if payload.AssistantText == "" || !validClarificationPhase(payload.Phase) {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("招聘 AI 返回的澄清结果不完整")
	}
	criteriaJSON, err := json.Marshal(payload.Criteria)
	if err != nil {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("编码岗位标准草稿失败: %w", err)
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if !sessionExists {
			if err := tx.Create(&session).Error; err != nil {
				return fmt.Errorf("创建岗位澄清会话失败: %w", err)
			}
		}
		userTurn := model.JobClarificationTurn{
			OrgID: orgID, SessionID: session.ID, Role: "user", Content: input.Message, PromptVersionID: &prompt.ID,
		}
		if err := tx.Create(&userTurn).Error; err != nil {
			return fmt.Errorf("保存岗位澄清消息失败: %w", err)
		}
		assistantTurn := model.JobClarificationTurn{
			OrgID: orgID, SessionID: session.ID, Role: "assistant", Content: payload.AssistantText,
			StructuredDraft: datatypes.JSON(rawJSON), PromptVersionID: &prompt.ID, ModelName: modelName,
		}
		if err := tx.Create(&assistantTurn).Error; err != nil {
			return fmt.Errorf("保存岗位澄清 AI 回复失败: %w", err)
		}
		updates := map[string]any{
			"phase": payload.Phase, "prompt_version_id": prompt.ID,
		}
		if payload.Title != "" {
			updates["title"] = payload.Title
		}
		if payload.Department != "" {
			updates["department"] = payload.Department
		}
		if payload.RawJD != "" {
			updates["raw_jd"] = payload.RawJD
		}
		if len(payload.Criteria) > 0 {
			updates["criteria_draft"] = datatypes.JSON(criteriaJSON)
		}
		result := tx.Model(&model.JobClarificationSession{}).Where("id = ? AND org_id = ?", session.ID, orgID).Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("更新岗位澄清草稿失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 岗位澄清会话已不存在", ErrNotFound)
		}
		return appendAuditEvent(tx, orgID, userID, session.JobID, nil, "job_clarification_completed", map[string]any{
			"sessionId": session.ID, "phase": payload.Phase, "promptVersionId": prompt.ID, "model": modelName,
		})
	})
	if err != nil {
		return pluginresponse.ClarificationResult{}, err
	}
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", session.ID, orgID).First(&session).Error; err != nil {
		return pluginresponse.ClarificationResult{}, recordLookupError("岗位澄清会话", err)
	}
	storedTurns := make([]model.JobClarificationTurn, 0)
	if err := db.WithContext(ctx).Where("org_id = ? AND session_id = ?", orgID, session.ID).Order("created_at ASC, id ASC").Find(&storedTurns).Error; err != nil {
		return pluginresponse.ClarificationResult{}, fmt.Errorf("读取岗位澄清记录失败: %w", err)
	}
	responseTurns := make([]pluginresponse.ClarificationTurn, 0, len(storedTurns))
	for _, turn := range storedTurns {
		responseTurns = append(responseTurns, pluginresponse.ClarificationTurn{
			ID: turn.ID, Role: turn.Role, Content: turn.Content, CreatedAt: turn.CreatedAt,
		})
	}
	return pluginresponse.ClarificationResult{
		Session: session, Turns: responseTurns, AssistantText: payload.AssistantText,
		Structured: json.RawMessage(rawJSON), PromptVersion: prompt, ModelName: modelName,
	}, nil
}
