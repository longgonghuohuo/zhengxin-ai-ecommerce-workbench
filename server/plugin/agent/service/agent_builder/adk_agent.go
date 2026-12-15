package agent_builder

import (
	"context"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ADKAgentParams 构建 ADK 单 agent 所需参数。
// 设计目标：与现有 react 运行时（react.NewAgent）逐字对等——同模型、同工具集、
// 同 ToolReturnDirectly、同 system prompt + 项目记忆 + 历史拼装顺序。
// 迁移期间两套运行时并存，本文件仅新增构建器，不触碰现有 chat.go。
type ADKAgentParams struct {
	// Name agent 名称（多 agent handoff 时用于路由，单 agent 任意即可）
	Name string
	// Description agent 能力描述（多 agent 场景下供路由决策；单 agent 可留空）
	Description string
	// Model 工具调用模型，复用 NewChatModelWithConfig 的产物
	Model model.ToolCallingChatModel
	// Tools 复用现有 tools.GetAgentTools 的输出（知识库/MCP/技能/图像生成）
	Tools []tool.BaseTool
	// ReturnDirectly 对齐 react 的 ToolReturnDirectly，例如 {"image_generator": true}
	ReturnDirectly map[string]bool
	// SystemPrompt 已注入项目记忆后的系统提示词（与 chat.go runtimeConfig.SystemPrompt 一致）
	SystemPrompt string
	// History 该会话的历史消息（与 react 路径的 oldMsgs 一致）
	History []*schema.Message
	// MaxIterations 最大迭代轮数（ReAct/工具循环步数上限）。0 = 不限（单 agent 默认，行为不变）；
	// 多 agent 编排模式给组长设上限，防动态派活循环不收敛。
	MaxIterations int
}

// BuildADKAgent 用 ADK 构建与现有 react agent 等价的单 agent。
//
// 关键点：通过自定义 GenModelInput 逐字复刻现有 MessageModifier 的逻辑——
// CombineMessages(BuildSystemPrompt(prompt), history, input)，保证系统提示词
// （含通用工具策略 commonPrompt）、项目记忆、历史顺序与现状完全一致；并显式用
// GenModelInput 关闭 ADK 默认的 f-string 模板解析，避免提示词里的花括号被误解析。
func BuildADKAgent(ctx context.Context, p ADKAgentParams) (*adk.ChatModelAgent, error) {
	name := p.Name
	if name == "" {
		name = "nuwa-agent"
	}

	// 捕获本次请求的 prompt 与历史，复刻 chat.go 中 MessageModifier 闭包的行为
	systemPrompt := p.SystemPrompt
	history := p.History
	genModelInput := func(ctx context.Context, _ string, input *adk.AgentInput) ([]adk.Message, error) {
		systemMsg := BuildSystemPrompt(ctx, &systemPrompt)
		return CombineMessages(systemMsg, history, input.Messages), nil
	}

	return adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        name,
		Description: p.Description,
		Model:       p.Model,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: p.Tools,
			},
			ReturnDirectly: p.ReturnDirectly,
		},
		GenModelInput: genModelInput,
		MaxIterations: p.MaxIterations,
	})
}
