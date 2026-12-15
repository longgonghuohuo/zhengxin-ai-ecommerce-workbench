package service

import (
	"strings"
	"testing"
)

func TestAnalysisParsersReportRetiredVisionModel(t *testing.T) {
	content := "Gemini 3.5 Flash is no longer available. Please switch to Gemini 3.7 Flash in the latest version of Antigravity."
	_, styleErr := parseAnalyzeContent(content)
	_, productErr := parseProductAnalyzeContent(content)
	for name, err := range map[string]error{"style": styleErr, "product": productErr} {
		if err == nil || !strings.Contains(err.Error(), "默认视觉模型") || strings.Contains(err.Error(), "不是合法 JSON") {
			t.Errorf("%s must report unavailable vision model and configuration action, got %v", name, err)
		}
	}
}

func TestVisionProviderResponseRejectsFailures(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body, want string
	}{
		{"200 error object", 200, `{"error":{"code":"model_not_found","message":"internal secret"}}`, "默认视觉模型"},
		{"404 error", 404, `{"error":{"message":"model does not exist"}}`, "默认视觉模型"},
		{"plaintext retired", 200, `Gemini 3.5 Flash is no longer available`, "默认视觉模型"},
		{"gateway failure", 503, `<html>internal secret</html>`, "503"},
		{"invalid envelope", 200, `not JSON internal secret`, "无法解析"},
		{"no choices", 200, `{}`, "未返回"},
		{"empty content", 200, `{"choices":[{"message":{"content":"  "}}]}`, "未返回"},
		{"refusal", 200, `{"choices":[{"message":{"refusal":"internal secret"}}]}`, "拒绝"},
		{"truncation", 200, `{"choices":[{"finish_reason":"length","message":{"content":"{}"}}]}`, "截断"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseVisionProviderResponse(tc.status, []byte(tc.body))
			if got != "" || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %q, %v; want %s", got, err, tc.want)
			}
			if strings.Contains(err.Error(), "internal secret") {
				t.Fatal("provider body leaked")
			}
		})
	}
}

func TestVisionResponsePreservesValidAnalysisAndQuotedText(t *testing.T) {
	body := `{"error":null,"choices":[{"message":{"content":"{\"fields\":{\"textStyle\":\"model is retired\"}}"},"finish_reason":"stop"}]}`
	content, err := parseVisionProviderResponse(200, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	out, err := parseAnalyzeContent(content)
	if err != nil || out.Fields["textStyle"] != "model is retired" {
		t.Fatalf("valid JSON falsely rejected: %v %v", out, err)
	}
	product, err := parseProductAnalyzeContent(`{"productType":"model is retired"}`)
	if err != nil || product.ProductType != "model is retired" {
		t.Fatalf("valid product JSON falsely rejected: %v %v", product, err)
	}
}
