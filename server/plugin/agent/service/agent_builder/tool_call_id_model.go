package agent_builder

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	acl "github.com/cloudwego/eino-ext/libs/acl/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// Only the gateway verified to mix Responses item IDs into Chat Completions
// deltas gets this compatibility path. Other providers keep strict validation.
func needsToolCallIDCompatibility(baseURL string) bool {
	u, err := url.Parse(baseURL)
	return err == nil && strings.EqualFold(u.Hostname(), "cn.apiforyou.com")
}

type toolCallIDModel struct {
	inner   model.ToolCallingChatModel
	modelID uint
}

func (m *toolCallIDModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.inner.Generate(ctx, input, opts...)
}

func (m *toolCallIDModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	inner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &toolCallIDModel{inner: inner, modelID: m.modelID}, nil
}

func (m *toolCallIDModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	// Fresh state per request; the modifier runs before model callbacks and Eino's
	// stream aggregation. Wrapping the returned reader would be too late for callbacks.
	modifier := newToolCallIDModifier(m.modelID)
	streamOpts := append([]model.Option{}, opts...)
	streamOpts = append(streamOpts, acl.WithResponseChunkMessageModifier(modifier))
	return m.inner.Stream(ctx, input, streamOpts...)
}

type toolCallIDState struct {
	callID    string
	itemID    string
	arguments strings.Builder
}

func newToolCallIDModifier(modelID uint) acl.ResponseChunkMessageModifier {
	calls := make(map[int]*toolCallIDState)
	return func(_ context.Context, msg *schema.Message, _ []byte, end bool) (*schema.Message, error) {
		if end || msg == nil || len(msg.ToolCalls) == 0 {
			return msg, nil
		}
		out := *msg
		out.ToolCalls = append([]schema.ToolCall(nil), msg.ToolCalls...)
		for i := range out.ToolCalls {
			tc := &out.ToolCalls[i]
			if tc.Index == nil {
				continue
			}
			index := *tc.Index
			state := calls[index]
			if state == nil {
				state = &toolCallIDState{}
				calls[index] = state
			}
			if state.callID == "" {
				state.callID = tc.ID
			}
			// Never hide an independent call ID, changed function name, or a second item
			// ID at the same index. Eino must still reject such ambiguous streams.
			alias := strings.HasPrefix(state.callID, "call_") && strings.HasPrefix(tc.ID, "fc_") && tc.Function.Name == "" && (state.itemID == "" || state.itemID == tc.ID)
			if alias {
				if state.itemID == "" {
					state.itemID = tc.ID
					if global.GVA_LOG != nil {
						global.GVA_LOG.Warn("兼容模型网关工具调用 ID 混用", zap.Uint("modelID", modelID), zap.Int("toolIndex", index))
					}
				}
				tc.ID = state.callID
				// Some translated streams repeat the complete JSON after all deltas. Drop
				// only an exact, valid snapshot on the confirmed alias path, never a delta.
				if tc.Function.Arguments != "" && tc.Function.Arguments == state.arguments.String() && json.Valid([]byte(tc.Function.Arguments)) {
					tc.Function.Arguments = ""
				}
			}
			state.arguments.WriteString(tc.Function.Arguments)
		}
		return &out, nil
	}
}
