package service

import "testing"

func TestNormalizeAnalysisClampsGradesSortsAndAssignsRoles(t *testing.T) {
	payload := AnalysisPayload{
		Confidence: "HIGH",
		Images: []AnalysisImage{
			{
				Position: 1, Score: 79, RecognitionScore: 81, SellingPointScore: 75,
				PlatformFitScore: 77, ProfessionalScore: 80, ClickMotivationScore: 78,
				VisualAppealScore: 76, Strengths: nil, Suggestions: nil,
			},
			{
				Position: 2, Score: 110, RecognitionScore: 108, SellingPointScore: -4,
				PlatformFitScore: 90, ProfessionalScore: 91, ClickMotivationScore: 93,
				VisualAppealScore: 95,
			},
		},
	}

	got, err := NormalizeAnalysis(payload, 2)
	if err != nil {
		t.Fatalf("NormalizeAnalysis returned error: %v", err)
	}
	if got.Confidence != "high" {
		t.Fatalf("confidence = %q, want high", got.Confidence)
	}
	if got.HighestScore != 100 || got.RecommendedPosition != 2 {
		t.Fatalf("summary = score %d position %d, want 100 and 2", got.HighestScore, got.RecommendedPosition)
	}
	if len(got.Images) != 2 || got.Images[0].Position != 2 || got.Images[1].Position != 1 {
		t.Fatalf("images were not sorted by score: %+v", got.Images)
	}
	if got.Images[0].Score != 100 || got.Images[0].Grade != "A" || got.Images[0].Role != "primary" {
		t.Fatalf("top image was not normalized: %+v", got.Images[0])
	}
	if got.Images[0].RecognitionScore != 100 || got.Images[0].SellingPointScore != 0 {
		t.Fatalf("metric scores were not clamped: %+v", got.Images[0])
	}
	if got.Images[1].Grade != "B" || got.Images[1].Role != "backup" {
		t.Fatalf("backup image was not normalized: %+v", got.Images[1])
	}
	if got.Images[1].Strengths == nil || got.Images[1].Suggestions == nil {
		t.Fatal("empty arrays must serialize as [] instead of null")
	}
}

func TestNormalizeAnalysisRejectsMissingOrDuplicatePositions(t *testing.T) {
	tests := []struct {
		name   string
		images []AnalysisImage
	}{
		{name: "missing", images: []AnalysisImage{{Position: 1}}},
		{name: "duplicate", images: []AnalysisImage{{Position: 1}, {Position: 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NormalizeAnalysis(AnalysisPayload{Images: tt.images}, 2); err == nil {
				t.Fatal("expected invalid image positions to be rejected")
			}
		})
	}
}
