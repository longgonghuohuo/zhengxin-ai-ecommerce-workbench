package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestVideoResolutionFactor(t *testing.T) {
	tests := []struct {
		resolution string
		want       float64
	}{
		{resolution: "", want: 1},
		{resolution: "480p", want: 0.45},
		{resolution: "720P", want: 1},
		{resolution: "1080p", want: 2.25},
		{resolution: "4k", want: 9},
		{resolution: "unknown", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.resolution, func(t *testing.T) {
			if got := videoResolutionFactor(tt.resolution); got != tt.want {
				t.Fatalf("videoResolutionFactor(%q)=%v，期望 %v", tt.resolution, got, tt.want)
			}
		})
	}
}

func TestVideoModelResolutionFactorPricesMiniMaxH3TwoKAtDoubleRate(t *testing.T) {
	t.Parallel()

	if got := videoModelResolutionFactor("MiniMax-H3", "768P"); got != 1 {
		t.Fatalf("MiniMax-H3 768P factor=%v，期望 1", got)
	}
	if got := videoModelResolutionFactor("MiniMax-H3", "2K"); got != 2 {
		t.Fatalf("MiniMax-H3 2K factor=%v，期望 2", got)
	}
	if got := videoModelResolutionFactor("doubao-seedance-2-0", "1080p"); got != 2.25 {
		t.Fatalf("Seedance 1080p factor=%v，期望 2.25", got)
	}
}

func TestVideoPointsForMiniMaxH3UsesResolutionRateAndIgnoresProviderMultiplier(t *testing.T) {
	t.Parallel()

	miniMaxH3 := model.Model{
		Name:        "MiniMax-H3",
		SecondPrice: 0.2,
		Provider:    model.ModelProvider{BillingMultiplier: 3},
	}
	if got := videoPointsForModel(miniMaxH3, 5, "768P"); got != 100 {
		t.Fatalf("5s MiniMax-H3 768P points=%d，期望 100 分", got)
	}
	if got := videoPointsForModel(miniMaxH3, 5, "2K"); got != 200 {
		t.Fatalf("5s MiniMax-H3 2K points=%d，期望 200 分", got)
	}

	seedance := model.Model{
		Name:        "doubao-seedance-2-0",
		SecondPrice: 1,
		Provider:    model.ModelProvider{BillingMultiplier: 2},
	}
	if got := videoPointsForModel(seedance, 1, "1080p"); got != 450 {
		t.Fatalf("Seedance points=%d，期望保留倍率后的 450 分", got)
	}
}
