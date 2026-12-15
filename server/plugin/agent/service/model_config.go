package service

import (
	"encoding/json"
	"fmt"
	"strings"

	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/datatypes"
)

func validateAgentModelConfig(config *agentModel.AgentModelConfig) error {
	if config == nil {
		return nil
	}

	if config.Temperature != nil {
		if *config.Temperature < 0 || *config.Temperature > 2 {
			return fmt.Errorf("温度需要在 0 到 2 之间")
		}
	}

	if config.TopP != nil {
		if *config.TopP < 0 || *config.TopP > 1 {
			return fmt.Errorf("Top P 需要在 0 到 1 之间")
		}
	}

	if config.MaxCompletionTokens != nil {
		if *config.MaxCompletionTokens <= 0 {
			return fmt.Errorf("最大输出 Tokens 需要大于 0")
		}
	}

	if normalized := mmModel.NormalizeThinkingType(config.ThinkingType); config.ThinkingType != "" && normalized == "" {
		return fmt.Errorf("无效的深度思考配置")
	}

	if normalized := mmModel.NormalizeReasoningEffort(config.ReasoningEffort); config.ReasoningEffort != "" && normalized == "" {
		return fmt.Errorf("无效的思考强度配置")
	}

	return nil
}

func mergeAgentContextConfig(existing datatypes.JSON, rawContextConfig string, modelConfig *agentModel.AgentModelConfig) (datatypes.JSON, error) {
	contextConfig := agentModel.ParseAgentContextConfig(existing)

	rawContextConfig = strings.TrimSpace(rawContextConfig)
	if rawContextConfig != "" {
		var requestContext map[string]any
		if err := json.Unmarshal([]byte(rawContextConfig), &requestContext); err != nil {
			return nil, fmt.Errorf("contextConfig 不是合法 JSON 对象: %w", err)
		}
		for key, value := range requestContext {
			contextConfig[key] = value
		}
	}

	if modelConfig != nil {
		normalized := agentModel.NormalizeAgentModelConfig(modelConfig)
		if normalized.IsEmpty() {
			delete(contextConfig, agentModel.AgentModelConfigContextKey)
		} else {
			contextConfig[agentModel.AgentModelConfigContextKey] = normalized
		}
	}

	if len(contextConfig) == 0 {
		return datatypes.JSON([]byte("{}")), nil
	}

	result, err := json.Marshal(contextConfig)
	if err != nil {
		return nil, fmt.Errorf("序列化 contextConfig 失败: %w", err)
	}
	return datatypes.JSON(result), nil
}

func extractAgentModelConfig(raw datatypes.JSON) agentModel.AgentModelConfig {
	return agentModel.ExtractAgentModelConfig(raw)
}

func fillAgentModelConfig(agent *agentModel.Agent) {
	if agent == nil {
		return
	}
	agent.ModelConfig = extractAgentModelConfig(agent.ContextConfig)
}

func fillModelCapabilities(modelInfo *mmModel.Model) {
	if modelInfo == nil {
		return
	}

	reasoningEffortSupported := mmModel.SupportsReasoningEffort(modelInfo.Name, modelInfo.Reasoning)
	thinkingTypeSupported := mmModel.SupportsThinkingType(modelInfo.Name, modelInfo.Reasoning)
	claudeEffortSupported := mmModel.SupportsClaudeEffort(modelInfo.Name, modelInfo.Reasoning)
	modelInfo.ReasoningEffortSupported = &reasoningEffortSupported
	modelInfo.ThinkingTypeSupported = &thinkingTypeSupported
	modelInfo.ClaudeEffortSupported = &claudeEffortSupported
}
