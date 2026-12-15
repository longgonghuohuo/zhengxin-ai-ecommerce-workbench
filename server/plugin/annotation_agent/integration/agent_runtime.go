package integration

import (
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	annotationService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/service"
)

const runtimeOverrideName = "annotation-agent"

// RegisterAgentRuntime wires the isolated plugin into the Agent runtime's
// optional override registry. Ordinary agents remain a strict no-op.
func RegisterAgentRuntime() error {
	return agentService.RegisterRuntimeConfigOverride(runtimeOverrideName, annotationAgentRuntimeOverride)
}

func annotationAgentRuntimeOverride(input agentService.RuntimeConfigOverrideInput, config agent_builder.RuntimeConfig) (agentService.RuntimeConfigOverrideResult, error) {
	if input.IsProject {
		return agentService.RuntimeConfigOverrideResult{Config: config}, nil
	}
	resolution, err := annotationService.Service.SessionBinding.ResolveRuntimePrompt(input.Context, annotationService.RuntimePromptInput{
		SessionID: input.SessionID, AgentUUID: input.AgentUUID,
		TenantID: input.TenantID, UserID: input.UserID, OrgID: input.OrgID,
	})
	if err != nil {
		return agentService.RuntimeConfigOverrideResult{}, err
	}
	if !resolution.Matched {
		return agentService.RuntimeConfigOverrideResult{Config: config}, nil
	}
	config.SystemPrompt = resolution.Prompt
	return agentService.RuntimeConfigOverrideResult{Config: config, Matched: true, RedactSystemPrompt: true}, nil
}
