package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
)

type repairingRecruitmentAI struct {
	calls    int
	repaired string
}

type waitingRecruitmentAI struct{}

func (*waitingRecruitmentAI) GenerateJSON(ctx context.Context, _ uint, _, _ string) (string, string, error) {
	<-ctx.Done()
	return "", "fake-qwen", ctx.Err()
}

func (fake *repairingRecruitmentAI) GenerateJSON(_ context.Context, _ uint, _, _ string) (string, string, error) {
	fake.calls++
	if fake.calls == 1 {
		return `{"prompt_version":1}`, "fake-qwen", nil
	}
	return fake.repaired, "fake-qwen", nil
}

func TestGeneratedIntegerAcceptsNumbersAndNumericStrings(t *testing.T) {
	for _, testCase := range []struct {
		name string
		raw  string
		want int
	}{
		{name: "number", raw: `12`, want: 12},
		{name: "numeric string", raw: `"12"`, want: 12},
		{name: "trimmed numeric string", raw: `" 12 "`, want: 12},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var value generatedInteger
			if err := json.Unmarshal([]byte(testCase.raw), &value); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if int(value) != testCase.want {
				t.Fatalf("Unmarshal() = %d, want %d", value, testCase.want)
			}
		})
	}
}

func TestGeneratedIntegerRejectsNonIntegers(t *testing.T) {
	for _, raw := range []string{`1.5`, `"1.5"`, `"one"`, `null`} {
		var value generatedInteger
		if err := json.Unmarshal([]byte(raw), &value); err == nil {
			t.Fatalf("Unmarshal(%s) unexpectedly succeeded", raw)
		}
	}
}

func TestGeneratedStringsAcceptsScalarAndArray(t *testing.T) {
	for _, testCase := range []struct {
		name string
		raw  string
		want []string
	}{
		{name: "scalar", raw: `"尚未提供公司背景"`, want: []string{"尚未提供公司背景"}},
		{name: "array", raw: `["需求澄清", "项目验收"]`, want: []string{"需求澄清", "项目验收"}},
		{name: "null", raw: `null`, want: []string{}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var value generatedStrings
			if err := json.Unmarshal([]byte(testCase.raw), &value); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if len(value) != len(testCase.want) {
				t.Fatalf("Unmarshal() length = %d, want %d", len(value), len(testCase.want))
			}
			for index := range testCase.want {
				if value[index] != testCase.want[index] {
					t.Fatalf("Unmarshal()[%d] = %q, want %q", index, value[index], testCase.want[index])
				}
			}
		})
	}
}

func TestNormalizeGeneratedJobCardPayloadAcceptsCommonRoleAnalysisAliases(t *testing.T) {
	var payload generatedJobCardPayload
	if err := json.Unmarshal([]byte(`{
		"prompt_version":"1",
		"role_analysis":{
			"core_mission":"交付客户可验收的 AI 项目",
			"90_day_outcome":"独立完成一个项目上线",
			"success_conditions":["能把模糊需求变成验收标准"],
			"failure_risks":["只做演示不负责验收"],
			"criteria_design_logic":"从结果与风险反推证据",
			"harmless_extra_field":"ignored"
		},
		"input_usage":{"job_description":"yes","recruitment_clarification":"yes"},
		"criteria":[{"primary_stage":"hr"},{"primary_stage":"business"},{"primary_stage":"hr"}]
	}`), &payload); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	normalizeGeneratedJobCardPayload(&payload)
	if payload.RoleAnalysis.Mission == "" || payload.RoleAnalysis.NinetyDayOutcome == "" ||
		len(payload.RoleAnalysis.KeySuccessConditions) != 1 || len(payload.RoleAnalysis.MainFailureRisks) != 1 {
		t.Fatalf("aliases were not normalized: %#v", payload.RoleAnalysis)
	}
	if payload.InputUsage.JobDescription != "used" || payload.InputUsage.RecruitmentClarification != "used" ||
		len(payload.InputUsage.InterviewStagesUsed) != 2 {
		t.Fatalf("deterministic input usage was not recorded: %#v", payload.InputUsage)
	}
}

func TestNormalizeGeneratedJobCardPayloadAcceptsCommonCriterionAliases(t *testing.T) {
	payload := generatedJobCardPayload{Criteria: []generatedJobCardCriterion{
		{Type: "必须项", PrimaryStage: "HR 一面", SourceStatus: "已确认"},
		{Type: "nice_to_have", PrimaryStage: "business_interview", SourceStatus: "ai_suggested"},
		{Type: "可培养项", PrimaryStage: "终面", SourceStatus: "建议"},
		{Type: "淘汰项", PrimaryStage: "final", SourceStatus: "suggested"},
	}}

	normalizeGeneratedJobCardPayload(&payload)

	wants := []generatedJobCardCriterion{
		{Type: "required", PrimaryStage: "hr", SourceStatus: "confirmed"},
		{Type: "preferred", PrimaryStage: "business", SourceStatus: "suggested"},
		{Type: "trainable", PrimaryStage: "final", SourceStatus: "suggested"},
		{Type: "disqualifier", PrimaryStage: "final", SourceStatus: "suggested"},
	}
	for index, want := range wants {
		got := payload.Criteria[index]
		if got.Type != want.Type || got.PrimaryStage != want.PrimaryStage || got.SourceStatus != want.SourceStatus {
			t.Fatalf("criterion %d aliases = %#v, want %#v", index, got, want)
		}
	}
}

func TestGenerateJobCardRepairsAnInvalidFirstDraft(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "HRBP", 102: "业务负责人", 103: "终面负责人"}})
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
	repaired, err := json.Marshal(map[string]any{
		"assistant_summary": "生成 5 项可复核标准", "prompt_version": 1,
		"role_analysis":      map[string]any{"mission": "交付企业 AI 项目", "ninety_day_outcome": "完成一个项目上线", "key_success_conditions": []string{"需求澄清"}, "main_failure_risks": []string{"只演示不交付"}, "criteria_design_logic": "覆盖结果与风险"},
		"input_usage":        map[string]any{"job_description": "used", "recruitment_clarification": "used", "company_context_fields_used": []string{}, "interview_stages_used": []string{"hr", "business", "final"}, "missing_context": []string{}},
		"needs_confirmation": []any{}, "criteria": criteria,
		"coverage_check": map[string]any{"covered_jd_requirements": []string{"项目交付"}, "uncovered_jd_requirements": []string{}, "weight_total": 100},
	})
	if err != nil {
		t.Fatal(err)
	}
	fake := &repairingRecruitmentAI{repaired: string(repaired)}
	svc.SetAI(fake)
	prompt, err := svc.GetPromptVersion(context.Background(), 10, model.PromptSceneJobCardGeneration)
	if err != nil {
		t.Fatal(err)
	}
	card, err := svc.GenerateJobCard(context.Background(), 10, 20, request.GenerateJobCardRequest{
		ModelID: 77, Title: "FDE 工程师", Department: "解决方案部", JDText: "负责企业 AI 项目交付",
		Clarification: request.JobCardClarificationInput{HiringReason: "缺少交付人员", NinetyDayOutcome: "上线一个项目", KeyScenario: "模糊需求", MustHave: "B 端交付"},
		Owners:        request.JobCardOwnersInput{HR: &request.JobCardOwnerInput{ID: "101"}, Business: &request.JobCardOwnerInput{ID: "102"}, Final: &request.JobCardOwnerInput{ID: "103"}},
		Prompt:        request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err != nil {
		t.Fatalf("GenerateJobCard() error = %v", err)
	}
	if fake.calls != 2 || len(card.Criteria) != 5 {
		t.Fatalf("repair calls = %d, criteria = %d", fake.calls, len(card.Criteria))
	}
}

func TestGenerateJobCardStopsAStalledModelWithActionableMessage(t *testing.T) {
	svc, _ := newRecruitmentTestService(t)
	svc.SetMemberResolver(fakeMemberResolver{members: map[uint]string{101: "HRBP", 102: "业务负责人", 103: "终面负责人"}})
	svc.SetAI(&waitingRecruitmentAI{})
	prompt, err := svc.GetPromptVersion(context.Background(), 10, model.PromptSceneJobCardGeneration)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = svc.GenerateJobCard(ctx, 10, 20, request.GenerateJobCardRequest{
		ModelID: 77, Title: "FDE 工程师", Department: "解决方案部", JDText: "负责企业 AI 项目交付",
		Clarification: request.JobCardClarificationInput{HiringReason: "缺少交付人员", NinetyDayOutcome: "上线一个项目", KeyScenario: "模糊需求", MustHave: "B 端交付"},
		Owners:        request.JobCardOwnersInput{HR: &request.JobCardOwnerInput{ID: "101"}, Business: &request.JobCardOwnerInput{ID: "102"}, Final: &request.JobCardOwnerInput{ID: "103"}},
		Prompt:        request.JobCardPromptInput{Version: prompt.Version, Content: prompt.Content},
	})
	if err == nil || !strings.Contains(err.Error(), "已停止本次等待") || !strings.Contains(err.Error(), "更快的模型") {
		t.Fatalf("GenerateJobCard() timeout error = %v", err)
	}
}
