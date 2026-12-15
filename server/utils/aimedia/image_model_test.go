package aimedia

import "testing"

func TestIsGPTImage25Model(t *testing.T) {
	for _, name := range []string{
		"gpt-image-2.5-sunburst",
		"gpt-image-2.5-sunburst-2026-08-06",
		"gpt-image-2.5-flare",
		"gpt-image-2.5-flare-2026-08-06",
	} {
		if !IsGPTImage25Model(name) {
			t.Fatalf("GPT Image 2.5 model rejected: %s", name)
		}
	}
	for _, name := range []string{"gpt-image-2", "gpt-image-1", "gemini-3-pro-image-preview", "GPT-IMAGE-2.5-SUNBURST"} {
		if IsGPTImage25Model(name) {
			t.Fatalf("non-canonical GPT Image 2.5 model accepted: %s", name)
		}
	}
}

func TestSupportsGPTImageEditProtocolRequiresGPTImage25(t *testing.T) {
	for _, providerType := range []string{"openai", "muskloveai", "custom", "google"} {
		if !SupportsGPTImageEditProtocol("gpt-image-2.5-sunburst", providerType) {
			t.Fatalf("supported provider rejected: %s", providerType)
		}
		if SupportsGPTImageEditProtocol("gpt-image-2", providerType) {
			t.Fatalf("legacy model accepted for provider: %s", providerType)
		}
	}
	if SupportsGPTImageEditProtocol("gpt-image-2.5-sunburst", "anthropic") {
		t.Fatal("unsupported provider accepted")
	}
}
