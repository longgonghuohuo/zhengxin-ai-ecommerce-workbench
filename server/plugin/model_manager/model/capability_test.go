package model

import "testing"

func TestSupportsThinkingTypeForDoubao20Alias(t *testing.T) {
	t.Parallel()

	reasoning := true
	if !SupportsThinkingType("doubao-2.0", &reasoning) {
		t.Fatal("expected doubao-2.0 to support thinking.type")
	}
}

func TestSupportsReasoningEffortForQwen38(t *testing.T) {
	t.Parallel()

	reasoning := true
	if !SupportsReasoningEffort("qwen3.8-max", &reasoning) {
		t.Fatal("expected qwen3.8-max to support reasoning_effort")
	}
}
