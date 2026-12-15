package agent_builder

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

func TestGPT6RequestCompatibility(t *testing.T) {
	oldLog := global.GVA_LOG
	global.GVA_LOG = zap.NewNop()
	t.Cleanup(func() { global.GVA_LOG = oldLog })
	for _, tc := range []struct{ mode, effort, want string }{
		{ReasoningModeOff, "", "low"}, {"minimal", "", "low"}, {ReasoningModeOff, "minimal", "low"},
		{ReasoningModeStandard, "", "medium"}, {"high", "", "high"}, {"xhigh", "", "xhigh"}, {"max", "", "max"},
	} {
		t.Run(tc.mode+tc.effort, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				for _, key := range []string{"temperature", "top_p"} {
					if _, ok := body[key]; ok {
						t.Errorf("unsupported parameter %s sent", key)
					}
				}
				if body["reasoning_effort"] != tc.want {
					t.Errorf("reasoning_effort=%v want=%s", body["reasoning_effort"], tc.want)
				}
				if body["model"] != "gpt-6-astra" {
					t.Errorf("model=%v", body["model"])
				}
				if body["max_completion_tokens"] != float64(16000) {
					t.Errorf("missing reasoning budget: %v", body["max_completion_tokens"])
				}
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"id":"test","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`)); err != nil {
					t.Error(err)
				}
			}))
			defer srv.Close()
			yes := true
			tokens := 5000
			temp := float32(0.6)
			topP := float32(0.9)
			m := mm.Model{Name: "gpt-6-astra", Reasoning: &yes, Provider: mm.ModelProvider{Type: "openai", ApiKey: "test-only", BaseUrl: srv.URL + "/v1"}}
			cm, err := BuildChatModel(context.Background(), m, agentModel.AgentModelConfig{MaxCompletionTokens: &tokens, Temperature: &temp, TopP: &topP, ReasoningEffort: tc.effort}, tc.mode)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = cm.Generate(context.Background(), []*schema.Message{schema.UserMessage("synthetic test")}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
