package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type sequentialResumeAI struct {
	responses []string
	calls     int
}

func (fake *sequentialResumeAI) GenerateJSON(_ context.Context, _ uint, _, _ string) (string, string, error) {
	if fake.calls >= len(fake.responses) {
		return "", "fake-qwen", fmt.Errorf("unexpected AI call %d", fake.calls+1)
	}
	response := fake.responses[fake.calls]
	fake.calls++
	return response, "fake-qwen", nil
}

func validResumeAnalysisForTest() resumeAnalysisPayload {
	return resumeAnalysisPayload{
		CandidateName: "顾晨",
		OverallScore:  4,
		Summary:       "有企业 AI 项目交付证据，仍需面试核实个人贡献。",
		Greeting:      strings.Repeat("您好期待进一步沟通项目交付经验", 5),
	}
}

func TestResumeCriteriaForPromptUsesExplicitCriterionID(t *testing.T) {
	criterion := model.HiringCriterion{Type: model.CriterionRequired, Label: "端到端交付", Weight: 100}
	criterion.ID = 11
	encoded, err := json.Marshal(resumeCriteriaForPrompt([]model.HiringCriterion{criterion}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"criterionId":11`) || strings.Contains(string(encoded), `"ID"`) {
		t.Fatalf("岗位标准 AI 输入 = %s，期望显式 criterionId 且不暴露 GORM ID 字段", encoded)
	}
}

func TestValidateResumeAnalysisRequiresEveryCriterionScore(t *testing.T) {
	payload := validResumeAnalysisForTest()
	payload.CriterionScores = []resumeCriterionPayload{{CriterionID: 11, Score: 4, Reason: "有需求澄清证据"}}
	err := validateResumeAnalysis(&payload, map[uint]struct{}{11: {}, 12: {}})
	if err == nil || !strings.Contains(err.Error(), "每项岗位标准") {
		t.Fatalf("缺少分项评分时 error = %v，期望拒绝不完整结果", err)
	}
}

func TestAnalyzeResumeRepairsIncompleteCriterionScores(t *testing.T) {
	setRecruitmentTestSigningKey(t)
	svc, db := newRecruitmentTestService(t)
	svc.SetFileStore(&fakeContextStore{})
	svc.SetResumeParser(fakeResumeParser{result: resumeParseResult{
		Markdown: "顾晨，4 年企业 AI 项目交付经验。", ProviderType: "fake-parser", ModelName: "fake-docx",
	}})
	job, err := svc.CreateJob(context.Background(), 10, 101, request.CreateJobRequest{
		Title: "FDE 工程师", RawJD: "负责企业 AI 项目交付",
		Criteria: []request.CriterionInput{{Type: model.CriterionRequired, Label: "端到端交付", Weight: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var criterion model.HiringCriterion
	if err := db.Where("criteria_version_id = ?", job.CurrentCriteriaID).First(&criterion).Error; err != nil {
		t.Fatal(err)
	}
	greeting := strings.Repeat("您好期待进一步沟通项目交付经验", 5)
	first := fmt.Sprintf(`{"candidateName":"顾晨","overallScore":4,"summary":"有交付经验","greeting":%q,"criteriaScores":[]}`, greeting)
	repaired := fmt.Sprintf(`{"candidateName":"顾晨","overallScore":4,"summary":"有交付经验，个人责任仍需面试核实","greeting":%q,"criteriaScores":[{"criterionId":%d,"score":4,"reason":"简历体现了项目交付经验"}]}`, greeting, criterion.ID)
	fakeAI := &sequentialResumeAI{responses: []string{first, repaired}}
	svc.SetAI(fakeAI)
	intake, err := svc.ImportResume(context.Background(), 10, 101, request.ImportResumeRequest{
		JobID: job.ID, ModelID: 77, Authorized: true, ParseAuthorized: true,
	}, contextFileHeader(t, "顾晨简历.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", []byte("fake docx")))
	if err != nil {
		t.Fatal(err)
	}
	ready, err := svc.AnalyzeResume(context.Background(), 10, 101, intake.ID, 77, "https://example.test/api")
	if err != nil {
		t.Fatalf("AnalyzeResume() error = %v", err)
	}
	var scores []resumeCriterionPayload
	if err := json.Unmarshal(ready.AICriterionScores, &scores); err != nil {
		t.Fatal(err)
	}
	if fakeAI.calls != 2 || ready.Status != model.ResumeIntakeReady || len(scores) != 1 || scores[0].CriterionID != criterion.ID {
		t.Fatalf("repair calls=%d status=%s scores=%#v", fakeAI.calls, ready.Status, scores)
	}
}
