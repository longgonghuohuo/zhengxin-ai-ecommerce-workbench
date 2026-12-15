// Package sandbox 是 agent 插件对接 AIO Sandbox(代码/命令/文件执行沙箱)的叶子客户端。
//
// 只依赖 config(经 agent/plugin.Config) + 标准库 + jwt + 七牛 SDK，不 import service/tools，
// 因此可被 service/tools 安全引用而不产生循环依赖。
//
// 鉴权：后端持 RS256 私钥现签短时 JWT(exp ~10min)，走 Authorization: Bearer 调沙箱。
package sandbox

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentplugin "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/plugin"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"go.uber.org/zap"
)

// Client 沙箱 HTTP 客户端。
type Client struct {
	baseURL string
	// publicBaseURL 浏览器可达的公网地址(VNC 直播 iframe 用；https 站点嵌 http 内网地址会被混合内容拦)。
	// 未配置时等于 baseURL。
	publicBaseURL string
	priv          *rsa.PrivateKey
	http          *http.Client
}

var (
	pool           []*Client // 0 号 = 主配置；1..N = 额外实例。空 = 未配置。
	poolContainers []string  // 与 pool 对齐的容器名(动态启停用；空=常驻)
	initOnce       sync.Once
)

func newClient(baseURL, publicBaseURL string, priv *rsa.PrivateKey, timeout int) *Client {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	pub := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if pub == "" {
		pub = base
	}
	return &Client{
		baseURL:       base,
		publicBaseURL: pub,
		priv:          priv,
		http:          &http.Client{Timeout: time.Duration(timeout) * time.Second},
	}
}

func initPool() {
	cfg := agentplugin.Config.Sandbox
	if !cfg.Enabled || strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.JWTPrivateKey) == "" {
		return
	}
	priv, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(cfg.JWTPrivateKey))
	if err != nil {
		global.GVA_LOG.Error("[sandbox] 解析 JWT 私钥失败，沙箱工具不可用", zap.Error(err))
		return
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60
	}
	pool = append(pool, newClient(cfg.BaseURL, cfg.PublicBaseURL, priv, timeout))
	poolContainers = append(poolContainers, "") // 0 号常驻,不参与动态启停
	for _, ins := range cfg.Instances {
		if strings.TrimSpace(ins.BaseURL) == "" {
			continue
		}
		pool = append(pool, newClient(ins.BaseURL, ins.PublicBaseURL, priv, timeout))
		poolContainers = append(poolContainers, strings.TrimSpace(ins.ContainerName))
	}
	global.GVA_LOG.Info("[sandbox] 客户端池已就绪", zap.Int("instances", len(pool)), zap.String("baseURL", pool[0].baseURL))
	startPoolManager()
}

// Default 返回 0 号实例；未配置返回 nil。会话相关的调用请用 ForSession(会话粘性分流)。
func Default() *Client {
	initOnce.Do(initPool)
	if len(pool) == 0 {
		return nil
	}
	return pool[0]
}

// InstanceCount 实例数(未配置=0)。
func InstanceCount() int {
	initOnce.Do(initPool)
	return len(pool)
}

// Available 沙箱是否可用(配置齐全且私钥有效)。
func Available() bool { return Default() != nil }

// token 现签一个短时 RS256 JWT。
func (c *Client) token() (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": "nuwa-agent",
		"iat": now.Unix(),
		"exp": now.Add(10 * time.Minute).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(c.priv)
}

// post 带鉴权 POST JSON，body 解到 out。
func (c *Client) post(ctx context.Context, path string, in any, out any) error {
	payload, err := json.Marshal(in)
	if err != nil {
		return err
	}
	tok, err := c.token()
	if err != nil {
		return fmt.Errorf("签发沙箱令牌失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20)) // 单次最多读 8MB(图表 base64 可能较大)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("沙箱返回 HTTP %d: %s", resp.StatusCode, truncate(string(body), 300))
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("解析沙箱响应失败: %w; raw=%s", err, truncate(string(body), 300))
		}
	}
	return nil
}

// —— Jupyter(代码解释器) ——

type JupyterOutput struct {
	OutputType string         `json:"output_type"` // stream | execute_result | display_data | error
	Name       string         `json:"name"`        // stdout | stderr (stream 时)
	Text       string         `json:"text"`
	Data       map[string]any `json:"data"` // 富输出: {"image/png": base64, "text/plain": ...}
	Ename      string         `json:"ename"`
	Evalue     string         `json:"evalue"`
	Traceback  []string       `json:"traceback"`
}

type JupyterResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		SessionID string          `json:"session_id"`
		Status    string          `json:"status"`
		Outputs   []JupyterOutput `json:"outputs"`
	} `json:"data"`
}

// Jupyter 在指定会话内核里执行 Python 代码(状态跨轮保留)。
func (c *Client) Jupyter(ctx context.Context, code, sessionID string) (*JupyterResult, error) {
	var out JupyterResult
	in := map[string]any{"code": code, "timeout": 120}
	if sessionID != "" {
		in["session_id"] = sessionID
	}
	if err := c.post(ctx, "/v1/jupyter/execute", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// —— Shell ——

type ShellResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		SessionID string `json:"session_id"`
		Status    string `json:"status"`
		Output    string `json:"output"`
		ExitCode  int    `json:"exit_code"`
	} `json:"data"`
}

// Shell 执行 shell 命令。无状态：不传 id(沙箱的 id 指已存在会话，传新 id 会 404 Session not found)，
// 每次命令独立执行；有状态工作流用 Jupyter(内核变量跨轮保留)。
func (c *Client) Shell(ctx context.Context, command, sessionID string) (*ShellResult, error) {
	var out ShellResult
	in := map[string]any{"command": command, "async_mode": false, "timeout": 120}
	if err := c.post(ctx, "/v1/shell/exec", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// —— File ——

type fileReadResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		Content string `json:"content"`
	} `json:"data"`
}

// ReadFile 读取沙箱内文件文本。
func (c *Client) ReadFile(ctx context.Context, path string) (string, error) {
	var out fileReadResult
	if err := c.post(ctx, "/v1/file/read", map[string]any{"file": path}, &out); err != nil {
		return "", err
	}
	if !out.Success {
		return "", errors.New(out.Message)
	}
	return out.Data.Content, nil
}

// WriteFile 写入(覆盖)沙箱内文件。
func (c *Client) WriteFile(ctx context.Context, path, content string) error {
	var out struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := c.post(ctx, "/v1/file/write", map[string]any{"file": path, "content": content}, &out); err != nil {
		return err
	}
	if !out.Success {
		return errors.New(out.Message)
	}
	return nil
}

// UploadBytes 把任意字节传七牛，ext 形如 ".xlsx"(用于拼 key 后缀，让浏览器按类型识别/下载)，
// 返回可公开访问 URL。图表、生成的交付文件都走这里。
func UploadBytes(ctx context.Context, data []byte, ext string) (string, error) {
	q := global.GVA_CONFIG.Qiniu
	if q.AccessKey == "" || q.Bucket == "" {
		return "", errors.New("七牛未配置，无法上传文件")
	}
	mac := qbox.NewMac(q.AccessKey, q.SecretKey)
	upToken := (&storage.PutPolicy{Scope: q.Bucket}).UploadToken(mac)
	cfg := &storage.Config{UseHTTPS: q.UseHTTPS, UseCdnDomains: q.UseCdnDomains}
	switch q.Zone {
	case "ZoneHuadong", "ZoneHuaDong":
		cfg.Zone = &storage.ZoneHuadong
	case "ZoneHuabei":
		cfg.Zone = &storage.ZoneHuabei
	case "ZoneHuanan":
		cfg.Zone = &storage.ZoneHuanan
	case "ZoneBeimei":
		cfg.Zone = &storage.ZoneBeimei
	case "ZoneXinjiapo":
		cfg.Zone = &storage.ZoneXinjiapo
	}
	if ext != "" && !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	ret := storage.PutRet{}
	key := fmt.Sprintf("agent-sandbox/%d%s", time.Now().UnixNano(), ext)
	err := storage.NewFormUploader(cfg).Put(ctx, &ret, upToken, key, bytes.NewReader(data), int64(len(data)), &storage.PutExtra{})
	if err != nil {
		return "", err
	}
	return q.ImgPath + "/" + ret.Key, nil
}

// UploadPNG 把图表 png 字节传七牛，返回可公开访问 URL(用于把图表内联进对话)。
func UploadPNG(ctx context.Context, data []byte) (string, error) {
	return UploadBytes(ctx, data, ".png")
}

// DownloadFileBytes 取回沙箱内文件字节。优先走原生二进制端点 GET /v1/file/download?path=
// (直接回传原始字节，无大小/编码坑)；端点不可用(旧镜像)时回退到 base64-over-shell。
//
// 历史坑：曾只用 `base64 -w0 <file>` 走 /v1/shell/exec，但沙箱 shell 输出会被截断(约 30KB)，
// 于是 >~22KB 的文件 base64 被切断 → 解码 "illegal base64 data" → 交付文件永远下载失败
// (现象常被误判成"虚拟机断连")。原生下载端点无此上限。
func (c *Client) DownloadFileBytes(ctx context.Context, path string) ([]byte, error) {
	data, err := c.downloadViaBinaryEndpoint(ctx, path)
	if err == nil {
		return data, nil
	}
	// 回退：老镜像没有 /v1/file/download 时用 base64-over-shell(受 shell 输出上限约束，仅小文件可靠)
	global.GVA_LOG.Warn("[sandbox] 原生下载端点不可用，回退 base64-over-shell", zap.Error(err))
	res, shErr := c.Shell(ctx, "base64 -w0 "+shellQuote(path), "")
	if shErr != nil {
		return nil, shErr
	}
	if res.Data.ExitCode != 0 {
		return nil, fmt.Errorf("读取文件失败(exit %d): %s", res.Data.ExitCode, truncate(strings.TrimSpace(res.Data.Output), 200))
	}
	b64 := strings.TrimSpace(res.Data.Output)
	if b64 == "" {
		return nil, errors.New("文件为空或不存在")
	}
	decoded, decErr := base64.StdEncoding.DecodeString(b64)
	if decErr != nil {
		return nil, fmt.Errorf("解码文件内容失败(文件过大触发 shell 输出截断，请让沙箱升级支持原生下载端点): %w", decErr)
	}
	return decoded, nil
}

// downloadViaBinaryEndpoint 走沙箱原生二进制下载端点，直接返回原始字节。
func (c *Client) downloadViaBinaryEndpoint(ctx context.Context, path string) ([]byte, error) {
	tok, err := c.token()
	if err != nil {
		return nil, fmt.Errorf("签发沙箱令牌失败: %w", err)
	}
	u := c.baseURL + "/v1/file/download?path=" + url.QueryEscape(path)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<10))
		return nil, fmt.Errorf("沙箱下载 HTTP %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20)) // 原始字节，放宽到 64MB
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("文件为空或不存在")
	}
	return data, nil
}

// ConvertToMarkdown 调用沙箱 MCP sandbox_convert_to_markdown，把 PDF/docx/xlsx/pptx/html/网页 URI 转成 Markdown 文本。
func (c *Client) ConvertToMarkdown(ctx context.Context, uri string) (string, error) {
	res, err := c.CallMCPTool(ctx, "sandbox_convert_to_markdown", map[string]any{"uri": uri})
	if err != nil {
		return "", err
	}
	if res.IsError {
		return "", fmt.Errorf("转换失败: %s", truncate(res.Text, 200))
	}
	return res.Text, nil
}

// shellQuote 用单引号安全包裹路径，防注入/空格。
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// BrowserInfo 沙箱浏览器信息(含 VNC 直播地址、CDP、视口)。
type BrowserInfo struct {
	UserAgent string `json:"user_agent"`
	CDPURL    string `json:"cdp_url"`
	VNCURL    string `json:"vnc_url"`
	Viewport  struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"viewport"`
}

// GetBrowserInfo 取浏览器信息(VNC 直播 URL 等)。best-effort。
func (c *Client) GetBrowserInfo(ctx context.Context) (*BrowserInfo, error) {
	tok, err := c.token()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/browser/info", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("browser/info HTTP %d", resp.StatusCode)
	}
	var out struct {
		Success bool         `json:"success"`
		Data    *BrowserInfo `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.Data == nil {
		return nil, fmt.Errorf("解析 browser/info 失败")
	}
	return out.Data, nil
}

// PublicBaseURL 返回配置的沙箱基址(用于拼 VNC 直播链接给前端)。
func (c *Client) PublicBaseURL() string { return c.baseURL }

// MintVNCURL 现签一个短时票据，拼出可直接放进 iframe 的 VNC 直播 URL(带 ?ticket=)。
// 票据机制：VNC 页在 JWT 网关后，iframe 不能带 Bearer，改用 POST /tickets 换短时 ticket 走 query 放行。
func (c *Client) MintVNCURL(ctx context.Context) (string, error) {
	tok, err := c.token()
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/tickets", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("mint ticket HTTP %d", resp.StatusCode)
	}
	var t struct {
		Ticket string `json:"ticket"`
	}
	if err := json.Unmarshal(body, &t); err != nil || t.Ticket == "" {
		return "", fmt.Errorf("解析 ticket 失败")
	}
	// ticket 要出现在两处：
	//  1) ?ticket= —— 让 /vnc/index.html 这个 HTML 过 JWT 网关(iframe 不能带 Bearer)
	//  2) path=websockify?ticket= —— noVNC 用 path 参数拼 ws URL，使 /websockify 这条 ws 也带上票据过网关
	//     (否则 HTML 能加载但 ws 连不上 → “无法连接到服务器”)
	// URL 用 publicBaseURL(浏览器可达；https 反代带路径前缀时 ws path 也要带前缀)。
	return fmt.Sprintf("%s/vnc/index.html?autoconnect=true&resize=scale&ticket=%s&path=%s",
		c.publicBaseURL, t.Ticket, url.QueryEscape(vncWSPath(c.publicBaseURL, t.Ticket))), nil
}

// vncWSPath 计算 noVNC 的 websocket path 参数(相对 host 根)。
// base-url 带路径前缀时(如 https://host/sandbox 经 nginx 剥前缀反代)，ws 路径也必须带同一前缀，
// 否则 noVNC 会连 wss://host/websockify 而非 wss://host/sandbox/websockify。
func vncWSPath(baseURL, ticket string) string {
	ws := "websockify?ticket=" + ticket
	if u, err := url.Parse(baseURL); err == nil {
		if prefix := strings.Trim(u.Path, "/"); prefix != "" {
			return prefix + "/" + ws
		}
	}
	return ws
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
