package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/model"
)

func TestEveryCategoryHasTemplateAndPromptKeepsHardRules(t *testing.T) {
	for _, c := range categories {
		if c.Value == "auto" {
			if c.Template != "" {
				t.Fatal("auto must not carry a template")
			}
			continue
		}
		in, err := normalizeInput(model.Input{AssetIDs: []uint{1}, Category: c.Value})
		if err != nil {
			t.Fatalf("%s: %v", c.Value, err)
		}
		prompt, err := buildPrompt(in, model.Analysis{Category: c.Value, Product: "测试商品", MustKeep: []string{"正面 Logo"}, Defects: []string{"灰尘"}})
		if err != nil {
			t.Fatalf("%s: %v", c.Value, err)
		}
		for _, want := range []string{"#FFFFFF", "恰好一张", "不重新设计产品", "正面 Logo", "灰尘", "不要任何阴影", c.Template[:6]} {
			if !strings.Contains(prompt, want) {
				t.Errorf("%s prompt lost %q", c.Value, want)
			}
		}
	}
	if len(categoryOptions()) != len(categories) {
		t.Fatal("options must expose every category")
	}
}

func TestInputBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   model.Input
		bad  bool
	}{
		{"single", model.Input{AssetIDs: []uint{1}}, false},
		{"four angles", model.Input{AssetIDs: []uint{1, 2, 3, 4}}, false},
		{"five", model.Input{AssetIDs: []uint{1, 2, 3, 4, 5}}, true},
		{"none", model.Input{}, true},
		{"duplicate", model.Input{AssetIDs: []uint{1, 1}}, true},
		{"zero id", model.Input{AssetIDs: []uint{0}}, true},
		{"bad category", model.Input{AssetIDs: []uint{1}, Category: "toys"}, true},
		{"bad ratio", model.Input{AssetIDs: []uint{1}, AspectRatio: "16:9"}, true},
		{"bad shadow", model.Input{AssetIDs: []uint{1}, Shadow: "hard"}, true},
		{"soft shadow", model.Input{AssetIDs: []uint{1}, Shadow: "soft"}, false},
		{"long requirements", model.Input{AssetIDs: []uint{1}, Requirements: strings.Repeat("多", 2001)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeInput(tc.in)
			if (err != nil) != tc.bad {
				t.Fatalf("got %v, want error=%v", err, tc.bad)
			}
			if !tc.bad && (got.Category != "auto" || got.AspectRatio != "1:1") && tc.in.Category == "" && tc.in.AspectRatio == "" {
				t.Fatalf("defaults not applied: %+v", got)
			}
		})
	}
	in, _ := normalizeInput(model.Input{AssetIDs: []uint{1}, Shadow: "soft"})
	prompt, err := buildPrompt(in, model.Analysis{Category: "general", Product: "杯子"})
	if err != nil || !strings.Contains(prompt, "接触投影") {
		t.Fatalf("soft shadow rule missing: %v", err)
	}
}

func TestUserCategoryOverridesModelGuessAndAnalysisFallsBack(t *testing.T) {
	in, _ := normalizeInput(model.Input{AssetIDs: []uint{1}, Category: "beauty"})
	a, err := parseAnalysis("```json\n{\"category\":\"jewelry\",\"product\":\"洁面乳\"}\n```", in)
	if err != nil {
		t.Fatal(err)
	}
	if a.Category != "beauty" || a.MustKeep == nil || a.Defects == nil || a.Unknown == nil {
		t.Fatalf("user category lost or nil slices: %+v", a)
	}
	auto, _ := normalizeInput(model.Input{AssetIDs: []uint{1}})
	a, err = parseAnalysis(`{"category":"auto","product":"未知物"}`, auto)
	if err != nil || a.Category != "general" {
		t.Fatalf("auto guess must fall back to general: %+v %v", a, err)
	}
	if _, err := parseAnalysis(`{"category":"general","product":"  "}`, auto); err == nil {
		t.Fatal("empty product accepted")
	}
}

func TestCheckIsConservativeAndBackgroundOverrides(t *testing.T) {
	ok := `{"summary":"一致","items":[{"key":"fidelity","status":"passed","detail":"外观一致"},{"key":"cleanliness","status":"passed","detail":"已清除"},{"key":"text","status":"needs_review","detail":"标签小字看不清"}]}`
	c, err := parseCheck(ok)
	if err != nil || c.Status != "needs_review" {
		t.Fatalf("uncertain text must keep needs_review: %v %+v", err, c)
	}
	passed := withBackground(model.Check{Status: "passed", Summary: "一致", Items: c.Items}, 0.995)
	if passed.Status != "passed" || passed.Items[0].Key != backgroundCheck || passed.Items[0].Status != "passed" {
		t.Fatalf("white border must pass: %+v", passed)
	}
	grey := withBackground(model.Check{Status: "passed", Summary: "一致", Items: c.Items}, 0.90)
	if grey.Status != "failed" || grey.Items[0].Status != "failed" || !strings.Contains(grey.Summary, "背景") {
		t.Fatalf("grey border must fail regardless of vision verdict: %+v", grey)
	}
	for _, bad := range []string{
		`{"items":[{"key":"fidelity","status":"passed","detail":"x"}]}`,
		`{"items":[{"key":"fidelity","status":"passed","detail":"x"},{"key":"fidelity","status":"passed","detail":"x"},{"key":"text","status":"passed","detail":"x"}]}`,
		`{"items":[{"key":"fidelity","status":"great","detail":"x"},{"key":"cleanliness","status":"passed","detail":"x"},{"key":"text","status":"passed","detail":"x"}]}`,
		`{"items":[{"key":"fidelity","status":"passed","detail":""},{"key":"cleanliness","status":"passed","detail":"x"},{"key":"text","status":"passed","detail":"x"}]}`,
	} {
		if _, err := parseCheck(bad); err == nil {
			t.Errorf("accepted invalid check %s", bad)
		}
	}
}
