package model

import (
	"encoding/json"
	"strings"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/datatypes"
)

const AgentModelConfigContextKey = "modelConfig"

type AgentModelConfig struct {
	Temperature         *float32 `json:"temperature,omitempty"`
	TopP                *float32 `json:"topP,omitempty"`
	MaxCompletionTokens *int     `json:"maxCompletionTokens,omitempty"`
	ThinkingType        string   `json:"thinkingType,omitempty"`
	ReasoningEffort     string   `json:"reasoningEffort,omitempty"`
}

func (c AgentModelConfig) IsEmpty() bool {
	return c.Temperature == nil &&
		c.TopP == nil &&
		c.MaxCompletionTokens == nil &&
		c.ThinkingType == "" &&
		c.ReasoningEffort == ""
}

func NormalizeAgentModelConfig(config *AgentModelConfig) AgentModelConfig {
	if config == nil {
		return AgentModelConfig{}
	}

	normalized := AgentModelConfig{
		ThinkingType:    mmModel.NormalizeThinkingType(config.ThinkingType),
		ReasoningEffort: mmModel.NormalizeReasoningEffort(config.ReasoningEffort),
	}

	if config.Temperature != nil {
		value := *config.Temperature
		normalized.Temperature = &value
	}
	if config.TopP != nil {
		value := *config.TopP
		normalized.TopP = &value
	}
	if config.MaxCompletionTokens != nil {
		value := *config.MaxCompletionTokens
		normalized.MaxCompletionTokens = &value
	}

	return normalized
}

func ParseAgentContextConfig(raw datatypes.JSON) map[string]any {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return map[string]any{}
	}

	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err == nil && parsed != nil {
		return parsed
	}

	var legacyString string
	if err := json.Unmarshal(raw, &legacyString); err == nil {
		legacyString = strings.TrimSpace(legacyString)
		if legacyString == "" {
			return map[string]any{}
		}

		var legacyParsed map[string]any
		if err := json.Unmarshal([]byte(legacyString), &legacyParsed); err == nil && legacyParsed != nil {
			return legacyParsed
		}
	}

	return map[string]any{}
}

func ExtractAgentModelConfig(raw datatypes.JSON) AgentModelConfig {
	contextConfig := ParseAgentContextConfig(raw)
	value, exists := contextConfig[AgentModelConfigContextKey]
	if !exists {
		return AgentModelConfig{}
	}

	bytes, err := json.Marshal(value)
	if err != nil {
		return AgentModelConfig{}
	}

	var config AgentModelConfig
	if err := json.Unmarshal(bytes, &config); err != nil {
		return AgentModelConfig{}
	}

	return NormalizeAgentModelConfig(&config)
}
