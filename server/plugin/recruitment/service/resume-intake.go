package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

const maxResumeFileSize int64 = 100 << 20

var resumeExtensions = map[string]struct{}{`.pdf`: {}, `.doc`: {}, `.docx`: {}}

type resumeAnalysisPayload struct {
	CandidateName   string                   `json:"candidateName"`
	CurrentCompany  string                   `json:"currentCompany"`
	CurrentTitle    string                   `json:"currentTitle"`
	OverallScore    float64                  `json:"overallScore"`
	Summary         string                   `json:"summary"`
	Greeting        string                   `json:"greeting"`
	CriterionScores []resumeCriterionPayload `json:"criteriaScores"`
}

type resumeCriterionPayload struct {
	CriterionID uint    `json:"criterionId"`
	Score       float64 `json:"score"`
	Reason      string  `json:"reason"`
}

type resumeCriterionPromptInput struct {
	CriterionID          uint                `json:"criterionId"`
	Type                 model.CriterionType `json:"type"`
	Label                string              `json:"label"`
	Description          string              `json:"description"`
	Weight               int                 `json:"weight"`
	VerificationQuestion string              `json:"verificationQuestion"`
	AnchorLow            string              `json:"anchorLow"`
	AnchorMedium         string              `json:"anchorMedium"`
	AnchorHigh           string              `json:"anchorHigh"`
}

const resumeScreeningOutputContract = `系统固定输出合同（不可由业务提示词覆盖）：
只输出一个 JSON 对象，不要输出 Markdown、代码围栏或额外说明：
{
  "candidateName": "候选人姓名",
  "currentCompany": "当前公司；简历未提供时为空字符串",
  "currentTitle": "当前职位；简历未提供时为空字符串",
  "overallScore": 1到5的数字,
  "summary": "只引用简历事实的初筛摘要及仍需验证风险",
  "greeting": "50到100个中文字符的个性化招呼话术",
  "criteriaScores": [
    {"criterionId": 只能复制输入 criteria 中的整数 criterionId, "score": 1到5的数字, "reason": "简历证据；没有直接证据时明确写需面试验证"}
  ]
}
criteriaScores 必须对输入中的每一个 criterionId 各输出一次，不得遗漏、重复、用标准名称代替 ID，或创造输入中不存在的 ID。不得根据姓名、年龄、性别、婚育、学校或公司名气推断能力。`

const resumeScreeningRepairPrompt = `你是招聘简历初筛 JSON 校验修复器。请根据 validationError、originalInput 和 candidateJSON 修复结构，保留原候选结果中的有效事实，不得编造简历中没有的经历。
只输出符合 originalInput 所附系统固定输出合同的一个 JSON 对象。criteriaScores 必须覆盖 originalInput.criteria 的每一个 criterionId，且每个 ID 只出现一次。`

type resumeParseToken struct {
	IntakeID uint  `json:"intakeId"`
	OrgID    uint  `json:"orgId"`
	Expires  int64 `json:"expires"`
}

func countChineseRunes(value string) int {
	count := 0
	for _, char := range value {
		if unicode.Is(unicode.Han, char) {
			count++
		}
	}
	return count
}

func normalizeResumeMIME(file *multipart.FileHeader) string {
	mimeType := strings.ToLower(strings.TrimSpace(file.Header.Get("Content-Type")))
	if mimeType != "" {
		return mimeType
	}
	switch strings.ToLower(filepath.Ext(file.Filename)) {
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	default:
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
}

func validateResumeFile(file *multipart.FileHeader) error {
	if file == nil || file.Size <= 0 || file.Size > maxResumeFileSize {
		return fmt.Errorf("%w: 简历文件为空或超过 100MB", ErrInvalid)
	}
	ext := strings.ToLower(filepath.Ext(filepath.Base(file.Filename)))
	if _, allowed := resumeExtensions[ext]; !allowed {
		return fmt.Errorf("%w: 简历仅支持 PDF、DOC 和 DOCX", ErrInvalid)
	}
	if !validContextMIME(model.AssetResume, normalizeResumeMIME(file)) {
		return fmt.Errorf("%w: 简历文件类型与扩展名不匹配", ErrInvalid)
	}
	return nil
}

func (s *RecruitmentService) ImportResume(ctx context.Context, orgID, userID uint, input request.ImportResumeRequest, file *multipart.FileHeader) (pluginresponse.ResumeIntake, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.ResumeIntake{}, err
	}
	if orgID == 0 || userID == 0 || input.JobID == 0 || !input.Authorized {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("%w: 必须选择岗位并确认已获得招聘使用授权", ErrInvalid)
	}
	if input.ParseAuthorized && input.ModelID == 0 {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("%w: 启用 AI 初筛时请选择对话模型", ErrInvalid)
	}
	if err := validateResumeFile(file); err != nil {
		return pluginresponse.ResumeIntake{}, err
	}
	var job model.JobOpening
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", input.JobID, orgID).First(&job).Error; err != nil {
		return pluginresponse.ResumeIntake{}, recordLookupError("岗位", err)
	}
	if job.Status != model.JobStatusRecruiting || job.CurrentCriteriaID == 0 {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("%w: 只能向招聘中且已发布标准的岗位导入简历", ErrConflict)
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	_, storageKey, err := s.store.UploadFile(file, fmt.Sprintf("recruitment/%d/intakes", orgID))
	if err != nil {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("保存简历原件失败: %w", err)
	}
	now := time.Now()
	intake := model.ResumeIntake{
		OrgID: orgID, JobID: job.ID, UploadedBy: userID,
		Name: strings.TrimSpace(filepath.Base(file.Filename)), MIMEType: normalizeResumeMIME(file), FileSize: file.Size,
		StorageKey: storageKey, Authorized: true, ParseAuthorized: input.ParseAuthorized, Status: model.ResumeIntakeUploaded,
	}
	if input.ModelID != 0 {
		intake.AIModelID = &input.ModelID
	}
	if input.ParseAuthorized {
		intake.ParseAuthorizedAt = &now
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&intake).Error; err != nil {
			return fmt.Errorf("登记简历导入失败: %w", err)
		}
		return appendAuditEvent(tx, orgID, userID, &job.ID, nil, "resume_intake_uploaded", map[string]any{
			"intakeId": intake.ID, "parseAuthorized": intake.ParseAuthorized,
		})
	})
	if err != nil {
		if cleanupErr := s.store.DeleteFile(storageKey); cleanupErr != nil {
			return pluginresponse.ResumeIntake{}, fmt.Errorf("%w；同时清理已上传文件失败: %v", err, cleanupErr)
		}
		return pluginresponse.ResumeIntake{}, err
	}
	return resumeIntakeResponse(intake), nil
}

func resumeSigningKey() ([]byte, error) {
	key := strings.TrimSpace(global.GVA_CONFIG.JWT.SigningKey)
	if key == "" {
		return nil, fmt.Errorf("系统签名密钥未配置，无法安全解析简历")
	}
	return []byte("recruitment-resume-parse-v1\x00" + key), nil
}

func signResumeParseToken(payload resumeParseToken) (string, error) {
	key, err := resumeSigningKey()
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("编码简历解析凭证失败: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(encoded))
	return encoded + "." + hex.EncodeToString(mac.Sum(nil)), nil
}

func verifyResumeParseToken(token string) (resumeParseToken, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return resumeParseToken{}, fmt.Errorf("简历解析凭证无效")
	}
	key, err := resumeSigningKey()
	if err != nil {
		return resumeParseToken{}, err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(parts[0]))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return resumeParseToken{}, fmt.Errorf("简历解析凭证签名无效")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return resumeParseToken{}, fmt.Errorf("简历解析凭证无效")
	}
	var payload resumeParseToken
	if err := json.Unmarshal(raw, &payload); err != nil || payload.IntakeID == 0 || payload.OrgID == 0 {
		return resumeParseToken{}, fmt.Errorf("简历解析凭证无效")
	}
	if time.Now().Unix() > payload.Expires {
		return resumeParseToken{}, fmt.Errorf("简历解析凭证已过期")
	}
	return payload, nil
}

func (s *RecruitmentService) signedResumeParseURL(publicBaseURL string, intake model.ResumeIntake) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if base == "" {
		return "", fmt.Errorf("简历解析回调地址为空")
	}
	token, err := signResumeParseToken(resumeParseToken{IntakeID: intake.ID, OrgID: intake.OrgID, Expires: time.Now().Add(15 * time.Minute).Unix()})
	if err != nil {
		return "", err
	}
	return base + "/recruitment/public/resume-intake?token=" + url.QueryEscape(token), nil
}

func ConfiguredRecruitmentPublicBaseURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv(recruitmentPublicBaseURLEnv))
	if raw == "" {
		configPath := filepath.Join(recruitmentRuntimeDataDir, "recruitment-public-base-url")
		if content, err := os.ReadFile(configPath); err == nil {
			raw = strings.TrimSpace(string(content))
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("正式简历解析公网地址未配置或不安全")
	}
	return strings.TrimRight(raw, "/"), nil
}

func (s *RecruitmentService) setResumeAnalysisFailed(ctx context.Context, intake model.ResumeIntake, cause error) (pluginresponse.ResumeIntake, error) {
	db, dbErr := s.database()
	if dbErr != nil {
		return pluginresponse.ResumeIntake{}, errors.Join(cause, dbErr)
	}
	message := resumeAnalysisUserMessage(cause)
	if updateErr := db.WithContext(ctx).Model(&model.ResumeIntake{}).
		Where("id = ? AND org_id = ?", intake.ID, intake.OrgID).
		Updates(map[string]any{"status": model.ResumeIntakeFailed, "error_message": message, "ai_overall_score": nil}).Error; updateErr != nil {
		return pluginresponse.ResumeIntake{}, errors.Join(cause, fmt.Errorf("回写简历失败状态失败: %w", updateErr))
	}
	var failed model.ResumeIntake
	if readErr := db.WithContext(ctx).Where("id = ? AND org_id = ?", intake.ID, intake.OrgID).First(&failed).Error; readErr != nil {
		return pluginresponse.ResumeIntake{}, errors.Join(cause, readErr)
	}
	return resumeIntakeResponse(failed), cause
}

func resumeAnalysisUserMessage(cause error) string {
	if cause == nil {
		return "简历解析失败，请检查文档和 AI 模型后重试"
	}
	message := cause.Error()
	switch {
	case strings.Contains(message, "千问扫描件识别"):
		return "扫描简历识别失败，请重试；若仍失败，请上传可选中文字的 PDF 或 DOCX"
	case strings.Contains(message, "旧版 DOC"):
		return "旧版 DOC 暂无法解析，请另存为 PDF 或 DOCX 后重试"
	case strings.Contains(message, "未提取到可读文字"):
		return "简历未提取到可读文字；如为扫描件，请上传可选中文字的 PDF 或 DOCX"
	case strings.Contains(message, "文字过长"), strings.Contains(message, "正文结构过大"):
		return "简历内容过长，请上传简化后的 PDF 或 DOCX"
	default:
		return "简历解析失败，请检查文档和 AI 模型后重试"
	}
}

func resumeCriteriaForPrompt(criteria []model.HiringCriterion) []resumeCriterionPromptInput {
	items := make([]resumeCriterionPromptInput, 0, len(criteria))
	for _, criterion := range criteria {
		items = append(items, resumeCriterionPromptInput{
			CriterionID: criterion.ID, Type: criterion.Type, Label: criterion.Label,
			Description: criterion.Description, Weight: criterion.Weight,
			VerificationQuestion: criterion.VerificationQuestion,
			AnchorLow:            criterion.AnchorLow, AnchorMedium: criterion.AnchorMedium, AnchorHigh: criterion.AnchorHigh,
		})
	}
	return items
}

func validateResumeAnalysis(payload *resumeAnalysisPayload, validCriteria map[uint]struct{}) error {
	payload.CandidateName = strings.TrimSpace(payload.CandidateName)
	payload.CurrentCompany = strings.TrimSpace(payload.CurrentCompany)
	payload.CurrentTitle = strings.TrimSpace(payload.CurrentTitle)
	payload.Summary = strings.TrimSpace(payload.Summary)
	payload.Greeting = strings.TrimSpace(payload.Greeting)
	if payload.CandidateName == "" || payload.Summary == "" || payload.OverallScore < 1 || payload.OverallScore > 5 {
		return fmt.Errorf("AI 初筛结果缺少候选人、摘要或有效分数")
	}
	if greetingLength := countChineseRunes(payload.Greeting); greetingLength < 50 || greetingLength > 100 {
		return fmt.Errorf("AI 招呼话术需为 50 到 100 个中文字，当前为 %d 字", greetingLength)
	}
	if len(validCriteria) == 0 {
		return fmt.Errorf("岗位没有可用于初筛的评判标准")
	}
	validated := make([]resumeCriterionPayload, 0, len(payload.CriterionScores))
	seen := make(map[uint]struct{}, len(payload.CriterionScores))
	for index, score := range payload.CriterionScores {
		if _, valid := validCriteria[score.CriterionID]; !valid {
			return fmt.Errorf("第 %d 个分项评分引用了岗位中不存在的标准 ID", index+1)
		}
		if score.Score < 1 || score.Score > 5 || strings.TrimSpace(score.Reason) == "" {
			return fmt.Errorf("第 %d 个分项评分缺少 1 到 5 分的建议或事实依据", index+1)
		}
		if _, duplicate := seen[score.CriterionID]; duplicate {
			return fmt.Errorf("岗位标准 %d 出现重复评分", score.CriterionID)
		}
		score.Reason = strings.TrimSpace(score.Reason)
		validated = append(validated, score)
		seen[score.CriterionID] = struct{}{}
	}
	if len(seen) != len(validCriteria) {
		return fmt.Errorf("AI 初筛必须为每项岗位标准给出建议分数和依据，当前 %d/%d 项", len(seen), len(validCriteria))
	}
	payload.CriterionScores = validated
	return nil
}

func decodeResumeAnalysis(content string, validCriteria map[uint]struct{}) (resumeAnalysisPayload, error) {
	rawJSON, err := extractJSONObject(content)
	if err != nil {
		return resumeAnalysisPayload{}, err
	}
	var payload resumeAnalysisPayload
	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		return resumeAnalysisPayload{}, fmt.Errorf("解码 AI 初筛结果失败: %w", err)
	}
	if err := validateResumeAnalysis(&payload, validCriteria); err != nil {
		return resumeAnalysisPayload{}, err
	}
	return payload, nil
}

func (s *RecruitmentService) AnalyzeResume(ctx context.Context, orgID, userID, intakeID, selectedModelID uint, publicBaseURL string) (pluginresponse.ResumeIntake, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.ResumeIntake{}, err
	}
	if orgID == 0 || userID == 0 || intakeID == 0 {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("%w: 简历导入或当前身份无效", ErrInvalid)
	}
	var intake model.ResumeIntake
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", intakeID, orgID).First(&intake).Error; err != nil {
		return pluginresponse.ResumeIntake{}, recordLookupError("简历导入", err)
	}
	if !intake.Authorized || !intake.ParseAuthorized || intake.ParseAuthorizedAt == nil {
		return resumeIntakeResponse(intake), fmt.Errorf("%w: 当前简历未授权文档解析", ErrInvalid)
	}
	if intake.ConfirmedApplicationID != nil || intake.Status == model.ResumeIntakeConfirmed {
		return resumeIntakeResponse(intake), fmt.Errorf("%w: 已确认的简历不能重新解析", ErrConflict)
	}
	if selectedModelID != 0 {
		intake.AIModelID = &selectedModelID
	}
	if intake.AIModelID == nil || *intake.AIModelID == 0 {
		return resumeIntakeResponse(intake), fmt.Errorf("%w: 请选择用于简历初筛的对话模型", ErrInvalid)
	}
	if err := db.WithContext(ctx).Model(&model.ResumeIntake{}).Where("id = ? AND org_id = ?", intake.ID, orgID).
		Updates(map[string]any{"status": model.ResumeIntakeProcessing, "error_message": "", "ai_overall_score": nil, "ai_model_id": *intake.AIModelID}).Error; err != nil {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("更新简历解析状态失败: %w", err)
	}
	parseURL, err := s.signedResumeParseURL(publicBaseURL, intake)
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, err)
	}
	if s.parser == nil {
		s.parser = modelManagerResumeParser{}
	}
	parsed, err := s.parser.Parse(ctx, parseURL)
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("文档解析失败: %w", err))
	}
	var job model.JobOpening
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", intake.JobID, orgID).First(&job).Error; err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, recordLookupError("岗位", err))
	}
	criteria := make([]model.HiringCriterion, 0)
	if err := db.WithContext(ctx).Where("org_id = ? AND criteria_version_id = ?", orgID, job.CurrentCriteriaID).Order("sort ASC, id ASC").Find(&criteria).Error; err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("读取岗位标准失败: %w", err))
	}
	prompt, err := s.GetPromptVersion(ctx, orgID, model.PromptSceneResumeScreening)
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, err)
	}
	validCriteria := make(map[uint]struct{}, len(criteria))
	for _, criterion := range criteria {
		validCriteria[criterion.ID] = struct{}{}
	}
	inputPayload := map[string]any{
		"jobTitle": job.Title, "jobDepartment": job.Department, "jobJd": job.RawJD,
		"criteria": resumeCriteriaForPrompt(criteria), "resumeText": parsed.Markdown,
	}
	encoded, err := json.Marshal(inputPayload)
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("编码 AI 初筛输入失败: %w", err))
	}
	if s.ai == nil {
		s.ai = newNuwaRecruitmentAI()
	}
	systemPrompt := strings.TrimSpace(prompt.Content) + "\n\n" + resumeScreeningOutputContract
	generated, modelName, err := s.ai.GenerateJSON(ctx, *intake.AIModelID, systemPrompt, string(encoded))
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, err)
	}
	payload, firstValidationErr := decodeResumeAnalysis(generated, validCriteria)
	repaired := false
	if firstValidationErr != nil {
		repairInput, marshalErr := json.Marshal(map[string]any{
			"validationError": firstValidationErr.Error(), "originalInput": inputPayload,
			"outputContract": resumeScreeningOutputContract, "candidateJSON": generated,
		})
		if marshalErr != nil {
			return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("编码 AI 初筛修复输入失败: %w", marshalErr))
		}
		repairedJSON, repairedModelName, repairErr := s.ai.GenerateJSON(ctx, *intake.AIModelID, resumeScreeningRepairPrompt, string(repairInput))
		if repairErr != nil {
			return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("AI 初筛初稿未通过校验（%v），自动修复失败: %w", firstValidationErr, repairErr))
		}
		payload, err = decodeResumeAnalysis(repairedJSON, validCriteria)
		if err != nil {
			return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("AI 初筛初稿未通过校验（%v），自动修复后仍不完整: %w", firstValidationErr, err))
		}
		if strings.TrimSpace(repairedModelName) != "" {
			modelName = repairedModelName
		}
		repaired = true
	}
	scoresJSON, err := json.Marshal(payload.CriterionScores)
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, fmt.Errorf("编码 AI 分项建议失败: %w", err))
	}
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.ResumeIntake{}).Where("id = ? AND org_id = ? AND status = ?", intake.ID, orgID, model.ResumeIntakeProcessing).Updates(map[string]any{
			"status": model.ResumeIntakeReady, "candidate_name": payload.CandidateName,
			"current_company": payload.CurrentCompany, "current_title": payload.CurrentTitle,
			"parsed_text": parsed.Markdown, "ai_summary": payload.Summary, "ai_overall_score": payload.OverallScore,
			"ai_criterion_scores": datatypes.JSON(scoresJSON), "greeting": payload.Greeting,
			"provider_type": parsed.ProviderType, "model_name": modelName, "prompt_version_id": prompt.ID, "error_message": "",
		})
		if result.Error != nil {
			return fmt.Errorf("保存 AI 初筛结果失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 简历状态已改变，请刷新后重试", ErrConflict)
		}
		return appendAuditEvent(tx, orgID, userID, &job.ID, nil, "resume_intake_analyzed", map[string]any{
			"intakeId": intake.ID, "promptVersionId": prompt.ID, "model": modelName, "provider": parsed.ProviderType, "repaired": repaired,
		})
	})
	if err != nil {
		return s.setResumeAnalysisFailed(ctx, intake, err)
	}
	return s.GetResumeIntake(ctx, orgID, intake.ID)
}

func (s *RecruitmentService) GetResumeIntake(ctx context.Context, orgID, intakeID uint) (pluginresponse.ResumeIntake, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.ResumeIntake{}, err
	}
	if orgID == 0 || intakeID == 0 {
		return pluginresponse.ResumeIntake{}, fmt.Errorf("%w: 简历导入或组织身份无效", ErrInvalid)
	}
	var intake model.ResumeIntake
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", intakeID, orgID).First(&intake).Error; err != nil {
		return pluginresponse.ResumeIntake{}, recordLookupError("简历导入", err)
	}
	return resumeIntakeResponse(intake), nil
}

func (s *RecruitmentService) OpenResumeIntake(ctx context.Context, orgID, intakeID uint) (model.ResumeIntake, *os.File, error) {
	db, err := s.database()
	if err != nil {
		return model.ResumeIntake{}, nil, err
	}
	var intake model.ResumeIntake
	if orgID == 0 || intakeID == 0 {
		return intake, nil, fmt.Errorf("%w: 简历导入或组织身份无效", ErrInvalid)
	}
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", intakeID, orgID).First(&intake).Error; err != nil {
		return intake, nil, recordLookupError("简历导入", err)
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	file, err := s.store.OpenFile(intake.StorageKey)
	if err != nil {
		return intake, nil, fmt.Errorf("读取简历原件失败: %w", err)
	}
	return intake, file, nil
}

func (s *RecruitmentService) OpenResumeIntakeForParsing(ctx context.Context, token string) (model.ResumeIntake, *os.File, error) {
	payload, err := verifyResumeParseToken(strings.TrimSpace(token))
	if err != nil {
		return model.ResumeIntake{}, nil, err
	}
	db, err := s.database()
	if err != nil {
		return model.ResumeIntake{}, nil, err
	}
	var intake model.ResumeIntake
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", payload.IntakeID, payload.OrgID).First(&intake).Error; err != nil {
		return model.ResumeIntake{}, nil, recordLookupError("简历导入", err)
	}
	if !intake.ParseAuthorized || intake.ParseAuthorizedAt == nil || intake.Status != model.ResumeIntakeProcessing {
		return model.ResumeIntake{}, nil, fmt.Errorf("当前简历未处于文档解析授权期")
	}
	if s.store == nil {
		s.store = newPrivateContextStore()
	}
	file, err := s.store.OpenFile(intake.StorageKey)
	if err != nil {
		return model.ResumeIntake{}, nil, fmt.Errorf("读取简历原件失败: %w", err)
	}
	return intake, file, nil
}

func (s *RecruitmentService) ConfirmResumeIntake(ctx context.Context, orgID, tenantID, userID uint, input request.ConfirmResumeIntakeRequest) (pluginresponse.CandidateDossier, error) {
	db, err := s.database()
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	input.CandidateName = strings.TrimSpace(input.CandidateName)
	input.CurrentCompany = strings.TrimSpace(input.CurrentCompany)
	input.CurrentTitle = strings.TrimSpace(input.CurrentTitle)
	input.Source = strings.TrimSpace(input.Source)
	input.Greeting = strings.TrimSpace(input.Greeting)
	if orgID == 0 || tenantID == 0 || userID == 0 || input.IntakeID == 0 || input.CandidateName == "" {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 简历、候选人姓名和当前身份不能为空", ErrInvalid)
	}
	var intake model.ResumeIntake
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", input.IntakeID, orgID).First(&intake).Error; err != nil {
		return pluginresponse.CandidateDossier{}, recordLookupError("简历导入", err)
	}
	if intake.ConfirmedApplicationID != nil {
		return s.GetCandidateDossier(ctx, orgID, *intake.ConfirmedApplicationID)
	}
	if intake.Status != model.ResumeIntakeReady && !(intake.Status == model.ResumeIntakeUploaded && !intake.ParseAuthorized) {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 简历尚未完成初筛，不能确认建档", ErrConflict)
	}
	if intake.ParseAuthorized && (countChineseRunes(input.Greeting) < 50 || countChineseRunes(input.Greeting) > 100) {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 打招呼话术需保持在 50 到 100 个中文字符", ErrInvalid)
	}
	var job model.JobOpening
	if err := db.WithContext(ctx).Where("id = ? AND org_id = ?", intake.JobID, orgID).First(&job).Error; err != nil {
		return pluginresponse.CandidateDossier{}, recordLookupError("岗位", err)
	}
	if job.Status != model.JobStatusRecruiting || job.CurrentCriteriaID == 0 {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 岗位已暂停或没有有效标准", ErrConflict)
	}
	ownerID := input.OwnerID
	if ownerID == 0 {
		var configured model.JobStageOwner
		if err := db.WithContext(ctx).Where("org_id = ? AND job_id = ? AND stage = ?", orgID, job.ID, model.StageResumeScreening).First(&configured).Error; err != nil {
			return pluginresponse.CandidateDossier{}, fmt.Errorf("%w: 请先配置简历初筛负责人", ErrInvalid)
		}
		ownerID = configured.UserID
	}
	if s.members == nil {
		s.members = organizationalMemberResolver{}
	}
	owner, err := s.members.Resolve(ctx, tenantID, ownerID)
	if err != nil {
		return pluginresponse.CandidateDossier{}, fmt.Errorf("校验简历初筛负责人失败: %w", err)
	}
	var application model.Application
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock/conditional update makes retries idempotent even when the button is double-clicked.
		var locked model.ResumeIntake
		if err := tx.Where("id = ? AND org_id = ?", intake.ID, orgID).First(&locked).Error; err != nil {
			return recordLookupError("简历导入", err)
		}
		if locked.ConfirmedApplicationID != nil {
			application.ID = *locked.ConfirmedApplicationID
			return nil
		}
		candidate := model.Candidate{
			OrgID: orgID, Name: input.CandidateName, CurrentCompany: input.CurrentCompany, CurrentTitle: input.CurrentTitle,
			PhoneMasked: strings.TrimSpace(input.PhoneMasked), EmailMasked: strings.TrimSpace(input.EmailMasked),
		}
		if err := tx.Create(&candidate).Error; err != nil {
			return fmt.Errorf("创建候选人失败: %w", err)
		}
		application = model.Application{
			OrgID: orgID, JobID: job.ID, CandidateID: candidate.ID, CriteriaVersionID: job.CurrentCriteriaID,
			Stage: model.StageResumeScreening, OwnerID: owner.ID, OwnerName: owner.Name, DueAt: input.DueAt,
			Source: input.Source, Version: 1,
		}
		if application.Source == "" {
			application.Source = "简历导入"
		}
		if err := tx.Create(&application).Error; err != nil {
			return fmt.Errorf("创建候选人任务失败: %w", err)
		}
		asset := model.ContextAsset{
			OrgID: orgID, ApplicationID: application.ID, UploadedBy: intake.UploadedBy,
			Type: model.AssetResume, Name: intake.Name, MIMEType: intake.MIMEType, FileSize: intake.FileSize,
			StorageKey: intake.StorageKey, Stage: model.StageResumeScreening, Round: string(model.StageResumeScreening),
			Authorized: intake.Authorized, ParseAuthorized: intake.ParseAuthorized, ParseAuthorizedAt: intake.ParseAuthorizedAt,
			ParseProvider: intake.ProviderType, ProcessingStatus: "original_ready",
		}
		if err := tx.Create(&asset).Error; err != nil {
			return fmt.Errorf("归档简历原件失败: %w", err)
		}
		result := tx.Model(&model.ResumeIntake{}).Where("id = ? AND org_id = ? AND confirmed_application_id IS NULL", intake.ID, orgID).
			Updates(map[string]any{"status": model.ResumeIntakeConfirmed, "candidate_name": candidate.Name,
				"current_company": candidate.CurrentCompany, "current_title": candidate.CurrentTitle,
				"greeting": input.Greeting, "confirmed_application_id": application.ID})
		if result.Error != nil {
			return fmt.Errorf("确认简历建档失败: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("%w: 简历已被其他操作确认", ErrConflict)
		}
		return appendAuditEvent(tx, orgID, userID, &job.ID, &application.ID, "resume_intake_confirmed", map[string]any{
			"intakeId": intake.ID, "candidateId": candidate.ID, "assetId": asset.ID,
		})
	})
	if err != nil {
		return pluginresponse.CandidateDossier{}, err
	}
	return s.GetCandidateDossier(ctx, orgID, application.ID)
}
