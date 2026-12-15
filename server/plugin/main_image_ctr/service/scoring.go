package service

import (
	"fmt"
	"sort"
	"strings"
)

// AnalysisImage is the provider-neutral image diagnosis returned by the vision model.
type AnalysisImage struct {
	Position             int      `json:"position"`
	Role                 string   `json:"role"`
	Confidence           string   `json:"confidence"`
	Score                int      `json:"score"`
	Grade                string   `json:"grade"`
	PrimaryAdvice        string   `json:"primaryAdvice"`
	RecognitionScore     int      `json:"recognitionScore"`
	SellingPointScore    int      `json:"sellingPointScore"`
	PlatformFitScore     int      `json:"platformFitScore"`
	ProfessionalScore    int      `json:"professionalScore"`
	ClickMotivationScore int      `json:"clickMotivationScore"`
	VisualAppealScore    int      `json:"visualAppealScore"`
	Strengths            []string `json:"strengths"`
	Suggestions          []string `json:"suggestions"`
	GenerationPrompt     string   `json:"generationPrompt"`
}

type AnalysisPayload struct {
	Confidence string          `json:"confidence"`
	Images     []AnalysisImage `json:"images"`
}

type NormalizedAnalysis struct {
	Confidence          string
	HighestScore        int
	RecommendedPosition int
	Images              []AnalysisImage
}

func NormalizeAnalysis(payload AnalysisPayload, expectedImages int) (NormalizedAnalysis, error) {
	if expectedImages < 1 || len(payload.Images) != expectedImages {
		return NormalizedAnalysis{}, fmt.Errorf("诊断图片数量不完整: got=%d want=%d", len(payload.Images), expectedImages)
	}

	seen := make(map[int]struct{}, expectedImages)
	images := make([]AnalysisImage, 0, expectedImages)
	for _, image := range payload.Images {
		if image.Position < 1 || image.Position > expectedImages {
			return NormalizedAnalysis{}, fmt.Errorf("诊断图片序号越界: position=%d", image.Position)
		}
		if _, exists := seen[image.Position]; exists {
			return NormalizedAnalysis{}, fmt.Errorf("诊断图片序号重复: position=%d", image.Position)
		}
		seen[image.Position] = struct{}{}

		image.Score = clampScore(image.Score)
		image.RecognitionScore = clampScore(image.RecognitionScore)
		image.SellingPointScore = clampScore(image.SellingPointScore)
		image.PlatformFitScore = clampScore(image.PlatformFitScore)
		image.ProfessionalScore = clampScore(image.ProfessionalScore)
		image.ClickMotivationScore = clampScore(image.ClickMotivationScore)
		image.VisualAppealScore = clampScore(image.VisualAppealScore)
		image.Confidence = normalizeConfidence(image.Confidence)
		image.Grade = gradeForScore(image.Score)
		image.Strengths = nonNilStrings(image.Strengths)
		image.Suggestions = nonNilStrings(image.Suggestions)
		images = append(images, image)
	}

	sort.SliceStable(images, func(i, j int) bool {
		if images[i].Score == images[j].Score {
			return images[i].Position < images[j].Position
		}
		return images[i].Score > images[j].Score
	})
	for index := range images {
		images[index].Role = "backup"
	}
	images[0].Role = "primary"

	return NormalizedAnalysis{
		Confidence:          normalizeConfidence(payload.Confidence),
		HighestScore:        images[0].Score,
		RecommendedPosition: images[0].Position,
		Images:              images,
	}, nil
}

func clampScore(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func gradeForScore(score int) string {
	switch score = clampScore(score); {
	case score >= 80:
		return "A"
	case score >= 70:
		return "B"
	case score >= 60:
		return "C"
	default:
		return "D"
	}
}

func normalizeConfidence(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high":
		return "high"
	case "low":
		return "low"
	default:
		return "medium"
	}
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
