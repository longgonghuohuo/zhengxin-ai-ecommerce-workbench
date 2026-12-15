package model

import "strings"

const (
	ThinkingTypeEnabled  = "enabled"
	ThinkingTypeDisabled = "disabled"
	ThinkingTypeAuto     = "auto"

	ReasoningEffortMinimal = "minimal"
	ReasoningEffortLow     = "low"
	ReasoningEffortMedium  = "medium"
	ReasoningEffortHigh    = "high"
	// xhigh/max 仅 Claude(4.7+/Fable) 的 output_config.effort 支持；OpenAI 侧使用时会被钳制到 high
	ReasoningEffortXHigh = "xhigh"
	ReasoningEffortMax   = "max"
)

func IsReasoningEnabled(reasoning *bool) bool {
	return reasoning != nil && *reasoning
}

// IsGPT6Astra also recognizes dated snapshots, but not unrelated model names.
func IsGPT6Astra(modelName string) bool {
	n := strings.ToLower(strings.TrimSpace(modelName))
	return n == "gpt-6-astra" || strings.HasPrefix(n, "gpt-6-astra-")
}

// IsFixedSamplingModel 判断是否为「固定采样参数」的模型：这类模型 temperature/top_p 恒为 1，
// 请求里带自定义值直接 400(如 kimi-k3 报 "invalid temperature: only 1 is allowed for this model")。
// 覆盖：OpenAI 推理系(gpt-6-astra/gpt-5*/o1/o3/o4)、Moonshot kimi-k3(thinking-only)。
// 调用方应在命中时整体省略 temperature/top_p，而不是强行传 1。
func IsFixedSamplingModel(modelName string) bool {
	n := strings.ToLower(strings.TrimSpace(modelName))
	return IsGPT6Astra(n) || strings.HasPrefix(n, "gpt-5") ||
		strings.HasPrefix(n, "o1") ||
		strings.HasPrefix(n, "o3") ||
		strings.HasPrefix(n, "o4") ||
		strings.HasPrefix(n, "kimi-k3")
}

func SupportsReasoningEffort(modelName string, reasoning *bool) bool {
	if !IsReasoningEnabled(reasoning) {
		return false
	}

	lowerName := strings.ToLower(strings.TrimSpace(modelName))
	if lowerName == "" {
		return false
	}

	if strings.Contains(lowerName, "deepseek-reasoner") || strings.Contains(lowerName, "deepseek-r1") {
		return false
	}

	return IsGPT6Astra(lowerName) || strings.HasPrefix(lowerName, "gpt-5") ||
		strings.HasPrefix(lowerName, "o1") ||
		strings.HasPrefix(lowerName, "o3") ||
		strings.HasPrefix(lowerName, "o4") ||
		strings.HasPrefix(lowerName, "qwen3.8")
}

// SupportsClaudeEffort 判断是否为支持 Anthropic output_config.effort(思考力度 low~max)的 Claude 模型。
// 支持：claude-opus-4.5+、claude-sonnet-4.6+/5、claude-fable/mythos；不支持：haiku、sonnet-4.5 及更早。
func SupportsClaudeEffort(modelName string, reasoning *bool) bool {
	if !IsReasoningEnabled(reasoning) {
		return false
	}

	lowerName := strings.ToLower(strings.TrimSpace(modelName))
	if !strings.Contains(lowerName, "claude") {
		return false
	}

	if strings.Contains(lowerName, "fable") || strings.Contains(lowerName, "mythos") {
		return true
	}

	for _, marker := range []string{
		"opus-4-5", "opus-4.5",
		"opus-4-6", "opus-4.6",
		"opus-4-7", "opus-4.7",
		"opus-4-8", "opus-4.8",
		"opus-5",
		"sonnet-4-6", "sonnet-4.6",
		"sonnet-5",
	} {
		if strings.Contains(lowerName, marker) {
			return true
		}
	}
	return false
}

// ClaudeEffortLevels Claude 思考力度可选档位(顺序即 UI 展示顺序)。
func ClaudeEffortLevels() []string {
	return []string{ReasoningEffortLow, ReasoningEffortMedium, ReasoningEffortHigh, ReasoningEffortXHigh, ReasoningEffortMax}
}

func SupportsThinkingType(modelName string, reasoning *bool) bool {
	if !IsReasoningEnabled(reasoning) {
		return false
	}

	lowerName := strings.ToLower(strings.TrimSpace(modelName))
	if lowerName == "" {
		return false
	}

	return strings.Contains(lowerName, "doubao-seed-2-0-") ||
		strings.Contains(lowerName, "doubao-2.0") ||
		strings.Contains(lowerName, "doubao-2-0") ||
		strings.Contains(lowerName, "doubao-seed-1-8") ||
		strings.HasPrefix(lowerName, "glm-4-7")
}

func NormalizeThinkingType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ThinkingTypeEnabled:
		return ThinkingTypeEnabled
	case ThinkingTypeDisabled:
		return ThinkingTypeDisabled
	case ThinkingTypeAuto:
		return ThinkingTypeAuto
	default:
		return ""
	}
}

func NormalizeReasoningEffort(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ReasoningEffortMinimal:
		return ReasoningEffortMinimal
	case ReasoningEffortLow:
		return ReasoningEffortLow
	case ReasoningEffortMedium:
		return ReasoningEffortMedium
	case ReasoningEffortHigh:
		return ReasoningEffortHigh
	case ReasoningEffortXHigh:
		return ReasoningEffortXHigh
	case ReasoningEffortMax:
		return ReasoningEffortMax
	default:
		return ""
	}
}

func BuildThinkingExtraFields(modelName string, reasoning *bool, thinkingType string) map[string]any {
	normalizedThinkingType := NormalizeThinkingType(thinkingType)
	if normalizedThinkingType == "" || !SupportsThinkingType(modelName, reasoning) {
		return nil
	}

	return map[string]any{
		"thinking": map[string]any{
			"type": normalizedThinkingType,
		},
	}
}
