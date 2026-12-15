package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
	"go.uber.org/zap"
)

const jobCardGenerationTimeout = 4 * time.Minute

const defaultJobCardGenerationPrompt = `# 角色

你是企业招聘中的“岗位评判标准设计助手”。你的任务不是替公司决定招谁，而是把已经由人确认的岗位 JD，转换成一套可观察、可追问、可复核的候选人评判标准，供招聘负责人确认后使用。

# 输入

你会收到 job_description、六个固定的 recruitment_clarification 答案、系统注入的 company_context 和 interview_stages。组织资料缺失不得阻断生成，也不得要求用户重复填写。

# 工作步骤

1. 建立因果链：为什么现在招聘 → 90 天要交付什么 → 最难的真实场景 → 成功必须满足的条件 → 主要失败风险。不要从 JD 关键词直接跳到通用能力词。
2. 输出 role_analysis，说清岗位核心使命、90 天结果、关键成功条件、主要失败风险和标准设计逻辑。缺失信息放入 needs_confirmation，不得编造。
3. 联合 JD 与澄清答案提取与岗位成功直接相关的技能、经验、行为和业务判断。每项标准必须引用 JD 或澄清依据；没有人工输入依据的内容只能标记为 suggested。
4. 生成 5 至 7 项彼此尽量不重叠的标准，不得少于 5 项，也不得为凑数加入无依据的通用素质。
5. 类型只能是 required、preferred、trainable 或 disqualifier。只有 JD 明确表达为必要条件，或缺少后无法完成关键结果时，才能标记 required。
6. 为每项标准设计一个统一主问题、至少两个追问和需要记录的事实证据。问题必须要求真实经历、具体行动、取舍和结果。
7. 生成 1、3、5 分行为锚点：1 分表示没有有效证据；3 分表示足以完成本岗位工作；5 分表示在更复杂场景中稳定复现并说明结果和方法。锚点必须是可观察事实。
8. 每项标准分配给 hr、business 或 final 中最合适的主评环节，避免多环节重复完整评估。
9. 所有非 disqualifier 标准权重合计必须等于 100；disqualifier 权重必须为 0。
10. company_context 只用于贴近真实场景、理解协作边界和发现待确认缺口，不能凌驾于 JD，不得自行改写成硬门槛。
11. 排除与岗位无关的个人特征、受保护属性、学校或公司名气代理、主观文化匹配和未确认的年限门槛。
12. 输出前反证检查：数量 5 至 7、权重 100、每项有依据、问题、追问、证据、1/3/5 分锚点和主评环节。

# 输出

只输出 JSON，不要输出 Markdown 或额外说明。必须包含 assistant_summary、prompt_version、role_analysis、input_usage、needs_confirmation、criteria 和 coverage_check。criteria 每项必须包含 label、type、description、supporting_jd_evidence、supporting_clarification_evidence、source_status、weight、primary_stage、verification_question、follow_up_questions、evidence_to_capture、anchor_1、anchor_3、anchor_5 和 bias_warning。`

type generatedJobCardCriterion struct {
	Label                           string           `json:"label"`
	Type                            string           `json:"type"`
	Description                     string           `json:"description"`
	SupportingJDEvidence            generatedStrings `json:"supporting_jd_evidence"`
	SupportingClarificationEvidence generatedStrings `json:"supporting_clarification_evidence"`
	SourceStatus                    string           `json:"source_status"`
	Weight                          generatedInteger `json:"weight"`
	PrimaryStage                    string           `json:"primary_stage"`
	VerificationQuestion            string           `json:"verification_question"`
	FollowUpQuestions               generatedStrings `json:"follow_up_questions"`
	EvidenceToCapture               generatedStrings `json:"evidence_to_capture"`
	Anchor1                         string           `json:"anchor_1"`
	Anchor3                         string           `json:"anchor_3"`
	Anchor5                         string           `json:"anchor_5"`
	BiasWarning                     string           `json:"bias_warning"`
}

// generatedInteger tolerates a common model-output variation: integer fields may
// be emitted either as JSON numbers or as numeric strings. It remains strict for
// decimals and non-numeric text so malformed scoring data is still rejected.
type generatedInteger int

func (value *generatedInteger) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" {
		return fmt.Errorf("integer value is empty")
	}
	if strings.HasPrefix(raw, `"`) {
		var quoted string
		if err := json.Unmarshal(data, &quoted); err != nil {
			return err
		}
		raw = strings.TrimSpace(quoted)
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("invalid integer %q: %w", raw, err)
	}
	*value = generatedInteger(parsed)
	return nil
}

// generatedStrings accepts either a JSON string or a JSON string array. Models
// frequently collapse a one-item list to a scalar; both shapes carry the same
// meaning for evidence and follow-up fields.
type generatedStrings []string

func (value *generatedStrings) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "null" {
		*value = generatedStrings{}
		return nil
	}
	if strings.HasPrefix(raw, `"`) {
		var item string
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		item = strings.TrimSpace(item)
		if item == "" {
			*value = generatedStrings{}
		} else {
			*value = generatedStrings{item}
		}
		return nil
	}
	var items []string
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	result := make(generatedStrings, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	*value = result
	return nil
}

type generatedJobCardPayload struct {
	AssistantSummary string           `json:"assistant_summary"`
	PromptVersion    generatedInteger `json:"prompt_version"`
	RoleAnalysis     struct {
		Mission                      string           `json:"mission"`
		CoreMission                  string           `json:"core_mission"`
		NinetyDayOutcome             string           `json:"ninety_day_outcome"`
		NinetyDayOutcomeAlternative  string           `json:"90_day_outcome"`
		KeySuccessConditions         generatedStrings `json:"key_success_conditions"`
		SuccessConditionsAlternative generatedStrings `json:"success_conditions"`
		MainFailureRisks             generatedStrings `json:"main_failure_risks"`
		FailureRisksAlternative      generatedStrings `json:"failure_risks"`
		CriteriaDesignLogic          string           `json:"criteria_design_logic"`
	} `json:"role_analysis"`
	InputUsage struct {
		JobDescription           string           `json:"job_description"`
		RecruitmentClarification string           `json:"recruitment_clarification"`
		CompanyContextFieldsUsed generatedStrings `json:"company_context_fields_used"`
		InterviewStagesUsed      generatedStrings `json:"interview_stages_used"`
		MissingContext           generatedStrings `json:"missing_context"`
	} `json:"input_usage"`
	NeedsConfirmation []struct {
		Question string `json:"question"`
		Reason   string `json:"reason"`
	} `json:"needs_confirmation"`
	Criteria      []generatedJobCardCriterion `json:"criteria"`
	CoverageCheck struct {
		CoveredJDRequirements   generatedStrings `json:"covered_jd_requirements"`
		UncoveredJDRequirements generatedStrings `json:"uncovered_jd_requirements"`
		WeightTotal             generatedInteger `json:"weight_total"`
	} `json:"coverage_check"`
}

func normalizeGeneratedJobCardPayload(payload *generatedJobCardPayload) {
	if strings.TrimSpace(payload.RoleAnalysis.Mission) == "" {
		payload.RoleAnalysis.Mission = payload.RoleAnalysis.CoreMission
	}
	if strings.TrimSpace(payload.RoleAnalysis.NinetyDayOutcome) == "" {
		payload.RoleAnalysis.NinetyDayOutcome = payload.RoleAnalysis.NinetyDayOutcomeAlternative
	}
	if len(payload.RoleAnalysis.KeySuccessConditions) == 0 {
		payload.RoleAnalysis.KeySuccessConditions = payload.RoleAnalysis.SuccessConditionsAlternative
	}
	if len(payload.RoleAnalysis.MainFailureRisks) == 0 {
		payload.RoleAnalysis.MainFailureRisks = payload.RoleAnalysis.FailureRisksAlternative
	}
	for index := range payload.Criteria {
		criterion := &payload.Criteria[index]
		criterion.Type = normalizeCriterionTypeAlias(criterion.Type)
		criterion.PrimaryStage = normalizeInterviewStageAlias(criterion.PrimaryStage)
		criterion.SourceStatus = normalizeSourceStatusAlias(criterion.SourceStatus)
	}
	// These inputs are injected by the backend, so record their use
	// deterministically instead of relying on the model to echo a sentinel word.
	payload.InputUsage.JobDescription = "used"
	payload.InputUsage.RecruitmentClarification = "used"
	payload.InputUsage.InterviewStagesUsed = generatedStrings{}
	seen := make(map[string]bool)
	for _, criterion := range payload.Criteria {
		stage := strings.TrimSpace(criterion.PrimaryStage)
		if stage != "" && !seen[stage] {
			seen[stage] = true
			payload.InputUsage.InterviewStagesUsed = append(payload.InputUsage.InterviewStagesUsed, stage)
		}
	}
}

func normalizeAliasKey(value string) string {
	key := strings.ToLower(strings.TrimSpace(value))
	key = strings.NewReplacer(" ", "_", "-", "_", "—", "_", "–", "_").Replace(key)
	for strings.Contains(key, "__") {
		key = strings.ReplaceAll(key, "__", "_")
	}
	return key
}

func normalizeCriterionTypeAlias(value string) string {
	switch normalizeAliasKey(value) {
	case "required", "must", "must_have", "essential", "必须", "必须项", "必备", "必备项", "硬性条件":
		return "required"
	case "preferred", "nice_to_have", "bonus", "加分", "加分项", "优先", "优先项":
		return "preferred"
	case "trainable", "learnable", "可培养", "可培养项", "可学习":
		return "trainable"
	case "disqualifier", "reject", "red_flag", "淘汰", "淘汰项", "否决", "否决项":
		return "disqualifier"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeInterviewStageAlias(value string) string {
	switch normalizeAliasKey(value) {
	case "hr", "hr_interview", "hr_一面", "hr一面", "hr_面试", "hr面试", "一面", "人力一面", "人力面试":
		return "hr"
	case "business", "business_interview", "business_second_interview", "business_二面", "business二面", "业务二面", "业务面", "业务面试", "二面":
		return "business"
	case "final", "final_interview", "final_round", "final_面试", "终面", "终面面试", "最终面试":
		return "final"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeSourceStatusAlias(value string) string {
	switch normalizeAliasKey(value) {
	case "confirmed", "user_confirmed", "input_confirmed", "provided", "已确认", "用户确认", "已证实":
		return "confirmed"
	case "suggested", "ai_suggested", "inferred", "derived", "建议", "提议", "ai建议", "待确认":
		return "suggested"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeJobCardGenerationInput(input *request.GenerateJobCardRequest) error {
	input.Title = strings.TrimSpace(input.Title)
	input.Department = strings.TrimSpace(input.Department)
	input.JDText = strings.TrimSpace(input.JDText)
	input.Prompt.Content = strings.TrimSpace(input.Prompt.Content)
	input.Clarification.HiringReason = strings.TrimSpace(input.Clarification.HiringReason)
	input.Clarification.NinetyDayOutcome = strings.TrimSpace(input.Clarification.NinetyDayOutcome)
	input.Clarification.KeyScenario = strings.TrimSpace(input.Clarification.KeyScenario)
	input.Clarification.MustHave = strings.TrimSpace(input.Clarification.MustHave)
	input.Clarification.TrainableAndBonus = strings.TrimSpace(input.Clarification.TrainableAndBonus)
	input.Clarification.Disqualifiers = strings.TrimSpace(input.Clarification.Disqualifiers)
	if input.ModelID == 0 {
		return fmt.Errorf("%w: 请选择用于生成岗位卡的模型", ErrInvalid)
	}
	if input.Title == "" || input.Department == "" || input.JDText == "" {
		return fmt.Errorf("%w: 岗位名称、部门和 JD 不能为空", ErrInvalid)
	}
	if input.Prompt.Version <= 0 || input.Prompt.Content == "" {
		return fmt.Errorf("%w: 提示词版本或内容无效", ErrInvalid)
	}
	if input.Owners.HR == nil || input.Owners.Business == nil || input.Owners.Final == nil {
		return fmt.Errorf("%w: HR 一面、业务二面和终面负责人不能为空", ErrInvalid)
	}
	return nil
}

func jobCardUserPrompt(input request.GenerateJobCardRequest, owners request.JobCardOwnersInput) string {
	escape := func(value string) string { return html.EscapeString(strings.TrimSpace(value)) }
	optional := func(value string) string {
		if strings.TrimSpace(value) == "" {
			return "未提供"
		}
		return escape(value)
	}
	return fmt.Sprintf(`<prompt_version>%d</prompt_version>
<job_description>
%s
</job_description>
<recruitment_clarification source="hiring_team">
  <hiring_reason>%s</hiring_reason>
  <ninety_day_outcome>%s</ninety_day_outcome>
  <key_scenario>%s</key_scenario>
  <must_have>%s</must_have>
  <trainable_and_bonus>%s</trainable_and_bonus>
  <disqualifiers>%s</disqualifiers>
</recruitment_clarification>
<company_context source="organization_profile" user_input_required="false">
  <business>未提供</business><customers>未提供</customers><team>未提供</team><ways_of_working>未提供</ways_of_working>
</company_context>
<interview_stages source="organization_members">
  <stage id="hr" owner="%s">核验动机、基础经历和不合适情况</stage>
  <stage id="business" owner="%s">核验岗位专业能力、关键场景判断和结果交付</stage>
  <stage id="final" owner="%s">核验长期潜力、学习复盘和关键风险</stage>
</interview_stages>
<required_output_contract>
All object keys must use the exact snake_case names below. Integer fields must be JSON numbers, not strings.
role_analysis: mission, ninety_day_outcome, key_success_conditions, main_failure_risks, criteria_design_logic.
input_usage: job_description, recruitment_clarification, company_context_fields_used, interview_stages_used, missing_context.
needs_confirmation items: question, reason.
criteria items: label, type, description, supporting_jd_evidence, supporting_clarification_evidence, source_status, weight, primary_stage, verification_question, follow_up_questions, evidence_to_capture, anchor_1, anchor_3, anchor_5, bias_warning.
criteria.type 只能是 required、preferred、trainable 或 disqualifier；criteria.primary_stage 只能是 hr、business 或 final；criteria.source_status 只能是 confirmed 或 suggested。
coverage_check: covered_jd_requirements, uncovered_jd_requirements, weight_total.
</required_output_contract>`, input.Prompt.Version, escape(input.JDText), optional(input.Clarification.HiringReason),
		optional(input.Clarification.NinetyDayOutcome), optional(input.Clarification.KeyScenario),
		optional(input.Clarification.MustHave), optional(input.Clarification.TrainableAndBonus),
		optional(input.Clarification.Disqualifiers), escape(owners.HR.Name), escape(owners.Business.Name), escape(owners.Final.Name))
}

func validateGeneratedJobCard(payload generatedJobCardPayload, promptVersion int) error {
	if strings.TrimSpace(payload.AssistantSummary) == "" || strings.TrimSpace(payload.RoleAnalysis.Mission) == "" ||
		strings.TrimSpace(payload.RoleAnalysis.NinetyDayOutcome) == "" || strings.TrimSpace(payload.RoleAnalysis.CriteriaDesignLogic) == "" ||
		len(payload.RoleAnalysis.KeySuccessConditions) == 0 || len(payload.RoleAnalysis.MainFailureRisks) == 0 {
		return fmt.Errorf("AI 生成的岗位分析不完整")
	}
	if int(payload.PromptVersion) != promptVersion {
		return fmt.Errorf("AI 返回的提示词版本不匹配")
	}
	if len(payload.Criteria) < 5 || len(payload.Criteria) > 7 {
		return fmt.Errorf("AI 必须生成 5 至 7 项评判标准")
	}
	allowedTypes := map[string]bool{"required": true, "preferred": true, "trainable": true, "disqualifier": true}
	allowedStages := map[string]bool{"hr": true, "business": true, "final": true}
	allowedSourceStatus := map[string]bool{"confirmed": true, "suggested": true}
	if payload.InputUsage.JobDescription != "used" || payload.InputUsage.RecruitmentClarification != "used" || len(payload.InputUsage.InterviewStagesUsed) == 0 {
		return fmt.Errorf("AI 没有确认使用 JD、澄清答案和面试环节")
	}
	if len(payload.NeedsConfirmation) > 12 {
		return fmt.Errorf("AI 返回的待确认问题过多")
	}
	for index, item := range payload.NeedsConfirmation {
		if strings.TrimSpace(item.Question) == "" || strings.TrimSpace(item.Reason) == "" {
			return fmt.Errorf("第 %d 个待确认问题不完整", index+1)
		}
	}
	weightTotal := 0
	for index, item := range payload.Criteria {
		if !allowedTypes[item.Type] || !allowedStages[item.PrimaryStage] || !allowedSourceStatus[item.SourceStatus] {
			return fmt.Errorf("第 %d 项标准的类型或主评环节无效", index+1)
		}
		if strings.TrimSpace(item.Label) == "" || strings.TrimSpace(item.Description) == "" ||
			strings.TrimSpace(item.VerificationQuestion) == "" || strings.TrimSpace(item.Anchor1) == "" ||
			strings.TrimSpace(item.Anchor3) == "" || strings.TrimSpace(item.Anchor5) == "" ||
			strings.TrimSpace(item.BiasWarning) == "" || len(item.FollowUpQuestions) < 2 || len(item.EvidenceToCapture) == 0 {
			return fmt.Errorf("第 %d 项标准缺少问题、追问、证据或评分锚点", index+1)
		}
		if len(item.SupportingJDEvidence) == 0 && len(item.SupportingClarificationEvidence) == 0 {
			return fmt.Errorf("第 %d 项标准没有 JD 或澄清依据", index+1)
		}
		if item.Type == "disqualifier" && int(item.Weight) != 0 {
			return fmt.Errorf("淘汰项权重必须为 0")
		}
		if item.Type != "disqualifier" {
			if int(item.Weight) <= 0 {
				return fmt.Errorf("非淘汰项权重必须大于 0")
			}
			weightTotal += int(item.Weight)
		}
	}
	if weightTotal != 100 || int(payload.CoverageCheck.WeightTotal) != 100 {
		return fmt.Errorf("非淘汰项权重合计必须为 100%%")
	}
	return nil
}

func decodeGeneratedJobCard(content string, promptVersion int) (generatedJobCardPayload, error) {
	rawJSON, err := extractJSONObject(content)
	if err != nil {
		return generatedJobCardPayload{}, fmt.Errorf("提取 JSON 失败: %w", err)
	}
	var payload generatedJobCardPayload
	decoder := json.NewDecoder(bytes.NewReader(rawJSON))
	if err := decoder.Decode(&payload); err != nil {
		return generatedJobCardPayload{}, fmt.Errorf("解析 JSON 失败: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return generatedJobCardPayload{}, fmt.Errorf("解析 JSON 失败: 返回了多余内容")
	}
	normalizeGeneratedJobCardPayload(&payload)
	if err := validateGeneratedJobCard(payload, promptVersion); err != nil {
		return generatedJobCardPayload{}, err
	}
	return payload, nil
}

const jobCardRepairPrompt = `你是岗位卡 JSON 校验修复器。请根据校验错误修复候选 JSON，保留原有有效事实，不得新增未在 JD 或澄清答案中出现的公司事实。
只输出一个 JSON 对象，不要输出 Markdown 或说明。字段名必须使用给定的 snake_case，整数必须是 JSON 数字。
必须包含 assistant_summary、prompt_version、role_analysis、input_usage、needs_confirmation、criteria、coverage_check。
role_analysis 必须包含 mission、ninety_day_outcome、key_success_conditions、main_failure_risks、criteria_design_logic。
criteria 必须有 5 至 7 项；每项必须包含 label、type、description、supporting_jd_evidence、supporting_clarification_evidence、source_status、weight、primary_stage、verification_question、follow_up_questions、evidence_to_capture、anchor_1、anchor_3、anchor_5、bias_warning。
枚举值必须使用英文原值：type 只能是 required、preferred、trainable 或 disqualifier；primary_stage 只能是 hr、business 或 final；source_status 只能是 confirmed 或 suggested。
每项至少两个 follow_up_questions，evidence_to_capture 不得为空，每项必须有 JD 或澄清依据。非 disqualifier 权重合计 100，disqualifier 权重为 0。`

func stableJobCardID(parts ...string) string {
	digest := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(digest[:8])
}

func jobCardGenerationError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("AI 生成岗位卡超过 4 分钟，已停止本次等待。你填写的内容仍然保留，可以重试或选择更快的模型")
	}
	return err
}

func (s *RecruitmentService) GenerateJobCard(ctx context.Context, orgID, tenantID uint, input request.GenerateJobCardRequest) (pluginresponse.JobCardDraft, error) {
	if err := normalizeJobCardGenerationInput(&input); err != nil {
		return pluginresponse.JobCardDraft{}, err
	}
	prompt, err := s.GetPromptVersion(ctx, orgID, model.PromptSceneJobCardGeneration)
	if err != nil {
		return pluginresponse.JobCardDraft{}, err
	}
	if input.Prompt.Version != prompt.Version || input.Prompt.Content != strings.TrimSpace(prompt.Content) {
		return pluginresponse.JobCardDraft{}, fmt.Errorf("%w: 岗位卡提示词已更新，请刷新后重试", ErrConflict)
	}
	resolveOwner := func(value *request.JobCardOwnerInput) (*request.JobCardOwnerInput, error) {
		id, parseErr := strconv.ParseUint(strings.TrimSpace(value.ID), 10, 64)
		if parseErr != nil || id == 0 {
			return nil, fmt.Errorf("%w: 负责人身份无效", ErrInvalid)
		}
		member, resolveErr := s.members.Resolve(ctx, tenantID, uint(id))
		if resolveErr != nil {
			return nil, fmt.Errorf("%w: 负责人不属于当前组织", ErrInvalid)
		}
		return &request.JobCardOwnerInput{ID: strconv.FormatUint(uint64(member.ID), 10), Name: member.Name}, nil
	}
	owners := request.JobCardOwnersInput{}
	if owners.HR, err = resolveOwner(input.Owners.HR); err != nil {
		return pluginresponse.JobCardDraft{}, err
	}
	if owners.Business, err = resolveOwner(input.Owners.Business); err != nil {
		return pluginresponse.JobCardDraft{}, err
	}
	if owners.Final, err = resolveOwner(input.Owners.Final); err != nil {
		return pluginresponse.JobCardDraft{}, err
	}
	if s.ai == nil {
		s.ai = newNuwaRecruitmentAI()
	}
	generationStartedAt := time.Now()
	generationCtx, cancelGeneration := context.WithTimeout(ctx, jobCardGenerationTimeout)
	defer cancelGeneration()
	generated, modelName, err := s.ai.GenerateJSON(generationCtx, input.ModelID, prompt.Content, jobCardUserPrompt(input, owners))
	if err != nil {
		zap.L().Warn("招聘岗位卡 AI 生成失败", zap.Uint("orgID", orgID), zap.Uint("modelID", input.ModelID),
			zap.Duration("elapsed", time.Since(generationStartedAt)), zap.Error(err))
		return pluginresponse.JobCardDraft{}, jobCardGenerationError(err)
	}
	payload, firstValidationErr := decodeGeneratedJobCard(generated, prompt.Version)
	if firstValidationErr != nil {
		zap.L().Warn("招聘岗位卡初稿校验失败，准备自动修复", zap.Uint("orgID", orgID), zap.Uint("modelID", input.ModelID),
			zap.Duration("elapsed", time.Since(generationStartedAt)), zap.Error(firstValidationErr))
		repairInput := fmt.Sprintf(`<validation_error>%s</validation_error>
<original_job_input>%s</original_job_input>
<candidate_json>%s</candidate_json>`, html.EscapeString(firstValidationErr.Error()), jobCardUserPrompt(input, owners), html.EscapeString(generated))
		repaired, _, repairErr := s.ai.GenerateJSON(generationCtx, input.ModelID, jobCardRepairPrompt, repairInput)
		if repairErr != nil {
			zap.L().Warn("招聘岗位卡自动修复失败", zap.Uint("orgID", orgID), zap.Uint("modelID", input.ModelID),
				zap.Duration("elapsed", time.Since(generationStartedAt)), zap.Error(repairErr))
			if errors.Is(repairErr, context.DeadlineExceeded) {
				return pluginresponse.JobCardDraft{}, jobCardGenerationError(repairErr)
			}
			return pluginresponse.JobCardDraft{}, fmt.Errorf("岗位卡初稿未通过校验（%v），自动修复失败: %w", firstValidationErr, repairErr)
		}
		payload, err = decodeGeneratedJobCard(repaired, prompt.Version)
		if err != nil {
			return pluginresponse.JobCardDraft{}, fmt.Errorf("岗位卡初稿未通过校验（%v），自动修复后仍不完整: %w", firstValidationErr, err)
		}
	}
	zap.L().Info("招聘岗位卡生成完成", zap.Uint("orgID", orgID), zap.Uint("modelID", input.ModelID),
		zap.String("modelName", modelName), zap.Int("criteriaCount", len(payload.Criteria)), zap.Duration("elapsed", time.Since(generationStartedAt)))
	generatedAt := time.Now().UTC()
	criteria := make([]pluginresponse.JobCardCriterion, 0, len(payload.Criteria))
	for index, item := range payload.Criteria {
		jdEvidence := append(append([]string{}, []string(item.SupportingJDEvidence)...), []string(item.SupportingClarificationEvidence)...)
		criteria = append(criteria, pluginresponse.JobCardCriterion{
			ID: "criterion-" + stableJobCardID(input.Title, strconv.Itoa(index), item.Label), Label: item.Label,
			Type: item.Type, Weight: int(item.Weight), Description: item.Description, PrimaryStage: item.PrimaryStage,
			VerificationQuestion: item.VerificationQuestion, FollowUpQuestions: []string(item.FollowUpQuestions),
			EvidenceToCapture: []string(item.EvidenceToCapture),
			Anchors:           pluginresponse.JobCardCriterionAnchors{Low: item.Anchor1, Medium: item.Anchor3, High: item.Anchor5},
			JDEvidence:        strings.Join(jdEvidence, "；"), SupportingJDEvidence: []string(item.SupportingJDEvidence),
			SupportingClarificationEvidence: []string(item.SupportingClarificationEvidence), SourceStatus: item.SourceStatus,
			BiasWarning: item.BiasWarning,
		})
	}
	confirmations := make([]pluginresponse.JobCardConfirmation, 0, len(payload.NeedsConfirmation))
	for _, item := range payload.NeedsConfirmation {
		confirmations = append(confirmations, pluginresponse.JobCardConfirmation{Question: item.Question, Reason: item.Reason})
	}
	return pluginresponse.JobCardDraft{
		ID:    "job-card-" + stableJobCardID(input.Title, input.JDText, generatedAt.Format(time.RFC3339Nano)),
		Title: input.Title, Department: input.Department, JDText: input.JDText,
		Clarification: input.Clarification, Owners: owners, Criteria: criteria,
		AnalysisSummary: payload.AssistantSummary,
		RoleAnalysis: pluginresponse.JobCardRoleAnalysis{Mission: payload.RoleAnalysis.Mission,
			NinetyDayOutcome: payload.RoleAnalysis.NinetyDayOutcome, KeySuccessConditions: []string(payload.RoleAnalysis.KeySuccessConditions),
			MainFailureRisks: []string(payload.RoleAnalysis.MainFailureRisks), CriteriaDesignLogic: payload.RoleAnalysis.CriteriaDesignLogic},
		InputUsage: pluginresponse.JobCardInputUsage{JobDescription: payload.InputUsage.JobDescription,
			RecruitmentClarification: payload.InputUsage.RecruitmentClarification,
			CompanyContextFieldsUsed: []string(payload.InputUsage.CompanyContextFieldsUsed),
			InterviewStagesUsed:      []string(payload.InputUsage.InterviewStagesUsed), MissingContext: []string(payload.InputUsage.MissingContext)},
		NeedsConfirmation: confirmations,
		CoverageCheck: pluginresponse.JobCardCoverageCheck{CoveredJDRequirements: []string(payload.CoverageCheck.CoveredJDRequirements),
			UncoveredJDRequirements: []string(payload.CoverageCheck.UncoveredJDRequirements), WeightTotal: int(payload.CoverageCheck.WeightTotal)},
		PromptVersion: prompt.Version, ModelName: modelName, GeneratedAt: generatedAt,
	}, nil
}
