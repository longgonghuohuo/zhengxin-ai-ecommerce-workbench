package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	"go.uber.org/zap"
)

// 沙箱工具名(供 SSE 桥/ReturnDirectly 按名匹配)。
const (
	CodeInterpreterToolName = "code_interpreter"
	ShellToolName           = "shell"
	FileWriteToolName       = "file_write"
	FileReadToolName        = "file_read"
	ReadDocumentToolName    = "read_document"
	SaveForDownloadToolName = "save_file_for_download"
)

// —— 沙箱开关通过 ctx 传递：chat.go 计算出会话是否启用后写入，供 skills_tool 判断是否追加“自带文件已就绪”清单。
type sandboxToggleKey struct{}

// WithSandbox 把「本会话是否启用代码沙箱」写进 ctx。
func WithSandbox(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, sandboxToggleKey{}, enabled)
}

// SandboxEnabledFromCtx 读取沙箱开关(未设置=false)。
func SandboxEnabledFromCtx(ctx context.Context) bool {
	if v, ok := ctx.Value(sandboxToggleKey{}).(bool); ok {
		return v
	}
	return false
}

// SandboxRuntimePrompt 沙箱开启时追加到系统提示的调用纪律。
const SandboxRuntimePrompt = "\n\n## 代码沙箱\n本会话已开启隔离代码沙箱：需要精确计算 / 数据处理分析 / 画图表 / 跑脚本 / 文件读写时，" +
	"直接调用 code_interpreter(执行 Python)或 shell(执行命令)，把逻辑推进沙箱执行、只取回结果——不要脑内硬算或编造运行结果。" +
	"同一会话内 Python 变量与文件状态会保留，可分步执行。画图用 matplotlib(plt.show())，生成的图表会自动展示给用户，你正常用文字说明即可、无需自己拼图片链接。\n" +
	"沙箱已装 pandas/numpy/matplotlib/openpyxl(Excel)/python-pptx(PPT)/pillow(图) 及 ffmpeg/imagemagick。\n" +
	"处理用户上传的文件：消息里会给出文件的公开地址(http 链接)，在 code_interpreter 里用 `pd.read_excel(url)` / `requests.get(url)` 直接拉取处理；要读 PDF/Word/长文档/网页正文时用 read_document(传该 URL)转成 Markdown 再读。\n" +
	"交付可下载文件：先在沙箱里把 Excel/PPT/Word/PDF/图片等写到某个路径(如 /tmp/报表.xlsx)，再调用 save_file_for_download(传该 path)拿到下载链接交给用户——不要只在文字里描述结果。"

// CreateSandboxTools 构建本会话的沙箱工具集。sessionID 用于内核/命令会话隔离并跨轮保留状态，
// 并决定落到哪个沙箱实例(会话粘性，多实例分流)。未配置时返回 nil，调用方据此不挂载。
func CreateSandboxTools(sessionID string) []tool.BaseTool {
	c := sandbox.ForSession(context.Background(), sessionID)
	if c == nil {
		return nil
	}
	sid := "agent-" + sessionID
	return []tool.BaseTool{
		&codeInterpreterTool{client: c, sid: sid},
		&shellTool{client: c, sid: sid},
		&fileWriteTool{client: c},
		&fileReadTool{client: c},
		&readDocumentTool{client: c},
		&saveForDownloadTool{client: c},
	}
}

// ---------------- code_interpreter ----------------

type codeInterpreterTool struct {
	client *sandbox.Client
	sid    string
}

func (t *codeInterpreterTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: CodeInterpreterToolName,
		Desc: "在隔离沙箱里执行 Python 代码并返回结果(stdout / 返回值 / 报错)。凡是需要真实运行才能得到答案的——精确计算、数据处理与分析、画图表、跑算法——都用它，不要脑内硬算或编造输出。" +
			"同一会话内变量与文件状态会保留，可分步执行。画图用 matplotlib(plt.show())，生成的图片会自动内联展示。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"code": {Type: "string", Desc: "要执行的完整 Python 代码", Required: true},
		}),
	}, nil
}

func (t *codeInterpreterTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.Code) == "" {
		return "code_interpreter 调用失败：参数需为 {\"code\":\"<python 代码>\"}。", nil
	}
	res, err := t.client.Jupyter(ctx, in.Code, t.sid)
	if err != nil {
		return "代码执行失败：" + err.Error(), nil
	}
	// 图表以 Markdown 图片(![chart](url))形式留在工具输出文本里；前端 thought-timeline 对 code_interpreter
	// 步按 Markdown 渲染，图片即内联展示(不依赖模型把链接转述进正文)。
	return formatJupyter(ctx, res), nil
}

var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

// formatJupyter 汇总 Jupyter 输出为一段文本：stdout/返回值/报错 + 图表(![chart](url)，已传七牛)。
func formatJupyter(ctx context.Context, res *sandbox.JupyterResult) string {
	var b strings.Builder
	var images []string
	for _, o := range res.Data.Outputs {
		switch o.OutputType {
		case "stream":
			b.WriteString(o.Text)
		case "error":
			b.WriteString("\n[错误] " + o.Ename + ": " + o.Evalue + "\n")
			if len(o.Traceback) > 0 {
				b.WriteString(ansiRe.ReplaceAllString(strings.Join(o.Traceback, "\n"), "") + "\n")
			}
		case "execute_result", "display_data":
			if o.Data != nil {
				if png, ok := o.Data["image/png"].(string); ok && png != "" {
					if url := uploadChart(ctx, png); url != "" {
						images = append(images, url)
					}
				} else if txt, ok := o.Data["text/plain"].(string); ok {
					b.WriteString(txt + "\n")
				}
			}
			if o.Text != "" {
				b.WriteString(o.Text + "\n")
			}
		}
	}
	out := strings.TrimRight(b.String(), "\n")
	if out == "" && len(images) == 0 {
		out = "(执行完成，无文本输出)"
	}
	const max = 8000
	if len([]rune(out)) > max {
		out = string([]rune(out)[:max]) + "\n...(输出过长已截断)"
	}
	// 图表以 Markdown 图片追加到末尾，前端 code_interpreter 步按 Markdown 渲染即内联出图。
	for _, u := range images {
		out += "\n\n![chart](" + u + ")"
	}
	return out
}

// uploadChart 把 base64 png 传七牛返回 URL，失败返回空串(降级为不展示图)。
func uploadChart(ctx context.Context, b64 string) string {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ""
	}
	url, err := sandbox.UploadPNG(ctx, data)
	if err != nil {
		global.GVA_LOG.Warn("[sandbox] 图表上传七牛失败", zap.Error(err))
		return ""
	}
	return url
}

// ---------------- shell ----------------

type shellTool struct {
	client *sandbox.Client
	sid    string
}

func (t *shellTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: ShellToolName,
		Desc: "在沙箱里执行 shell 命令并返回输出与退出码。用于安装依赖(pip/apt)、文件系统操作、运行命令行工具等。" +
			"每次独立执行(工作目录不跨命令保留，需要保留状态用 code_interpreter)。禁止交互式或会退出 shell 的命令(如 exit、需要输入的 REPL、无 -y 的交互确认)，会导致挂起。危险/不可逆命令请勿执行。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"command": {Type: "string", Desc: "要执行的 shell 命令", Required: true},
		}),
	}, nil
}

func (t *shellTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.Command) == "" {
		return "shell 调用失败：参数需为 {\"command\":\"<命令>\"}。", nil
	}
	res, err := t.client.Shell(ctx, in.Command, t.sid)
	if err != nil {
		return "命令执行失败：" + err.Error(), nil
	}
	out := strings.TrimRight(res.Data.Output, "\n")
	if len([]rune(out)) > 6000 {
		out = string([]rune(out)[:6000]) + "\n...(输出过长已截断)"
	}
	return fmt.Sprintf("exit_code=%d\n%s", res.Data.ExitCode, out), nil
}

// ---------------- file_write / file_read ----------------

type fileWriteTool struct{ client *sandbox.Client }

func (t *fileWriteTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: FileWriteToolName,
		Desc: "把文本内容写入沙箱内的文件(覆盖)。用于落地代码/数据文件供后续 code_interpreter 或 shell 使用。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"path":    {Type: "string", Desc: "沙箱内文件路径，如 /home/gem/data.csv", Required: true},
			"content": {Type: "string", Desc: "要写入的文本内容", Required: true},
		}),
	}, nil
}

func (t *fileWriteTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.Path) == "" {
		return "file_write 调用失败：参数需为 {\"path\":\"...\",\"content\":\"...\"}。", nil
	}
	if err := t.client.WriteFile(ctx, in.Path, in.Content); err != nil {
		return "写入失败：" + err.Error(), nil
	}
	return "已写入 " + in.Path, nil
}

type fileReadTool struct{ client *sandbox.Client }

func (t *fileReadTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: FileReadToolName,
		Desc: "读取沙箱内文件的文本内容(超长会截断)。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"path": {Type: "string", Desc: "沙箱内文件路径", Required: true},
		}),
	}, nil
}

func (t *fileReadTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.Path) == "" {
		return "file_read 调用失败：参数需为 {\"path\":\"...\"}。", nil
	}
	content, err := t.client.ReadFile(ctx, in.Path)
	if err != nil {
		return "读取失败：" + err.Error(), nil
	}
	if len([]rune(content)) > 8000 {
		content = string([]rune(content)[:8000]) + "\n...(内容过长已截断)"
	}
	return content, nil
}

// ---------------- read_document ----------------

type readDocumentTool struct{ client *sandbox.Client }

func (t *readDocumentTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: ReadDocumentToolName,
		Desc: "把一个文档或网页的 URL 转成 Markdown 文本读取，支持 PDF、Word(.docx)、Excel(.xlsx)、PPT(.pptx)、HTML 网页等。" +
			"用于阅读 / 总结 / 拆解 / 改写用户上传的文件或给定链接的长文档——比凭空猜内容准确。参数 url 传文件的公开链接或网页地址。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"url": {Type: "string", Desc: "文档/网页的公开 URL(http/https)", Required: true},
		}),
	}, nil
}

func (t *readDocumentTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.URL) == "" {
		return "read_document 调用失败：参数需为 {\"url\":\"<文档/网页链接>\"}。", nil
	}
	md, err := t.client.ConvertToMarkdown(ctx, strings.TrimSpace(in.URL))
	if err != nil {
		return "读取文档失败：" + err.Error(), nil
	}
	md = strings.TrimSpace(md)
	if md == "" {
		return "该文档解析后无可读文本(可能是纯图片/扫描件)。", nil
	}
	if len([]rune(md)) > 12000 {
		md = string([]rune(md)[:12000]) + "\n...(文档过长已截断，如需后续部分可分段读取)"
	}
	return md, nil
}

// ---------------- save_file_for_download ----------------

type saveForDownloadTool struct{ client *sandbox.Client }

func (t *saveForDownloadTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: SaveForDownloadToolName,
		Desc: "把沙箱里已生成的文件(Excel/PPT/Word/PDF/图片/压缩包等)保存为用户可点击下载的链接。" +
			"工作流：先用 code_interpreter / shell 在沙箱里把文件写到某个路径(如 /tmp/报表.xlsx)，再调用本工具传该 path。" +
			"返回一条 [文件名](下载链接) 的 Markdown，用户点链接即可下载。生成交付物(报表/PPT/文档等)后务必调用它交付，否则用户拿不到文件。单文件上限约 6MB。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"path":     {Type: "string", Desc: "沙箱内的文件路径，如 /tmp/报表.xlsx", Required: true},
			"filename": {Type: "string", Desc: "下载时展示给用户的文件名(可选，默认取路径末段)", Required: false},
		}),
	}, nil
}

func (t *saveForDownloadTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in struct {
		Path     string `json:"path"`
		Filename string `json:"filename"`
	}
	if err := json.Unmarshal([]byte(params), &in); err != nil || strings.TrimSpace(in.Path) == "" {
		return "save_file_for_download 调用失败：参数需为 {\"path\":\"<沙箱文件路径>\"}。", nil
	}
	data, err := t.client.DownloadFileBytes(ctx, strings.TrimSpace(in.Path))
	if err != nil {
		return "取回文件失败：" + err.Error(), nil
	}
	filename := strings.TrimSpace(in.Filename)
	if filename == "" {
		filename = path.Base(strings.TrimSpace(in.Path))
	}
	ext := path.Ext(filename)
	if ext == "" {
		ext = path.Ext(strings.TrimSpace(in.Path))
	}
	pubURL, err := sandbox.UploadBytes(ctx, data, ext)
	if err != nil {
		return "上传文件失败：" + err.Error(), nil
	}
	// ?attname 让七牛按原文件名触发下载(而非在浏览器里打开)。
	dl := pubURL + "?attname=" + url.QueryEscape(filename)
	return fmt.Sprintf("已生成可下载文件：[%s](%s)（%.1f KB）", filename, dl, float64(len(data))/1024), nil
}
