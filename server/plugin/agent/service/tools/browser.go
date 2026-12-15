package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	"go.uber.org/zap"
)

// 浏览器工具名(browser-use 风格：导航→看可点元素→按索引点/输入)。
const (
	BrowserNavigateToolName   = "browser_navigate"
	BrowserViewToolName       = "browser_view"
	BrowserClickToolName      = "browser_click"
	BrowserTypeToolName       = "browser_type"
	BrowserScrollToolName     = "browser_scroll"
	BrowserScreenshotToolName = "browser_screenshot"
)

// BrowserRuntimePrompt 浏览器开启时追加到系统提示的调用纪律。
// 关键：浏览器较重(会给用户弹实时画面)、成本高、且并发会话共享一个浏览器易互相干扰，必须克制——
// 只在「需要真的操作某个具体网页」时才用；单纯查信息优先联网搜索，已知的直接答，绝不用浏览器去搜。
const BrowserRuntimePrompt = "\n\n## 浏览器\n本会话可操作一个真实浏览器，但它较重(会给用户弹出实时画面)、成本高，务必克制使用：\n" +
	"- 只有当任务确实需要「操作某个具体网页」才用——登录、点击、填表提交、在指定站点上一步步操作、或必须交互后才能拿到的内容。\n" +
	"- 单纯查信息 / 找资料，优先用联网搜索拿要点，不要用浏览器去搜；已经知道答案的直接回答，不要开浏览器。\n" +
	"确需操作网页时：browser_navigate 打开网址 → browser_view 看正文与可点元素([序号]) → browser_click(序号) 点击 / browser_type(序号,文本) 填输入框 / browser_scroll 滚动 / browser_screenshot 截图。" +
	"按「导航→看可点元素→点/输入→再看」循环推进；元素序号因页面变化失效就先 browser_view 刷新。"

// browserToggleKey 浏览器开关(会话级)通过 ctx 传递。
type browserToggleKey struct{}

func WithBrowser(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, browserToggleKey{}, enabled)
}

func BrowserEnabledFromCtx(ctx context.Context) bool {
	if v, ok := ctx.Value(browserToggleKey{}).(bool); ok {
		return v
	}
	return false
}

// CreateBrowserTools 构建浏览器工具集(按会话粘性选实例)。沙箱未配置时返回 nil。
func CreateBrowserTools(sessionID string) []tool.BaseTool {
	c := sandbox.ForSession(context.Background(), sessionID)
	if c == nil {
		return nil
	}
	return []tool.BaseTool{
		&browserNavigateTool{c: c, sid: sessionID},
		&browserViewTool{c: c, sid: sessionID},
		&browserClickTool{c: c, sid: sessionID},
		&browserTypeTool{c: c, sid: sessionID},
		&browserScrollTool{c: c, sid: sessionID},
		&browserScreenshotTool{c: c, sid: sessionID},
	}
}

// callBrowser 调 MCP 浏览器工具，返回文本(截断)。sid 用于给所在实例打「浏览器忙」标记(并发分流信号)。
func callBrowser(ctx context.Context, c *sandbox.Client, name string, args map[string]any) string {
	res, err := c.CallMCPTool(ctx, name, args)
	if err != nil {
		return "浏览器操作失败：" + err.Error()
	}
	if res.IsError {
		return "浏览器返回错误：" + truncateRunes(res.Text, 1500)
	}
	txt := strings.TrimSpace(res.Text)
	if txt == "" {
		txt = "(操作完成)"
	}
	return truncateRunes(txt, 6000)
}

// ---------------- browser_navigate ----------------

type browserNavigateTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserNavigateTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: BrowserNavigateToolName,
		Desc: "在浏览器里打开一个网址(http/https)。返回页面标题与可点击元素列表(带 [序号]，供 browser_click 使用)。仅当需要真正操作某个具体网页(登录/点击/填表/在指定站点上一步步操作)时才用；只是查信息请用联网搜索，别用浏览器去搜。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"url": {Type: "string", Desc: "要打开的完整网址", Required: true},
		}),
	}, nil
}

func (t *browserNavigateTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.URL) == "" {
		return "browser_navigate 调用失败：参数需为 {\"url\":\"https://...\"}。", nil
	}
	sandbox.MarkBrowserActive(ctx, t.sid)
	return callBrowser(ctx, t.c, "browser_navigate", map[string]any{"url": strings.TrimSpace(in.URL)}), nil
}

// ---------------- browser_view ----------------

type browserViewTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserViewTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name:        BrowserViewToolName,
		Desc:        "查看当前网页：返回正文文字内容(markdown) + 可点击元素列表(带 [序号])。用于阅读页面、或在点击/输入后刷新可用元素。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	}, nil
}

func (t *browserViewTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	sandbox.MarkBrowserActive(ctx, t.sid)
	md := callBrowser(ctx, t.c, "browser_get_markdown", nil)
	els := callBrowser(ctx, t.c, "browser_get_clickable_elements", nil)
	return "【页面内容】\n" + truncateRunes(md, 4000) + "\n\n【可点击元素】\n" + truncateRunes(els, 2500), nil
}

// ---------------- browser_click ----------------

type browserClickTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserClickTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: BrowserClickToolName,
		Desc: "点击当前页面上的一个元素，按 browser_navigate/browser_view 返回的 [序号] 指定。点击后建议再 browser_view 看新页面。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"index": {Type: "integer", Desc: "要点击元素的序号(来自可点击元素列表)", Required: true},
		}),
	}, nil
}

func (t *browserClickTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Index *int `json:"index"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || in.Index == nil {
		return "browser_click 调用失败：参数需为 {\"index\":<序号>}。", nil
	}
	sandbox.MarkBrowserActive(ctx, t.sid)
	return callBrowser(ctx, t.c, "browser_click", map[string]any{"index": *in.Index}), nil
}

// ---------------- browser_type ----------------

type browserTypeTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserTypeTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: BrowserTypeToolName,
		Desc: "向页面输入框填入文字，按 [序号] 指定输入框(来自可点击元素列表，通常是 <input>/<textarea>)。填完常配合点击搜索/提交按钮。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"index": {Type: "integer", Desc: "输入框元素的序号", Required: true},
			"text":  {Type: "string", Desc: "要填入的文字", Required: true},
		}),
	}, nil
}

func (t *browserTypeTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Index *int   `json:"index"`
		Text  string `json:"text"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || in.Index == nil {
		return "browser_type 调用失败：参数需为 {\"index\":<序号>,\"text\":\"...\"}。", nil
	}
	sandbox.MarkBrowserActive(ctx, t.sid)
	return callBrowser(ctx, t.c, "browser_form_input_fill", map[string]any{"index": *in.Index, "value": in.Text, "clear": true}), nil
}

// ---------------- browser_scroll ----------------

type browserScrollTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserScrollTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: BrowserScrollToolName,
		Desc: "滚动当前页面。正数向下、负数向上(单位约为一屏的比例)。用于加载/查看页面下方内容。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"amount": {Type: "integer", Desc: "滚动量，正=向下，负=向上，如 500", Required: true},
		}),
	}, nil
}

func (t *browserScrollTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Amount *int `json:"amount"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || in.Amount == nil {
		return "browser_scroll 调用失败：参数需为 {\"amount\":<数值>}。", nil
	}
	sandbox.MarkBrowserActive(ctx, t.sid)
	return callBrowser(ctx, t.c, "browser_scroll", map[string]any{"amount": *in.Amount}), nil
}

// ---------------- browser_screenshot ----------------

type browserScreenshotTool struct {
	c   *sandbox.Client
	sid string
}

func (t *browserScreenshotTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name:        BrowserScreenshotToolName,
		Desc:        "截取当前浏览器画面。当需要看清页面视觉布局、或文字提取不足以判断时使用。截图会展示给用户。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	}, nil
}

func (t *browserScreenshotTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	sandbox.MarkBrowserActive(ctx, t.sid)
	res, err := t.c.CallMCPTool(ctx, "browser_screenshot", map[string]any{"name": "shot"})
	if err != nil {
		return "截图失败：" + err.Error(), nil
	}
	out := strings.TrimSpace(res.Text)
	// 图片上传七牛后以 Markdown 图片内联(前端 browser 步按图片渲染，用户可见)
	for _, b64 := range res.ImagesB64 {
		if url := uploadBrowserShot(ctx, b64); url != "" {
			out += "\n\n![screenshot](" + url + ")"
		}
	}
	if out == "" {
		out = "(已截图)"
	}
	return out, nil
}

func uploadBrowserShot(ctx context.Context, b64 string) string {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ""
	}
	url, err := sandbox.UploadPNG(ctx, data)
	if err != nil {
		global.GVA_LOG.Warn("[browser] 截图上传七牛失败", zap.Error(err))
		return ""
	}
	return url
}

// BrowserLiveViewURL 返回让用户实时观看浏览器的 VNC 链接(best-effort，失败返回空)。
func BrowserLiveViewURL(ctx context.Context) string {
	c := sandbox.Default()
	if c == nil {
		return ""
	}
	info, err := c.GetBrowserInfo(ctx)
	if err != nil || info == nil {
		return ""
	}
	return info.VNCURL
}
