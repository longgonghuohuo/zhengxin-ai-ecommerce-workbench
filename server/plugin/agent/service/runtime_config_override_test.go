package service

import (
	"errors"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
)

func TestApplyRuntimeConfigOverridesDefaultsToNoOp(t *testing.T) {
	resetRuntimeConfigOverridesForTest()
	t.Cleanup(resetRuntimeConfigOverridesForTest)

	base := agent_builder.RuntimeConfig{LLMID: 7, SystemPrompt: "base"}
	got, err := ApplyRuntimeConfigOverrides(RuntimeConfigOverrideInput{}, base)
	if err != nil {
		t.Fatalf("ApplyRuntimeConfigOverrides() error = %v", err)
	}
	if got.Matched || got.RedactSystemPrompt || got.Config.SystemPrompt != "base" || got.Config.LLMID != 7 {
		t.Fatalf("default override changed config: %+v", got)
	}
}

func TestApplyRuntimeConfigOverridesUsesMatchingProvider(t *testing.T) {
	resetRuntimeConfigOverridesForTest()
	t.Cleanup(resetRuntimeConfigOverridesForTest)

	err := RegisterRuntimeConfigOverride("annotation-agent", func(input RuntimeConfigOverrideInput, config agent_builder.RuntimeConfig) (RuntimeConfigOverrideResult, error) {
		if input.AgentUUID != "managed" {
			return RuntimeConfigOverrideResult{Config: config}, nil
		}
		config.SystemPrompt = "versioned prompt"
		return RuntimeConfigOverrideResult{Config: config, Matched: true, RedactSystemPrompt: true}, nil
	})
	if err != nil {
		t.Fatalf("RegisterRuntimeConfigOverride() error = %v", err)
	}

	got, err := ApplyRuntimeConfigOverrides(RuntimeConfigOverrideInput{AgentUUID: "managed"}, agent_builder.RuntimeConfig{SystemPrompt: "placeholder"})
	if err != nil {
		t.Fatalf("ApplyRuntimeConfigOverrides() error = %v", err)
	}
	if !got.Matched || !got.RedactSystemPrompt || got.Config.SystemPrompt != "versioned prompt" {
		t.Fatalf("matching override result = %+v", got)
	}
}

func TestApplyRuntimeConfigOverridesStopsOnProviderError(t *testing.T) {
	resetRuntimeConfigOverridesForTest()
	t.Cleanup(resetRuntimeConfigOverridesForTest)

	wantErr := errors.New("prompt binding unavailable")
	if err := RegisterRuntimeConfigOverride("annotation-agent", func(input RuntimeConfigOverrideInput, config agent_builder.RuntimeConfig) (RuntimeConfigOverrideResult, error) {
		return RuntimeConfigOverrideResult{}, wantErr
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := ApplyRuntimeConfigOverrides(RuntimeConfigOverrideInput{}, agent_builder.RuntimeConfig{}); !errors.Is(err, wantErr) {
		t.Fatalf("ApplyRuntimeConfigOverrides() error = %v, want %v", err, wantErr)
	}
}

func TestRegisterRuntimeConfigOverrideRejectsDuplicateName(t *testing.T) {
	resetRuntimeConfigOverridesForTest()
	t.Cleanup(resetRuntimeConfigOverridesForTest)

	provider := func(input RuntimeConfigOverrideInput, config agent_builder.RuntimeConfig) (RuntimeConfigOverrideResult, error) {
		return RuntimeConfigOverrideResult{Config: config}, nil
	}
	if err := RegisterRuntimeConfigOverride("annotation-agent", provider); err != nil {
		t.Fatal(err)
	}
	if err := RegisterRuntimeConfigOverride("annotation-agent", provider); err == nil {
		t.Fatal("duplicate provider name should fail")
	}
}
