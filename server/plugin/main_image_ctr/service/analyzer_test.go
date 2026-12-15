package service

import "testing"

func TestParseAnalysisPayloadAcceptsJSONFence(t *testing.T) {
	content := "```json\n" + `{"confidence":"high","images":[{"position":1,"confidence":"high","score":88,"primaryAdvice":"放大主体","recognitionScore":90,"sellingPointScore":80,"platformFitScore":85,"professionalScore":86,"clickMotivationScore":82,"visualAppealScore":89,"strengths":["主体清晰"],"suggestions":["建议1","建议2","建议3"],"generationPrompt":"保持商品结构，放大主体"}]}` + "\n```"
	payload, err := parseAnalysisPayload(content)
	if err != nil {
		t.Fatalf("parseAnalysisPayload returned error: %v", err)
	}
	if payload.Confidence != "high" || len(payload.Images) != 1 || payload.Images[0].Score != 88 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestParseAnalysisPayloadRecoversMissingRootBraceBeforeCommentary(t *testing.T) {
	content := `{"confidence":"high","images":[{"position":1,"confidence":"high","score":88,"primaryAdvice":"放大主体","recognitionScore":90,"sellingPointScore":80,"platformFitScore":85,"professionalScore":86,"clickMotivationScore":82,"visualAppealScore":89,"strengths":["主体清晰"],"suggestions":["建议1","建议2","建议3"],"generationPrompt":"保持商品结构，放大主体"}]` + "\n以上为诊断结果。"
	payload, err := parseAnalysisPayload(content)
	if err != nil {
		t.Fatalf("parseAnalysisPayload returned error: %v", err)
	}
	if payload.Confidence != "high" || len(payload.Images) != 1 || payload.Images[0].Score != 88 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestParseAnalysisPayloadRejectsUnknownFields(t *testing.T) {
	_, err := parseAnalysisPayload(`{"confidence":"high","images":[],"actualCTR":0.31}`)
	if err == nil {
		t.Fatal("expected unknown provider fields to be rejected")
	}
}

func TestParseAnalysisPayloadRejectsTrailingJSON(t *testing.T) {
	_, err := parseAnalysisPayload(`{"confidence":"high","images":[]} {"confidence":"low","images":[]}`)
	if err == nil {
		t.Fatal("expected trailing JSON object to be rejected")
	}
}

func TestValidateNormalizedTextRequiresThreeSuggestions(t *testing.T) {
	err := validateNormalizedText([]AnalysisImage{{
		Position: 1, PrimaryAdvice: "放大主体", GenerationPrompt: "保持商品结构",
		Strengths: []string{"主体清晰"}, Suggestions: []string{"只有一条"},
	}})
	if err == nil {
		t.Fatal("expected incomplete suggestions to be rejected")
	}
}
