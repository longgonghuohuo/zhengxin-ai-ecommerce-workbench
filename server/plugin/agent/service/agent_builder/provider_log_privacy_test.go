package agent_builder

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestBuildGeminiCompatibleModelDoesNotLogProviderBaseURL(t *testing.T) {
	const privateBaseURL = "https://private-gateway.example.internal/v1"
	core, observed := observer.New(zap.InfoLevel)
	previousLogger := global.GVA_LOG
	global.GVA_LOG = zap.New(core)
	t.Cleanup(func() { global.GVA_LOG = previousLogger })

	_, err := BuildChatModel(context.Background(), mmModel.Model{
		Name: "gemini-private-test",
		Provider: mmModel.ModelProvider{
			Type: "gemini", ApiKey: "test-key", BaseUrl: privateBaseURL,
		},
	}, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if err != nil {
		t.Fatalf("BuildChatModel() error = %v", err)
	}

	for _, entry := range observed.All() {
		serialized := entry.Message + " " + fmt.Sprint(entry.ContextMap())
		if strings.Contains(serialized, privateBaseURL) || strings.Contains(serialized, "private-gateway.example.internal") {
			t.Fatalf("provider base URL leaked into log: %s", serialized)
		}
	}
}
