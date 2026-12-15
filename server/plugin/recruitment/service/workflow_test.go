package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
)

func TestNextStage(t *testing.T) {
	tests := []struct {
		name              string
		stage             model.ApplicationStage
		decision          model.DecisionType
		hasFinalInterview bool
		wantStage         model.ApplicationStage
		wantOutcome       model.FinalOutcome
		wantError         bool
	}{
		{
			name: "resume advances to HR interview", stage: model.StageResumeScreening,
			decision: model.DecisionAdvance, wantStage: model.StageHRInterview,
		},
		{
			name: "business interview skips optional final", stage: model.StageBusinessInterview,
			decision: model.DecisionAdvance, wantStage: model.StageFinalDecision,
		},
		{
			name: "business interview enters configured final", stage: model.StageBusinessInterview,
			decision: model.DecisionAdvance, hasFinalInterview: true, wantStage: model.StageFinalInterview,
		},
		{
			name: "hold stays on current task", stage: model.StageHRInterview,
			decision: model.DecisionHold, wantStage: model.StageHRInterview,
		},
		{
			name: "reject ends application", stage: model.StageBusinessInterview,
			decision: model.DecisionReject, wantStage: model.StageEnded, wantOutcome: model.OutcomeRejected,
		},
		{
			name: "terminate ends any interview stage", stage: model.StageHRInterview,
			decision: model.DecisionTerminate, wantStage: model.StageEnded, wantOutcome: model.OutcomeTerminated,
		},
		{
			name: "offer intent only final decision", stage: model.StageFinalDecision,
			decision: model.DecisionOfferIntent, wantStage: model.StageEnded, wantOutcome: model.OutcomeOfferIntent,
		},
		{
			name: "cannot offer during HR interview", stage: model.StageHRInterview,
			decision: model.DecisionOfferIntent, wantError: true,
		},
		{
			name: "ended cannot transition", stage: model.StageEnded,
			decision: model.DecisionAdvance, wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stage, outcome, err := NextStage(tt.stage, tt.decision, tt.hasFinalInterview)
			if tt.wantError {
				if err == nil {
					t.Fatal("NextStage() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("NextStage() unexpected error: %v", err)
			}
			if stage != tt.wantStage || outcome != tt.wantOutcome {
				t.Fatalf("NextStage() = (%q, %q), want (%q, %q)", stage, outcome, tt.wantStage, tt.wantOutcome)
			}
		})
	}
}

func TestStageQuestion(t *testing.T) {
	if got := StageQuestion(model.StageBusinessInterview); got != "是否进入下一轮面试？" {
		t.Fatalf("StageQuestion(business_interview) = %q", got)
	}
	if got := StageQuestion(model.StageEnded); got != "本次应聘已结束" {
		t.Fatalf("StageQuestion(ended) = %q", got)
	}
}
