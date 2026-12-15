package tools

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ArtifactToolName artifact 工具名，桥侧(adk_stream.go)据此拦截工具结果：发自定义 SSE 事件
// "artifact" + 落一条「指针」消息(供历史还原)。
const ArtifactToolName = "artifact"

// ApplyArtifactFunc 由 service 层注入：解析工具入参 JSON、应用 create/update/rewrite、
// 落库新版本，并返回结果 JSON 字符串(含 ok/artifactId/version/type/title/content)。
//
// 用「注入函数」而非直接 import service：service 包已依赖 tools 包(chat.go→tools)，
// tools 反向 import service 会成环。故把行为留给调用方在 service 包内提供。
type ApplyArtifactFunc func(ctx context.Context, paramsJSON string) (string, error)

// ArtifactTool Claude 式 artifacts 工具(create/update/rewrite)。
//
// 与 render_ui 一致：后端不渲染，渲染在前端。区别在于 artifact 需要服务端状态(取当前版本、
// 应用 old_str/new_str 差量、append 新版本)，所以 InvokableRun 通过注入的 apply 真正落库，
// 并把结果(含完整内容+版本号)返回。桥按工具名 == "artifact" 拦截结果并下发 + 落指针。
type ArtifactTool struct {
	apply ApplyArtifactFunc
}

// Info 返回工具信息。Desc 即给模型看的使用契约(等价 Claude 的 artifacts 系统提示)。
func (t *ArtifactTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: ArtifactToolName,
		Desc: "创建/更新可独立展示与迭代的自包含内容(artifact)，会渲染在对话右侧的独立面板。" +
			"适用：完整 HTML 页面、可运行的单文件 React 组件、Mermaid 图、SVG、成段代码(>15行)；" +
			"markdown 类型仅限用户【明确要求】做成可下载/可分享文档的场景。" +
			"不适用【默认写正文】：文案、方案、分析、总结、清单、对比、解释性文字——这些直接写在回复正文里" +
			"(正文支持 Markdown 排版，用户看得见也复制得走)，不要进 artifact；不确定该不该用时一律选正文。\n" +
			"命令 command：\n" +
			"  create  新建。首次产出时用；content 为完整内容；id 留空(后端生成并在结果里返回 artifactId)。\n" +
			"  update  局部修改。提供 old_str(当前内容中要被替换的片段，必须【在当前内容里唯一且逐字精确】匹配，含缩进/空白)与 new_str；id 必填。\n" +
			"  rewrite 整体重写。content 为新的完整内容；id 必填。\n" +
			"迭代纪律：同一 artifact 的连续小改用 update；当累计 update 超过 4 次或需结构性大改时，改用 rewrite。\n" +
			"多交付物纪律：需要产出多个 artifact(如先 Markdown 再 HTML)时逐个创建，每完成一个先用一两句话说明进展再继续；" +
			"严禁先在思考里写完整草稿——内容直接写入 content 参数，一次写对。\n" +
			"type 取值：text/html | application/vnd.react(单文件 React 组件，须 export default 一个组件) | " +
			"application/vnd.mermaid | image/svg+xml | text/markdown | application/vnd.code(其它代码，配合 language)。\n" +
			"【禁止】图片类造物(application/vnd.image，由生图产生)不要用本工具创建或修改——改图一律调 image_generator 工具并传其 artifact_id。\n" +
			"调用本工具后，用自然语言简要说明你做了什么即可，不要把完整内容再贴回正文。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"command":  {Type: "string", Desc: "create | update | rewrite", Required: true},
			"id":       {Type: "string", Desc: "artifact 标识；update/rewrite 必填(沿用上次返回的 artifactId)，create 留空", Required: false},
			"type":     {Type: "string", Desc: "text/html | application/vnd.react | application/vnd.mermaid | image/svg+xml | text/markdown | application/vnd.code", Required: false},
			"title":    {Type: "string", Desc: "标题(简短)", Required: false},
			"content":  {Type: "string", Desc: "完整内容(create/rewrite 用)", Required: false},
			"old_str":  {Type: "string", Desc: "update：当前内容中要被替换的片段(必须唯一且逐字精确)", Required: false},
			"new_str":  {Type: "string", Desc: "update：替换后的新片段", Required: false},
			"language": {Type: "string", Desc: "代码语言(type=application/vnd.code 时填，如 python/go/sql)", Required: false},
		}),
	}, nil
}

// InvokableRun 通过注入的 apply 应用命令并返回结果 JSON。失败也以 ok:false 的 JSON 返回
// (apply 内部已保证)，让模型据此自纠。
func (t *ArtifactTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	if t.apply == nil {
		return `{"ok":false,"error":"artifact 工具未正确初始化(缺少 apply 注入)"}`, nil
	}
	return t.apply(ctx, params)
}

// CreateArtifactTool 用注入的 apply 构造 artifact 工具。
func CreateArtifactTool(apply ApplyArtifactFunc) tool.BaseTool {
	return &ArtifactTool{apply: apply}
}
