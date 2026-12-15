package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/response"
)

type fakeMemberResolver struct {
	members map[uint]string
}

type fakeRecruitmentAI struct {
	content     string
	err         error
	seenModelID *uint
	seenPrompt  *string
}

type fakeResumeParser struct {
	result resumeParseResult
	err    error
}

func (f fakeResumeParser) Parse(_ context.Context, _ string) (resumeParseResult, error) {
	return f.result, f.err
}

func (f fakeRecruitmentAI) GenerateJSON(_ context.Context, modelID uint, systemPrompt, _ string) (string, string, error) {
	if f.seenModelID != nil {
		*f.seenModelID = modelID
	}
	if f.seenPrompt != nil {
		*f.seenPrompt = systemPrompt
	}
	return f.content, "fake-model", f.err
}

func (r fakeMemberResolver) List(_ context.Context, _ uint) ([]pluginresponse.MemberOption, error) {
	items := make([]pluginresponse.MemberOption, 0, len(r.members))
	for id, name := range r.members {
		items = append(items, pluginresponse.MemberOption{ID: id, Name: name})
	}
	return items, nil
}

func (r fakeMemberResolver) Resolve(_ context.Context, _ uint, userID uint) (pluginresponse.MemberOption, error) {
	name, ok := r.members[userID]
	if !ok {
		return pluginresponse.MemberOption{}, fmt.Errorf("not a tenant member")
	}
	return pluginresponse.MemberOption{ID: userID, Name: name}, nil
}

func setRecruitmentTestSigningKey(t *testing.T) {
	t.Helper()
	previous := global.GVA_CONFIG.JWT.SigningKey
	global.GVA_CONFIG.JWT.SigningKey = "recruitment-formal-test-signing-key"
	t.Cleanup(func() { global.GVA_CONFIG.JWT.SigningKey = previous })
}

func TestWorkspaceJobSummaryIncludesFormalFunnel(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()

	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师",
		RawJD: "负责企业 AI 项目交付",
		Criteria: []request.CriterionInput{{
			Type:  model.CriterionRequired,
			Label: "端到端交付",
		}},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	if _, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "测试候选人", OwnerID: 101,
	}); err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}

	workspace, err := svc.ListWorkspace(ctx, 10, request.WorkspaceQuery{})
	if err != nil {
		t.Fatalf("ListWorkspace() error: %v", err)
	}
	raw, err := json.Marshal(workspace)
	if err != nil {
		t.Fatalf("marshal workspace: %v", err)
	}
	if !strings.Contains(string(raw), `"funnel"`) {
		t.Fatalf("formal workspace JSON missing funnel: %s", raw)
	}
}

func TestPauseAndResumeJobPreservesCandidatesAndBlocksNewIntake(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	ctx := context.Background()

	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 项目交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "结果交付"}},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	if _, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "已在流程中的候选人", OwnerID: 101,
	}); err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}

	paused, err := svc.UpdateJobStatus(ctx, 10, 101, request.UpdateJobStatusRequest{
		JobID: job.ID, Status: model.JobStatusPaused, ExpectedStatus: model.JobStatusRecruiting,
	})
	if err != nil {
		t.Fatalf("UpdateJobStatus(pause) error: %v", err)
	}
	if paused.Status != model.JobStatusPaused {
		t.Fatalf("paused status = %q, want %q", paused.Status, model.JobStatusPaused)
	}
	if _, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "暂停后新增", OwnerID: 101,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("CreateApplication() while paused error = %v, want ErrConflict", err)
	}

	workspace, err := svc.ListWorkspace(ctx, 10, request.WorkspaceQuery{})
	if err != nil {
		t.Fatalf("ListWorkspace() error: %v", err)
	}
	if len(workspace.Jobs) != 1 || workspace.Jobs[0].Status != model.JobStatusPaused || workspace.Jobs[0].ApplicationCount != 1 {
		t.Fatalf("paused workspace did not preserve job and candidate: %+v", workspace.Jobs)
	}

	resumed, err := svc.UpdateJobStatus(ctx, 10, 101, request.UpdateJobStatusRequest{
		JobID: job.ID, Status: model.JobStatusRecruiting, ExpectedStatus: model.JobStatusPaused,
	})
	if err != nil {
		t.Fatalf("UpdateJobStatus(resume) error: %v", err)
	}
	if resumed.Status != model.JobStatusRecruiting {
		t.Fatalf("resumed status = %q, want %q", resumed.Status, model.JobStatusRecruiting)
	}
	if _, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "恢复后新增", OwnerID: 101,
	}); err != nil {
		t.Fatalf("CreateApplication() after resume error: %v", err)
	}

	var events int64
	if err := db.Model(&model.AuditEvent{}).
		Where("job_id = ? AND event_type = ?", job.ID, "job_status_changed").
		Count(&events).Error; err != nil {
		t.Fatalf("count job status events: %v", err)
	}
	if events != 2 {
		t.Fatalf("job status event count = %d, want 2", events)
	}
}

func TestSuggestStageAssessmentUsesSelectedModelAndEditablePrompt(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 项目交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "结果交付", VerificationQuestion: "讲一次真实交付"}},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	application, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "测试候选人", OwnerID: 101})
	if err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}
	var criterion model.HiringCriterion
	if err := db.Where("criteria_version_id = ?", job.CurrentCriteriaID).First(&criterion).Error; err != nil {
		t.Fatalf("load criterion: %v", err)
	}
	prompt, err := svc.GetPromptVersion(ctx, 10, model.PromptSceneInterviewAssessment)
	if err != nil {
		t.Fatalf("GetPromptVersion() error: %v", err)
	}
	seenModelID := uint(0)
	svc.ai = fakeRecruitmentAI{seenModelID: &seenModelID, content: fmt.Sprintf(`{
		"summary":"有交付证据，但验收口径仍需追问。",
		"decision":"hold",
		"criterionScores":[{"criterionId":%d,"score":3,"note":"能描述交付过程，结果证据不足"}],
		"followUpQuestions":["客户如何确认最终结果？"]
	}`, criterion.ID)}
	result, err := svc.SuggestStageAssessment(ctx, 10, 101, request.SuggestStageAssessmentRequest{
		ApplicationID: application.Application.ID, ExpectedStage: application.Application.Stage,
		ModelID: 88, Prompt: request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err != nil {
		t.Fatalf("SuggestStageAssessment() error: %v", err)
	}
	if seenModelID != 88 || result.ModelID != 88 || result.Decision != model.DecisionHold || len(result.CriterionScores) != 1 {
		t.Fatalf("unexpected result: %+v model=%d", result, seenModelID)
	}
	if result.ID == 0 || result.TotalScore != 3 {
		t.Fatalf("AI assessment was not persisted with score: %+v", result)
	}
	dossier, err := svc.GetCandidateDossier(ctx, 10, application.Application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(dossier.AIAssessments) != 1 || len(dossier.Assessments) != 0 || dossier.AIAssessments[0].ModelName != "fake-model" || dossier.AIAssessments[0].SuggestedDecision != model.DecisionHold {
		t.Fatalf("persisted AI assessments = %#v", dossier.AIAssessments)
	}
}

func TestWorkspaceJobSummaryIncludesStageOwners(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	if _, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title:    "AI 产品经理",
		RawJD:    "负责 AI 产品交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "结果定义"}},
	}); err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	workspace, err := svc.ListWorkspace(ctx, 10, request.WorkspaceQuery{})
	if err != nil {
		t.Fatalf("ListWorkspace() error: %v", err)
	}
	raw, err := json.Marshal(workspace)
	if err != nil {
		t.Fatalf("marshal workspace: %v", err)
	}
	if !strings.Contains(string(raw), `"stageOwners":[]`) {
		t.Fatalf("formal workspace JSON must encode missing stage owners as an empty array: %s", raw)
	}
}

func TestExplicitOptionalCriterionRemainsOptionalAfterCreate(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	ctx := context.Background()
	optional := false
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 项目交付",
		Criteria: []request.CriterionInput{{
			Type: model.CriterionRequired, Label: "需求澄清", Weight: 100, MustScore: &optional,
		}},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "测试候选人", OwnerID: 101,
	})
	if err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}
	if task.Criteria[0].Criterion.MustScore {
		t.Fatal("explicit mustScore=false was persisted as true")
	}
}

func TestGenerateJobCardUsesStructuredAIOutput(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{
		101: "HRBP", 102: "业务负责人", 103: "终面负责人",
	}})
	criteria := make([]map[string]any, 0, 5)
	for index := 0; index < 5; index++ {
		criteria = append(criteria, map[string]any{
			"label": fmt.Sprintf("标准 %d", index+1), "type": "required", "description": "与岗位结果直接相关",
			"supporting_jd_evidence": []string{"负责企业 AI 项目交付"}, "supporting_clarification_evidence": []string{"入职 90 天完成上线"},
			"source_status": "confirmed", "weight": 20, "primary_stage": []string{"hr", "business", "final"}[index%3],
			"verification_question": "请说明一次真实经历", "follow_up_questions": []string{"你做了什么？", "结果如何验证？"},
			"evidence_to_capture": []string{"个人责任和结果数据"}, "anchor_1": "没有有效证据", "anchor_3": "能完成岗位工作",
			"anchor_5": "能在复杂场景稳定复现", "bias_warning": "不用主观印象代替证据",
		})
	}
	payload, err := json.Marshal(map[string]any{
		"assistant_summary": "生成 5 项可复核标准", "prompt_version": 1,
		"role_analysis":      map[string]any{"mission": "交付企业 AI 项目", "ninety_day_outcome": "完成一个项目上线", "key_success_conditions": []string{"需求澄清"}, "main_failure_risks": []string{"只演示不交付"}, "criteria_design_logic": "覆盖结果与风险"},
		"input_usage":        map[string]any{"job_description": "used", "recruitment_clarification": "used", "company_context_fields_used": []string{}, "interview_stages_used": []string{"hr", "business", "final"}, "missing_context": []string{"company_context"}},
		"needs_confirmation": []any{}, "criteria": criteria,
		"coverage_check": map[string]any{"covered_jd_requirements": []string{"项目交付"}, "uncovered_jd_requirements": []string{}, "weight_total": 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	svc.SetAI(fakeRecruitmentAI{content: string(payload)})
	ctx := context.Background()
	prompt, err := svc.GetPromptVersion(ctx, 10, model.PromptSceneJobCardGeneration)
	if err != nil {
		t.Fatal(err)
	}
	card, err := svc.GenerateJobCard(ctx, 10, 20, request.GenerateJobCardRequest{
		ModelID: 77,
		Title:   "FDE 工程师", Department: "解决方案部", JDText: "负责企业 AI 项目交付",
		Clarification: request.JobCardClarificationInput{HiringReason: "缺少交付人员", NinetyDayOutcome: "上线一个项目", KeyScenario: "模糊需求", MustHave: "B 端交付"},
		Owners:        request.JobCardOwnersInput{HR: &request.JobCardOwnerInput{ID: "101"}, Business: &request.JobCardOwnerInput{ID: "102"}, Final: &request.JobCardOwnerInput{ID: "103"}},
		Prompt:        request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err != nil {
		t.Fatalf("GenerateJobCard() error: %v", err)
	}
	if len(card.Criteria) != 5 || card.ModelName != "fake-model" || card.PromptVersion != prompt.Version {
		t.Fatalf("generated card = criteria %d model %q prompt %d", len(card.Criteria), card.ModelName, card.PromptVersion)
	}
	if card.Owners.Business == nil || card.Owners.Business.Name != "业务负责人" {
		t.Fatalf("owner was not resolved from tenant membership: %#v", card.Owners.Business)
	}
}

func TestPrefillClarificationUsesSelectedModelAndReturnsEditableAnswers(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	seenModelID := uint(0)
	svc.SetAI(fakeRecruitmentAI{seenModelID: &seenModelID, content: `{
		"title":"FDE 工程师",
		"department":"解决方案部",
		"clarification":{
			"hiringReason":"交付需求增长，缺少能独立推进的负责人",
			"ninetyDayOutcome":"独立完成一个企业 AI 项目的上线验收",
			"keyScenario":"在需求模糊和多方目标不一致时推进交付",
			"mustHave":"复杂 B 端项目交付与跨团队推进",
			"trainableAndBonus":"AI 平台的具体使用经验可培养",
			"disqualifiers":"无法说清个人责任和结果证据"
		},
		"uncertainties":["还需人工确认具体验收指标"]
	}`})
	prompt, err := svc.GetPromptVersion(context.Background(), 10, model.PromptSceneClarificationPrefill)
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.PrefillClarification(context.Background(), 10, request.PrefillClarificationRequest{
		ModelID: 88,
		JDText:  "岗位名称：FDE 工程师\n负责企业 AI 项目需求澄清、交付和验收。",
		Prompt:  request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err != nil {
		t.Fatalf("PrefillClarification() error: %v", err)
	}
	if seenModelID != 88 || result.ModelID != 88 || result.ModelName != "fake-model" {
		t.Fatalf("selected model was not preserved: seen=%d result=%+v", seenModelID, result)
	}
	if result.Clarification.NinetyDayOutcome == "" || len(result.Uncertainties) != 1 {
		t.Fatalf("AI prefill is incomplete: %+v", result)
	}
}

func TestPrefillClarificationAcceptsQwenStringArrays(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	seenPrompt := ""
	svc.SetAI(fakeRecruitmentAI{seenPrompt: &seenPrompt, content: `{
		"title":"FDE 工程师",
		"department":"解决方案部",
		"clarification":{
			"hiringReason":"补齐企业 AI 交付负责人",
			"ninetyDayOutcome":"独立完成一个项目的上线验收",
			"keyScenario":"需求模糊且多方目标不一致",
			"mustHave":["复杂 B 端项目交付", "跨团队推进"],
			"trainableAndBonus":["具体 AI 平台使用经验", "零售行业经验"],
			"disqualifiers":["无法说清个人责任", "没有结果证据"]
		},
		"uncertainties":"具体业务验收指标仍需人工确认"
	}`})
	prompt, err := svc.GetPromptVersion(context.Background(), 10, model.PromptSceneClarificationPrefill)
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.PrefillClarification(context.Background(), 10, request.PrefillClarificationRequest{
		ModelID: 88,
		JDText:  "岗位名称：FDE 工程师\n负责企业 AI 项目需求澄清、交付和验收。",
		Prompt:  request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err != nil {
		t.Fatalf("PrefillClarification() error: %v", err)
	}
	if result.Clarification.MustHave != "复杂 B 端项目交付；跨团队推进" {
		t.Fatalf("must-have array was not normalized: %q", result.Clarification.MustHave)
	}
	if result.Clarification.TrainableAndBonus != "具体 AI 平台使用经验；零售行业经验" {
		t.Fatalf("trainable array was not normalized: %q", result.Clarification.TrainableAndBonus)
	}
	if result.Clarification.Disqualifiers != "无法说清个人责任；没有结果证据" {
		t.Fatalf("disqualifier array was not normalized: %q", result.Clarification.Disqualifiers)
	}
	if len(result.Uncertainties) != 1 || result.Uncertainties[0] != "具体业务验收指标仍需人工确认" {
		t.Fatalf("uncertainty string was not normalized: %#v", result.Uncertainties)
	}
	if !strings.Contains(seenPrompt, "mustHave 等六个澄清字段必须是 JSON 字符串") {
		t.Fatalf("stable output contract was not appended to the editable prompt: %q", seenPrompt)
	}
}

func TestPrefillClarificationDoesNotExposeJSONDecoderDetails(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetAI(fakeRecruitmentAI{content: `{
		"title":"FDE 工程师",
		"department":"解决方案部",
		"clarification":{
			"hiringReason":123,
			"ninetyDayOutcome":"独立完成一个项目的上线验收",
			"keyScenario":"需求模糊且多方目标不一致",
			"mustHave":"复杂 B 端项目交付",
			"trainableAndBonus":"具体 AI 平台使用经验",
			"disqualifiers":"无法说清个人责任"
		},
		"uncertainties":[]
	}`})
	prompt, err := svc.GetPromptVersion(context.Background(), 10, model.PromptSceneClarificationPrefill)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.PrefillClarification(context.Background(), 10, request.PrefillClarificationRequest{
		ModelID: 88,
		JDText:  "岗位名称：FDE 工程师",
		Prompt:  request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err == nil {
		t.Fatal("PrefillClarification() error = nil, want invalid AI output")
	}
	if strings.Contains(err.Error(), "cannot unmarshal") || strings.Contains(err.Error(), "Go struct field") {
		t.Fatalf("low-level decoder error was exposed: %v", err)
	}
}

func TestSubmitStageAssessmentArchivesScoresAndAdvances(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "招聘负责人", 102: "HRBP"}})
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 交付",
		Criteria: []request.CriterionInput{
			{Type: model.CriterionRequired, Label: "结果定义", Weight: 60},
			{Type: model.CriterionPreferred, Label: "客户沟通", Weight: 40},
		},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	if err := db.Create(&model.JobStageOwner{
		OrgID: 10, JobID: job.ID, Stage: model.StageHRInterview, UserID: 102, UserName: "HRBP",
	}).Error; err != nil {
		t.Fatalf("create HR owner: %v", err)
	}
	if err := db.Create(&model.JobStageOwner{
		OrgID: 10, JobID: job.ID, Stage: model.StageBusinessInterview, UserID: 102, UserName: "HRBP",
	}).Error; err != nil {
		t.Fatalf("create business owner: %v", err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "测试候选人", OwnerID: 101, OwnerName: "招聘负责人",
	})
	if err != nil {
		t.Fatalf("CreateApplication() error: %v", err)
	}
	nextDue := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	dossier, err := svc.SubmitStageAssessment(ctx, 10, 20, 101, request.SubmitStageAssessmentRequest{
		ApplicationID: task.Application.ID, ExpectedStage: model.StageResumeScreening,
		ExpectedVersion: task.Application.Version, OverallNote: "交付证据完整，进入 HR 一面",
		Decision: model.DecisionAdvance, NextDueAt: &nextDue,
		Scores: []request.CriterionScoreInput{
			{CriterionID: task.Criteria[0].Criterion.ID, Score: 5, Note: "能说明结果与回读"},
			{CriterionID: task.Criteria[1].Criterion.ID, Score: 4, Note: "客户沟通有案例"},
		},
	})
	if err != nil {
		t.Fatalf("SubmitStageAssessment() error: %v", err)
	}
	if dossier.Application.Stage != model.StageHRInterview || dossier.Application.OwnerID != 102 || dossier.Application.OwnerName != "HRBP" {
		t.Fatalf("application after assessment = stage %q owner %d/%q", dossier.Application.Stage, dossier.Application.OwnerID, dossier.Application.OwnerName)
	}
	if len(dossier.Assessments) != 1 || len(dossier.Assessments[0].Scores) != 2 {
		t.Fatalf("assessments = %#v", dossier.Assessments)
	}
	if dossier.Assessments[0].TotalScore != 4.6 {
		t.Fatalf("total score = %v, want 4.6", dossier.Assessments[0].TotalScore)
	}
	if dossier.Assessments[0].EvaluatorName != "招聘负责人" || dossier.Assessments[0].Decision != model.DecisionAdvance {
		t.Fatalf("human evaluator/decision snapshot = %#v", dossier.Assessments[0])
	}
	advanced, err := svc.SubmitStageAssessment(ctx, 10, 20, 101, request.SubmitStageAssessmentRequest{
		ApplicationID: dossier.Application.ID, ExpectedStage: model.StageHRInterview,
		ExpectedVersion: dossier.Application.Version,
		Decision:        model.DecisionAdvance, NextDueAt: &nextDue,
	})
	if err != nil || advanced.Application.Stage != model.StageBusinessInterview {
		t.Fatalf("optional HR evidence should not block transition = stage %s err %v", advanced.Application.Stage, err)
	}
	if len(advanced.Assessments) != 2 || advanced.Assessments[0].ScoreCount != 0 || advanced.Assessments[0].OverallNote != "" {
		t.Fatalf("optional empty assessment was not preserved distinctly: %#v", advanced.Assessments)
	}
}

func TestClarifyJobPersistsPromptSnapshotAndStructuredDraft(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetAI(fakeRecruitmentAI{content: `{
		"assistantText":"我先把岗位目标收拢成一版 JD。",
		"phase":"jd",
		"title":"FDE 工程师",
		"department":"解决方案部",
		"rawJd":"负责企业 AI 项目的需求澄清、交付与结果回读。",
		"criteria":[]
	}`})
	ctx := context.Background()
	prompt, err := svc.CreatePromptVersion(ctx, 10, 101, request.CreatePromptVersionRequest{
		Scene: model.PromptSceneJobClarification, Content: "只根据用户需求生成结构化岗位草稿",
	})
	if err != nil {
		t.Fatalf("CreatePromptVersion() error: %v", err)
	}
	result, err := svc.ClarifyJob(ctx, 10, 101, request.ClarifyJobRequest{
		ModelID: 77,
		Phase:   model.ClarificationPhaseIntake,
		Message: "我要招一个能驻场、懂业务、能独立交付 AI 项目的人",
	})
	if err != nil {
		t.Fatalf("ClarifyJob() error: %v", err)
	}
	if result.Session.Title != "FDE 工程师" || result.Session.RawJD == "" {
		t.Fatalf("clarification session = %#v", result.Session)
	}
	if result.PromptVersion.ID != prompt.ID || result.ModelName != "fake-model" {
		t.Fatalf("prompt/model snapshot = prompt %d model %q", result.PromptVersion.ID, result.ModelName)
	}
	if len(result.Turns) != 2 || result.Turns[0].Role != "user" || result.Turns[1].Role != "assistant" {
		t.Fatalf("turns = %#v", result.Turns)
	}
}

func TestClarifyJobDoesNotPersistPartialTurnWhenAIFails(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	svc.SetAI(fakeRecruitmentAI{err: errors.New("model unavailable")})

	_, err := svc.ClarifyJob(context.Background(), 10, 101, request.ClarifyJobRequest{
		ModelID: 77,
		Phase:   model.ClarificationPhaseIntake,
		Message: "这是一段真实岗位 JD",
	})
	if err == nil {
		t.Fatal("ClarifyJob() error = nil, want AI failure")
	}

	var sessionCount int64
	if err := db.Model(&model.JobClarificationSession{}).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count clarification sessions: %v", err)
	}
	var turnCount int64
	if err := db.Model(&model.JobClarificationTurn{}).Count(&turnCount).Error; err != nil {
		t.Fatalf("count clarification turns: %v", err)
	}
	if sessionCount != 0 || turnCount != 0 {
		t.Fatalf("AI failure persisted partial data: sessions=%d turns=%d", sessionCount, turnCount)
	}

	svc.SetAI(fakeRecruitmentAI{content: `{
		"assistantText":"我已经整理成一版岗位 JD。",
		"phase":"jd",
		"title":"FDE 工程师",
		"department":"解决方案部",
		"rawJd":"负责企业 AI 项目的需求澄清、交付和结果回读。",
		"criteria":[]
	}`})
	result, err := svc.ClarifyJob(context.Background(), 10, 101, request.ClarifyJobRequest{
		ModelID: 77,
		Phase:   model.ClarificationPhaseIntake,
		Message: "这是一段真实岗位 JD",
	})
	if err != nil {
		t.Fatalf("ClarifyJob() retry error: %v", err)
	}
	if len(result.Turns) != 2 || result.Turns[0].Role != "user" || result.Turns[1].Role != "assistant" {
		t.Fatalf("ClarifyJob() retry turns = %#v, want one complete pair", result.Turns)
	}
	if err := db.Model(&model.JobClarificationSession{}).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count sessions after retry: %v", err)
	}
	if err := db.Model(&model.JobClarificationTurn{}).Count(&turnCount).Error; err != nil {
		t.Fatalf("count turns after retry: %v", err)
	}
	if sessionCount != 1 || turnCount != 2 {
		t.Fatalf("retry persisted unexpected data: sessions=%d turns=%d", sessionCount, turnCount)
	}

	svc.SetAI(fakeRecruitmentAI{err: errors.New("model unavailable again")})
	_, err = svc.ClarifyJob(context.Background(), 10, 101, request.ClarifyJobRequest{
		ModelID:   77,
		SessionID: &result.Session.ID,
		Phase:     model.ClarificationPhaseJD,
		Message:   "请再补充客户沟通要求",
	})
	if err == nil {
		t.Fatal("ClarifyJob() existing-session error = nil, want AI failure")
	}
	if err := db.Model(&model.JobClarificationSession{}).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count sessions after existing-session failure: %v", err)
	}
	if err := db.Model(&model.JobClarificationTurn{}).Count(&turnCount).Error; err != nil {
		t.Fatalf("count turns after existing-session failure: %v", err)
	}
	if sessionCount != 1 || turnCount != 2 {
		t.Fatalf("existing-session failure persisted partial data: sessions=%d turns=%d", sessionCount, turnCount)
	}
}

func TestAnalyzeAndConfirmResumeCreatesOneApplicationWithOriginalFile(t *testing.T) {
	setRecruitmentTestSigningKey(t)
	svc, db := newRecruitmentTestService(t)
	svc.SetFileStore(&fakeContextStore{})
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "招聘负责人"}})
	svc.SetResumeParser(fakeResumeParser{result: resumeParseResult{
		Markdown: "# 张三\n现任星辰科技 FDE 工程师，有企业 AI 项目交付经验。", ProviderType: "fake-parser", ModelName: "fake-ocr",
	}})
	svc.SetAI(fakeRecruitmentAI{content: `{
		"candidateName":"张三",
		"currentCompany":"星辰科技",
		"currentTitle":"FDE 工程师",
		"overallScore":4.3,
		"summary":"有企业 AI 项目端到端交付经验，建议进入一面验证驻场能力。",
		"greeting":"你好，我们正在招聘企业 AI 项目 FDE 工程师，留意到你在星辰科技的端到端交付经历与岗位很匹配，想邀请你聊聊驻场交付和复杂客户需求落地的实践。",
		"criteriaScores":[{"criterionId":3,"score":4,"reason":"有可回读的交付经历"}]
	}`})
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "端到端交付", Weight: 100}},
	})
	if err != nil {
		t.Fatalf("CreateJob() error: %v", err)
	}
	if err := db.Create(&model.JobStageOwner{OrgID: 10, JobID: job.ID, Stage: model.StageResumeScreening, UserID: 101, UserName: "招聘负责人"}).Error; err != nil {
		t.Fatalf("create owner: %v", err)
	}
	file := contextFileHeader(t, "张三简历.pdf", "application/pdf", []byte("%PDF-1.7 fake resume"))
	intake, err := svc.ImportResume(ctx, 10, 101, request.ImportResumeRequest{
		JobID: job.ID, ModelID: 77, Authorized: true, ParseAuthorized: true,
	}, file)
	if err != nil {
		t.Fatalf("ImportResume() error: %v", err)
	}
	ready, err := svc.AnalyzeResume(ctx, 10, 101, intake.ID, 77, "https://example.test/api")
	if err != nil {
		t.Fatalf("AnalyzeResume() error: %v", err)
	}
	if ready.Status != model.ResumeIntakeReady || ready.AIOverallScore == nil || *ready.AIOverallScore != 4.3 {
		t.Fatalf("ready intake = %#v", ready)
	}
	if countChineseRunes(ready.Greeting) < 50 || countChineseRunes(ready.Greeting) > 100 {
		t.Fatalf("greeting length = %d, want 50..100", countChineseRunes(ready.Greeting))
	}

	dossier, err := svc.ConfirmResumeIntake(ctx, 10, 20, 101, request.ConfirmResumeIntakeRequest{
		IntakeID: ready.ID, CandidateName: ready.CandidateName, CurrentCompany: ready.CurrentCompany,
		CurrentTitle: ready.CurrentTitle, Source: "简历导入", Greeting: ready.Greeting,
	})
	if err != nil {
		t.Fatalf("ConfirmResumeIntake() error: %v", err)
	}
	if dossier.Application.Stage != model.StageResumeScreening || dossier.Application.OwnerID != 101 || len(dossier.Assets) != 1 || dossier.Assets[0].Type != model.AssetResume {
		t.Fatalf("confirmed dossier = %#v", dossier)
	}
	if dossier.ResumeAnalysis == nil || dossier.ResumeAnalysis.Greeting != ready.Greeting {
		t.Fatalf("confirmed greeting was not archived: %#v", dossier.ResumeAnalysis)
	}
	second, err := svc.ConfirmResumeIntake(ctx, 10, 20, 101, request.ConfirmResumeIntakeRequest{IntakeID: ready.ID, CandidateName: "张三"})
	if err != nil || second.Application.ID != dossier.Application.ID {
		t.Fatalf("idempotent confirm = id %d err %v, want %d", second.Application.ID, err, dossier.Application.ID)
	}
	var applicationCount int64
	if err := db.Model(&model.Application{}).Where("org_id = ? AND job_id = ?", 10, job.ID).Count(&applicationCount).Error; err != nil || applicationCount != 1 {
		t.Fatalf("application count = %d err %v, want 1", applicationCount, err)
	}
}

func TestAnalyzeResumeFailureDoesNotInventZeroScore(t *testing.T) {
	setRecruitmentTestSigningKey(t)
	svc, _ := newRecruitmentTestService(t)
	svc.SetFileStore(&fakeContextStore{})
	svc.SetResumeParser(fakeResumeParser{err: fmt.Errorf("parser unavailable")})
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	intake, err := svc.ImportResume(ctx, 10, 101, request.ImportResumeRequest{JobID: job.ID, ModelID: 77, Authorized: true, ParseAuthorized: true}, contextFileHeader(t, "resume.pdf", "application/pdf", []byte("%PDF")))
	if err != nil {
		t.Fatal(err)
	}
	failed, err := svc.AnalyzeResume(ctx, 10, 101, intake.ID, 77, "https://example.test/api")
	if err == nil || failed.Status != model.ResumeIntakeFailed || failed.AIOverallScore != nil || failed.ErrorMessage == "" {
		t.Fatalf("failed analysis = %#v err %v", failed, err)
	}
}

func TestSignedResumeReadOnlyWorksDuringProcessingWindow(t *testing.T) {
	setRecruitmentTestSigningKey(t)
	svc, db := newRecruitmentTestService(t)
	svc.SetFileStore(newPrivateContextStoreAt(t.TempDir()))
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	intake, err := svc.ImportResume(ctx, 10, 101, request.ImportResumeRequest{
		JobID: job.ID, ModelID: 77, Authorized: true, ParseAuthorized: true,
	}, contextFileHeader(t, "resume.pdf", "application/pdf", []byte("%PDF signed access")))
	if err != nil {
		t.Fatal(err)
	}
	token, err := signResumeParseToken(resumeParseToken{IntakeID: intake.ID, OrgID: 10, Expires: time.Now().Add(time.Minute).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.OpenResumeIntakeForParsing(ctx, token); err == nil {
		t.Fatal("uploaded resume must not be readable before processing starts")
	}
	if err := db.Model(&model.ResumeIntake{}).Where("id = ?", intake.ID).Update("status", model.ResumeIntakeProcessing).Error; err != nil {
		t.Fatal(err)
	}
	opened, file, err := svc.OpenResumeIntakeForParsing(ctx, token)
	if err != nil {
		t.Fatalf("processing resume read error: %v", err)
	}
	defer file.Close()
	if opened.ID != intake.ID {
		t.Fatalf("opened intake = %d, want %d", opened.ID, intake.ID)
	}
}

func TestSavingJobDraftTwiceReplacesStageOwnerConfiguration(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "初筛", 102: "HR", 103: "业务", 104: "终面", 105: "录取"}})
	ctx := context.Background()
	owners := []request.StageOwnerInput{
		{Stage: model.StageResumeScreening, UserID: 101},
		{Stage: model.StageHRInterview, UserID: 102},
		{Stage: model.StageBusinessInterview, UserID: 103},
		{Stage: model.StageFinalInterview, UserID: 104},
		{Stage: model.StageFinalDecision, UserID: 105},
	}
	first, err := svc.SaveJobDraft(ctx, 10, 20, 101, request.SaveJobDraftRequest{
		Title: "FDE 工程师", RawJD: "负责 AI 交付", TargetHeadcount: 1, HasFinalInterview: true, StageOwners: owners,
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "端到端交付", Weight: 100}},
	})
	if err != nil {
		t.Fatalf("first SaveJobDraft() error: %v", err)
	}
	owners[1].UserID = 105
	if _, err := svc.SaveJobDraft(ctx, 10, 20, 101, request.SaveJobDraftRequest{
		JobID: &first.Job.ID, SessionID: &first.Session.ID, Title: first.Job.Title, RawJD: first.Job.RawJD,
		TargetHeadcount: 1, HasFinalInterview: true, StageOwners: owners,
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "端到端交付", Weight: 100}},
	}); err != nil {
		t.Fatalf("second SaveJobDraft() error: %v", err)
	}
	var stored []model.JobStageOwner
	if err := db.Where("org_id = ? AND job_id = ?", 10, first.Job.ID).Find(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if len(stored) != 5 {
		t.Fatalf("active stage owner count = %d, want 5", len(stored))
	}
	board, err := svc.GetJobBoard(ctx, 10, first.Job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if board.ClarificationSession == nil || board.ClarificationSession.ID != first.Session.ID || !strings.Contains(string(board.ClarificationSession.CriteriaDraft), "端到端交付") {
		t.Fatalf("saved clarification draft was not readable: %#v", board.ClarificationSession)
	}
}

func TestHoldAssessmentCanBeFollowedByAnotherAssessmentInSameStage(t *testing.T) {
	svc, db := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "招聘负责人", 102: "HRBP"}})
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付", Weight: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.JobStageOwner{OrgID: 10, JobID: job.ID, Stage: model.StageHRInterview, UserID: 102, UserName: "HRBP"}).Error; err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{JobID: job.ID, CandidateName: "张三", OwnerID: 101})
	if err != nil {
		t.Fatal(err)
	}
	score := request.CriterionScoreInput{CriterionID: task.Criteria[0].Criterion.ID, Score: 4, Note: "有交付事实"}
	held, err := svc.SubmitStageAssessment(ctx, 10, 20, 101, request.SubmitStageAssessmentRequest{
		ApplicationID: task.Application.ID, ExpectedStage: model.StageResumeScreening, ExpectedVersion: 1,
		OverallNote: "先暂缓，补充交付证据", Scores: []request.CriterionScoreInput{score}, Decision: model.DecisionHold,
	})
	if err != nil {
		t.Fatal(err)
	}
	advanced, err := svc.SubmitStageAssessment(ctx, 10, 20, 101, request.SubmitStageAssessmentRequest{
		ApplicationID: task.Application.ID, ExpectedStage: model.StageResumeScreening, ExpectedVersion: held.Application.Version,
		OverallNote: "证据已补齐，进入 HR 一面", Scores: []request.CriterionScoreInput{score}, Decision: model.DecisionAdvance,
	})
	if err != nil {
		t.Fatalf("second same-stage assessment error: %v", err)
	}
	if advanced.Application.Stage != model.StageHRInterview || len(advanced.Assessments) != 2 {
		t.Fatalf("advanced dossier = stage %s assessments %d", advanced.Application.Stage, len(advanced.Assessments))
	}
}

func TestTerminatedCandidateRemainsVisibleOnJobBoard(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "招聘负责人"}})
	ctx := context.Background()
	job, err := svc.CreateJob(ctx, 10, 101, request.CreateJobRequest{
		Title: "FDE", RawJD: "JD", Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "交付", Weight: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateApplication(ctx, 10, 101, request.CreateApplicationRequest{
		JobID: job.ID, CandidateName: "终止流程候选人", OwnerID: 101, OwnerName: "招聘负责人",
	})
	if err != nil {
		t.Fatal(err)
	}
	ended, err := svc.SubmitStageAssessment(ctx, 10, 20, 101, request.SubmitStageAssessmentRequest{
		ApplicationID: task.Application.ID, ExpectedStage: model.StageResumeScreening,
		ExpectedVersion: task.Application.Version, Decision: model.DecisionTerminate,
	})
	if err != nil {
		t.Fatal(err)
	}
	if ended.Application.Stage != model.StageEnded || ended.Application.FinalOutcome != model.OutcomeTerminated {
		t.Fatalf("terminated application = stage %s outcome %s", ended.Application.Stage, ended.Application.FinalOutcome)
	}
	board, err := svc.GetJobBoard(ctx, 10, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Candidates) != 1 || board.Candidates[0].FinalOutcome != model.OutcomeTerminated {
		t.Fatalf("terminated candidate disappeared from board: %#v", board.Candidates)
	}
}
