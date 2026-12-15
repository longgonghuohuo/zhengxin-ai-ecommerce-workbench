package aimedia

import "strings"

// IsGPTImage25Model reports whether name is one of the GPT Image 2.5 API
// variants, including dated snapshots of those variants.
func IsGPTImage25Model(name string) bool {
	normalized := strings.TrimSpace(name)
	return normalized == "gpt-image-2.5-flare" ||
		strings.HasPrefix(normalized, "gpt-image-2.5-flare-") ||
		normalized == "gpt-image-2.5-sunburst" ||
		strings.HasPrefix(normalized, "gpt-image-2.5-sunburst-")
}

// SupportsGPTImageEditProtocol accepts the platform's ordinary OpenAI-compatible
// provider labels. OpenLux is currently shared with native Google models and is
// therefore registered as google; only an actual GPT Image 2.5 model may use
// that compatibility exception.
func SupportsGPTImageEditProtocol(modelName, providerType string) bool {
	if !IsGPTImage25Model(modelName) {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(providerType)) {
	case "openai", "muskloveai", "custom":
		return true
	case "google":
		return true
	default:
		return false
	}
}
