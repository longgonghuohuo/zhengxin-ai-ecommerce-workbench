package tools

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// AskQuestionTool 向用户提问的【终结型】工具，对齐 Claude 的 AskUserQuestion。
//
// 关键语义：调用本工具即【结束本轮回复】——由 ADK 的 ReturnDirectly 保证工具结果不再喂回模型继续
// 生成。所以模型应「先把该说明的话讲完，最后调用一次本工具提问」，提问后不再有任何输出，停下等用户
// 选择/输入。这就是「先对话、后提问、提问即终结」的 Claude 规范。
//
// 实际的「发 ui 事件 + 落库 ui 消息」在桥(adk_stream.go)按工具名 == "ask_question" 拦截处理，
// 把结构化参数(question/options/multiple)组装成 question 组件 JSON 走提问面板通道——与 render_ui
// 的 question 形状完全一致，前端零改动。
type AskQuestionTool struct {
	// name 允许以别名注册(如 Claude 原生的 AskUserQuestion)，行为完全一致。
	name string
}

// AskQuestionParams ask_question 入参。
type AskQuestionParams struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Multiple bool     `json:"multiple"`
}

// Info 返回工具信息。
func (t *AskQuestionTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	name := t.name
	if name == "" {
		name = "ask_question"
	}
	return &schema.ToolInfo{
		Name: name,
		Desc: "向用户提出【一个】需要其决策的问题，并【立即结束本轮回复】等待回答。" +
			"当你需要用户在几个方向中做选择、或必须补充关键信息才能继续时调用。" +
			"【重要】调用本工具会立刻结束你本轮输出：请先把要说明/铺垫的话讲完，再在最后调用一次本工具；调用之后不要再输出任何文字，也不要在同一轮里连续提多个问题。" +
			"options 是候选项(用户可点选)；不传或空数组表示开放式填空题(用户自由输入)；multiple=true 允许多选。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"question": {Type: schema.String, Desc: "要问用户的问题(一句话)", Required: true},
			"options": {
				Type:     schema.Array,
				ElemInfo: &schema.ParameterInfo{Type: schema.String},
				Desc:     "候选项列表；开放式填空题可省略或传空数组",
				Required: false,
			},
			"multiple": {Type: schema.Boolean, Desc: "是否允许多选，默认 false", Required: false},
		}),
	}, nil
}

// InvokableRun 仅返回一句确认。真正的下发/落库在桥侧拦截；ReturnDirectly 会据此结果终结本轮循环。
func (t *AskQuestionTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	return "已向用户提问，等待其回复。", nil
}

// AskQuestionToolNames 提问工具的所有可识别名称：canonical + Claude 原生别名。
// Claude(尤其开思考时)常按训练先验调用 AskUserQuestion 而非我们的 ask_question，
// 若 ToolNode 未索引该名会直接 NodeRunError 使整轮无正文返回——故以别名再注册一份。
var AskQuestionToolNames = []string{"ask_question", "AskUserQuestion"}

// IsAskQuestionTool 判断工具名是否为提问工具(canonical 或别名)。
func IsAskQuestionTool(name string) bool {
	for _, n := range AskQuestionToolNames {
		if n == name {
			return true
		}
	}
	return false
}

// CreateAskQuestionTool ask_question 工具工厂函数。
func CreateAskQuestionTool() tool.BaseTool {
	return &AskQuestionTool{name: "ask_question"}
}

// CreateAskQuestionAliasTools 返回除 canonical 外的别名工具(供 ADK ToolNode 索引 Claude 原生名)。
func CreateAskQuestionAliasTools() []tool.BaseTool {
	var out []tool.BaseTool
	for _, n := range AskQuestionToolNames {
		if n == "ask_question" {
			continue
		}
		out = append(out, &AskQuestionTool{name: n})
	}
	return out
}
