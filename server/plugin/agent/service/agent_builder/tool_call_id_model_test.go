package agent_builder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func TestOpenAIStreamGatewayToolCallID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		chunks := []string{
			`{"choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":2,"id":"call_original","type":"function","function":{"name":"image_generator","arguments":""}}]}}]}`,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":2,"id":"fc_item","function":{"arguments":"{\"prompt\":"}}]}}]}`,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":2,"id":"fc_item","function":{"arguments":"\"test\"}"}}]},"finish_reason":"tool_calls"}]}`,
		}
		for _, chunk := range chunks {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", chunk); err != nil {
				t.Error(err)
				return
			}
		}
		if _, err := fmt.Fprint(w, "data: [DONE]\n\n"); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	originalTransport := http.DefaultTransport
	http.DefaultTransport = toolIDTestTransport{target: target, inner: originalTransport}
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	cm, err := BuildChatModel(context.Background(), mmModel.Model{Name: "gpt-5.6-terra", Provider: mmModel.ModelProvider{Type: "openai", BaseUrl: "https://cn.apiforyou.com/v1", ApiKey: "test"}}, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if err != nil {
		t.Fatal(err)
	}
	callbackCalled := false
	handler := callbacks.NewHandlerBuilder().OnEndWithStreamOutputFn(func(ctx context.Context, _ *callbacks.RunInfo, output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
		defer output.Close()
		var messages []*schema.Message
		for {
			item, err := output.Recv()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Error(err)
				return ctx
			}
			converted := model.ConvCallbackOutput(item)
			if converted != nil && converted.Message != nil {
				messages = append(messages, converted.Message)
			}
		}
		got, err := schema.ConcatMessages(messages)
		if err != nil {
			t.Errorf("callback saw unnormalized stream: %v", err)
		} else if len(got.ToolCalls) != 1 || got.ToolCalls[0].ID != "call_original" {
			t.Errorf("wrong callback calls: %+v", got.ToolCalls)
		}
		callbackCalled = true
		return ctx
	}).Build()
	ctx := callbacks.InitCallbacks(context.Background(), &callbacks.RunInfo{Name: "gateway-test"}, handler)
	sr, err := cm.Stream(ctx, []*schema.Message{schema.UserMessage("generate image")})
	if err != nil {
		t.Fatal(err)
	}
	defer sr.Close()
	var chunks []*schema.Message
	for {
		msg, err := sr.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		chunks = append(chunks, msg)
	}
	if !callbackCalled {
		t.Fatal("model callback did not execute")
	}
	got, err := schema.ConcatMessages(chunks)
	if err != nil {
		t.Fatalf("gateway tool call must concatenate: %v", err)
	}
	if len(got.ToolCalls) != 1 || got.ToolCalls[0].ID != "call_original" || got.ToolCalls[0].Function.Arguments != `{"prompt":"test"}` {
		t.Fatalf("unexpected merged tool call: %+v", got.ToolCalls)
	}

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	canceledStream, cancelErr := cm.Stream(cancelCtx, []*schema.Message{schema.UserMessage("cancelled")})
	if canceledStream != nil {
		canceledStream.Close()
	}
	if !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("cancelled request lost its error: %v", cancelErr)
	}
}

type toolIDTestTransport struct {
	target *url.URL
	inner  http.RoundTripper
}

func (tr toolIDTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	request := r.Clone(r.Context())
	u := *r.URL
	request.URL = &u
	request.URL.Scheme = tr.target.Scheme
	request.URL.Host = tr.target.Host
	return tr.inner.RoundTrip(request)
}

func TestToolCallIDModifierBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, first, second, third, name2 string
		wantErr                           bool
	}{
		{name: "normal no IDs on deltas", first: "call_a"},
		{name: "normal repeated ID", first: "call_a", second: "call_a", third: "call_a"},
		{name: "item alias", first: "call_a", second: "fc_a", third: "fc_a"},
		{name: "different call rejected", first: "call_a", second: "call_b", wantErr: true},
		{name: "different item rejected", first: "call_a", second: "fc_a", third: "fc_b", wantErr: true},
		{name: "new function rejected", first: "call_a", second: "fc_a", name2: "other", wantErr: true},
		{name: "item first remains strict", first: "fc_a", second: "call_a", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			modifier := newToolCallIDModifier(74)
			index := 2
			chunks := []*schema.Message{
				{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{Index: &index, ID: tc.first, Type: "function", Function: schema.FunctionCall{Name: "image_generator", Arguments: `{"prompt":`}}}},
				{ToolCalls: []schema.ToolCall{{Index: &index, ID: tc.second, Function: schema.FunctionCall{Name: tc.name2, Arguments: `"a`}}}},
				{ToolCalls: []schema.ToolCall{{Index: &index, ID: tc.third, Function: schema.FunctionCall{Arguments: `a"}`}}}},
			}
			var converted []*schema.Message
			for _, msg := range chunks {
				out, err := modifier(context.Background(), msg, nil, false)
				if err != nil {
					t.Fatal(err)
				}
				converted = append(converted, out)
			}
			if chunks[1].ToolCalls[0].ID != tc.second {
				t.Fatal("modifier mutated input")
			}
			got, err := schema.ConcatMessages(converted)
			if tc.wantErr {
				if err == nil {
					t.Fatal("ambiguous conflict was hidden")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.ToolCalls[0].ID != tc.first || got.ToolCalls[0].Function.Arguments != `{"prompt":"aa"}` {
				t.Fatalf("corrupted call: %+v", got.ToolCalls)
			}
		})
	}
}

func TestToolCallIDModifierParallelAndSnapshot(t *testing.T) {
	modifier := newToolCallIDModifier(74)
	indices := []int{0, 2}
	var chunks []*schema.Message
	for _, idx := range indices {
		for n, args := range []string{`{"prompt":`, `"test"}`, `{"prompt":"test"}`} {
			id := fmt.Sprintf("fc_%d", idx)
			name := ""
			if n == 0 {
				id = fmt.Sprintf("call_%d", idx)
				name = "image_generator"
			}
			msg := &schema.Message{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{Index: &idx, ID: id, Function: schema.FunctionCall{Name: name, Arguments: args}}}}
			out, err := modifier(context.Background(), msg, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			chunks = append(chunks, out)
		}
	}
	got, err := schema.ConcatMessages(chunks)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ToolCalls) != 2 {
		t.Fatalf("calls merged across indexes: %+v", got.ToolCalls)
	}
	for _, call := range got.ToolCalls {
		if call.ID != fmt.Sprintf("call_%d", *call.Index) || call.Function.Arguments != `{"prompt":"test"}` {
			t.Fatalf("corrupted call: %+v", call)
		}
	}
}

func TestToolCallIDCompatibilityScope(t *testing.T) {
	for _, base := range []string{"https://api.openai.com/v1", "https://cn.apiforyou.com.evil.example/v1", "https://example.com/cn.apiforyou.com", "bad%url"} {
		if needsToolCallIDCompatibility(base) {
			t.Fatalf("unexpected compatibility scope: %s", base)
		}
	}
	if !needsToolCallIDCompatibility("https://cn.apiforyou.com/v1") {
		t.Fatal("known gateway not matched")
	}
}

func TestImageToolGatewayReplayADK(t *testing.T) {
	raw, err := os.ReadFile("testdata/tool-call-id-gateway.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fixture := strings.Split(strings.TrimSpace(string(raw)), "\n")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, line := range fixture {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", line); err != nil {
				t.Error(err)
				return
			}
		}
		if _, err := fmt.Fprint(w, "data: [DONE]\n\n"); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	http.DefaultTransport = toolIDTestTransport{target: target, inner: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	cm, err := BuildChatModel(context.Background(), mmModel.Model{Name: "gpt-5.6-terra", Provider: mmModel.ModelProvider{Type: "openai", BaseUrl: "https://cn.apiforyou.com/v1", ApiKey: "test"}}, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if err != nil {
		t.Fatal(err)
	}
	// Reuse the same configured model for two requests: stream state must not leak.
	for attempt := 0; attempt < 2; attempt++ {
		stub := &gatewayImageTool{}
		agent, err := adk.NewChatModelAgent(context.Background(), &adk.ChatModelAgentConfig{Name: "image-test", Model: cm, ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{stub}}, ReturnDirectly: map[string]bool{"image_generator": true}}})
		if err != nil {
			t.Fatal(err)
		}
		iterator := agent.Run(context.Background(), &adk.AgentInput{Messages: []*schema.Message{schema.UserMessage("generate image")}, EnableStreaming: true})
		sawResult := false
		sawUsage := false
		for {
			event, ok := iterator.Next()
			if !ok {
				break
			}
			if event.Err != nil {
				t.Fatal(event.Err)
			}
			if event.Output == nil || event.Output.MessageOutput == nil {
				continue
			}
			output := event.Output.MessageOutput
			msg := output.Message
			if output.IsStreaming {
				var chunks []*schema.Message
				for {
					part, err := output.MessageStream.Recv()
					if err == io.EOF {
						break
					}
					if err != nil {
						output.MessageStream.Close()
						t.Fatal(err)
					}
					chunks = append(chunks, part)
				}
				output.MessageStream.Close()
				msg, err = schema.ConcatMessages(chunks)
				if err != nil {
					t.Fatal(err)
				}
			}
			if msg == nil {
				continue
			}
			if msg.ResponseMeta != nil && msg.ResponseMeta.Usage != nil && msg.ResponseMeta.Usage.TotalTokens == 389 {
				sawUsage = true
			}
			if msg.Role == schema.Tool && msg.Content == `{"success":true,"image_urls":["media-asset://123"]}` {
				sawResult = true
				if msg.ToolCallID != "call_fixture" {
					t.Fatalf("wrong result ID: %s", msg.ToolCallID)
				}
			}
		}
		if stub.calls.Load() != 1 || !sawResult || !sawUsage {
			t.Fatalf("calls=%d result=%v usage=%v", stub.calls.Load(), sawResult, sawUsage)
		}
	}
}

type gatewayImageTool struct{ calls atomic.Int32 }

func (g *gatewayImageTool) Info(context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{Name: "image_generator", Desc: "diagnostic image tool", ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{"prompt": {Type: schema.String, Required: true}, "reference_images": {Type: schema.Array, ElemInfo: &schema.ParameterInfo{Type: schema.String}}})}, nil
}
func (g *gatewayImageTool) InvokableRun(_ context.Context, args string, _ ...tool.Option) (string, error) {
	var in struct {
		Prompt     string   `json:"prompt"`
		References []string `json:"reference_images"`
	}
	if err := json.Unmarshal([]byte(args), &in); err != nil {
		return "", err
	}
	if in.Prompt == "" || strings.Join(in.References, ",") != "chat-image://1,chat-image://2,chat-image://3" {
		return "", fmt.Errorf("incomplete image arguments")
	}
	g.calls.Add(1)
	return `{"success":true,"image_urls":["media-asset://123"]}`, nil
}
