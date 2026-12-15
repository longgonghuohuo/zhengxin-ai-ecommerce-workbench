package tools

import (
	"context"
	"encoding/json"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// RenderUITool 生成式UI(A2UI)工具。
//
// 设计：本工具本身不真正“渲染”——渲染发生在前端。后端的职责是：
//  1. 把模型生成的 UI-JSON(组件树)透传出去；
//  2. 不做强 schema 校验，只要能 json 解析即可(给模型最大自由度)；
//  3. 返回一句简短确认，让 ADK 流程可以继续(或自然结束)。
//
// 真正的“把 UI-JSON 发给前端 + 落库”由桥(adk_stream.go)按工具名 == "render_ui" 拦截处理：
// 它不发普通 tool_start/tool_end，而是发自定义 SSE 事件 "ui"，payload 即本工具的 arguments，
// 并落库一条 role=tool、multi_content[0].type="agent_ui" 的消息供历史还原。
//
// UI-JSON schema(后端只透传不强校验，组件契约给前端)：根通常为 card。
//
//	card     {title?, children[]}
//	column   {children[]}
//	row      {children[]}
//	text     {text, variant?: title|body|caption}
//	badge    {text, variant?}
//	table    {columns[], rows[][]}
//	keyValue {items:[{k,v}]}
//	button   {text, action}
//	divider  {}
//	image    {url, alt?}
type RenderUITool struct{}

// RenderUIParams render_ui 的入参。ui 接受对象或字符串(两者都允许，统一在桥侧透传)。
type RenderUIParams struct {
	UI json.RawMessage `json:"ui" description:"组件树JSON，根通常为card；支持 card/column/row/text/badge/table/keyValue/button/divider/image"`
}

// Info 返回工具信息。
func (t *RenderUITool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "render_ui",
		Desc: "当需要用卡片/表格/键值/按钮等结构化UI展示信息时调用，传入组件树JSON(根通常为card)。" +
			"【克制使用】仅当结构化展示明显优于文字时才用(典型：参数表、多行数据对比、需要按钮交互)；" +
			"普通方案/清单/总结/分析直接写在回复正文里(正文支持 Markdown)，不要为普通文字内容套卡片；" +
			"确需结构化展示时用本工具，不要用 artifact 的 markdown 代替。" +
			"【重要】每个节点都必须有 \"type\" 字段标明类型，子节点放在 \"children\" 数组里。" +
			"可用 type: card(可带 title) / column / row / text(可带 variant: title|body|caption) / " +
			"badge(可带 variant) / table(columns:string[], rows:string[][]) / " +
			"keyValue(items:[{key,value}]) / button(text, action) / divider / image(url, alt)。" +
			"示例: {\"type\":\"card\",\"title\":\"订单详情\",\"children\":[" +
			"{\"type\":\"keyValue\",\"items\":[{\"key\":\"订单号\",\"value\":\"#1024\"},{\"key\":\"金额\",\"value\":\"¥299\"}]}," +
			"{\"type\":\"badge\",\"text\":\"已发货\",\"variant\":\"secondary\"}]}。" +
			"这些 UI 会作为「造物」在对话右侧面板展示；调用后用一句话说明即可，不要把内容再贴回正文。" +
			"【提问请勿用本工具】要向用户提问(单选/多选/填空)一律用专门的 ask_question 工具——它会结束本轮并等待用户回答；不要在 render_ui 里放 question 组件。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"ui": {
				Type:     "object",
				Desc:     "组件树JSON对象，根通常为card；可包含嵌套 children",
				Required: true,
			},
		}),
	}, nil
}

// InvokableRun 校验能 json 解析即可，返回简短确认。真正渲染在前端，落库/下发在桥侧。
// 失败以描述文本 + nil error 返回让模型自纠(hard error 会被 ADK 升级为 NodeRunError 中断整轮)。
func (t *RenderUITool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	// 允许两种形态：{"ui": {...}} 或直接是组件树对象本身。只要可解析即视为合法。
	var probe interface{}
	if err := json.Unmarshal([]byte(params), &probe); err != nil {
		return "render_ui 调用失败：ui 参数不是合法JSON，请修正后重新调用（注意字符串内引号转义、整棵树闭合）。", nil
	}
	return "UI已渲染", nil
}

// CreateRenderUITool render_ui 工具工厂函数。
func CreateRenderUITool(ctx context.Context) (tool.BaseTool, error) {
	return &RenderUITool{}, nil
}
