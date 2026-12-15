package service

import (
	"strings"
	"testing"
)

// The model must see one complete root object including the layout contract,
// not two contradictory schemas that invite an extra JSON value.
func TestAnalysisPromptContainsOneCompleteOutputExample(t *testing.T) {
	pack, err := getRulePack("buv-xiaolvni")
	if err != nil {
		t.Fatal(err)
	}
	system := buildAnalysisSystemPrompt(*pack) + referenceLayoutInstructions
	start := strings.Index(system, `{"overall"`)
	if start < 0 {
		t.Fatal("missing analysis JSON example")
	}
	example, rest, err := extractJSONValue(system[start:], '{', '}')
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseAnalysisPayload(example)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReferenceLayout(parsed.Template); err != nil {
		t.Fatalf("incomplete output example: %v", err)
	}
	if strings.Contains(rest, `"template":`) || strings.Contains(rest, "在原 JSON 外") {
		t.Fatal("layout schema still appended outside the example root")
	}
}
