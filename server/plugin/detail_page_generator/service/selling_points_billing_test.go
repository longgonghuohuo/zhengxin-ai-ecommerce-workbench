package service

import (
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestSellingPointsPaidModelNeedsKnownCostCeiling(t *testing.T) {
	m := mmModel.Model{InputPrice: 1, OutputPrice: 2}
	if _, err := sellingPointsBudget(m); err == nil {
		t.Fatal("unknown ceiling was accepted")
	}
	m.ContextWindow = 100000
	reserved, err := sellingPointsBudget(m)
	if err != nil || reserved != 10 {
		t.Fatalf("budget=%d err=%v", reserved, err)
	}
	actual, err := sellingPointsActualCost(m, &sellingPointsUsage{PromptTokens: 1000, CompletionTokens: 100})
	if err != nil || actual != 1 {
		t.Fatalf("actual=%d err=%v", actual, err)
	}
}

func TestSellingPointsRequiresActualUsageBeforeDelivery(t *testing.T) {
	m := mmModel.Model{InputPrice: 1, OutputPrice: 2, ContextWindow: 100000}
	for _, usage := range []*sellingPointsUsage{nil, {}, {PromptTokens: 100001, CompletionTokens: 5}, {PromptTokens: 10, CompletionTokens: 1201}, {PromptTokens: -1, CompletionTokens: 2}} {
		if _, err := sellingPointsActualCost(m, usage); err == nil {
			t.Fatalf("invalid usage accepted: %+v", usage)
		}
	}
	if points, err := sellingPointsBudget(mmModel.Model{}); err != nil || points != 0 {
		t.Fatal("explicit zero-price model rejected")
	}
}

func TestSellingPointsBudgetIncludesConfiguredCacheSurcharge(t *testing.T) {
	m := mmModel.Model{InputPrice: 1, OutputPrice: 2, ContextWindow: 100000, CachedInputRatio: 2}
	points, err := sellingPointsBudget(m)
	if err != nil || points != 20 {
		t.Fatalf("budget=%d err=%v", points, err)
	}
}
