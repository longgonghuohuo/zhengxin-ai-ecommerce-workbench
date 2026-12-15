package sandbox

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/config"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gopkg.in/yaml.v3"
)

// testClient 构造一个直连指定 sandbox 的客户端(整合测试用)。
func testClient(t *testing.T) *Client {
	t.Helper()
	url := os.Getenv("SANDBOX_TEST_URL")
	keyFile := os.Getenv("SANDBOX_TEST_KEY")
	if url == "" || keyFile == "" {
		t.Skip("跳过 sandbox 整合测试：需设 SANDBOX_TEST_URL + SANDBOX_TEST_KEY")
	}
	pem, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatalf("读私钥失败: %v", err)
	}
	priv, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		t.Fatalf("解析私钥失败: %v", err)
	}
	return &Client{baseURL: strings.TrimRight(url, "/"), priv: priv, http: &http.Client{Timeout: 60 * time.Second}}
}

// —— 单元测试：token 签发是合法 RS256，可被公钥验签 ——

func TestTokenRS256Verifiable(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{priv: priv}
	tok, err := c.token()
	if err != nil {
		t.Fatalf("签发失败: %v", err)
	}
	parsed, err := jwt.Parse(tok, func(tk *jwt.Token) (any, error) {
		if _, ok := tk.Method.(*jwt.SigningMethodRSA); !ok {
			t.Fatalf("算法非 RSA: %v", tk.Method.Alg())
		}
		return &priv.PublicKey, nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("公钥验签失败: %v valid=%v", err, parsed.Valid)
	}
	claims := parsed.Claims.(jwt.MapClaims)
	if claims["sub"] != "nuwa-agent" {
		t.Fatalf("sub 不对: %v", claims["sub"])
	}
	if _, ok := claims["exp"]; !ok {
		t.Fatal("缺 exp 声明")
	}
}

// —— 单元测试：Jupyter 响应结构解析(含 stream / error / image 富输出) ——

func TestJupyterResponseUnmarshal(t *testing.T) {
	raw := `{"success":true,"message":"ok","data":{"session_id":"s1","status":"ok","outputs":[
		{"output_type":"stream","name":"stdout","text":"42\n"},
		{"output_type":"error","ename":"ValueError","evalue":"boom","traceback":["a","b"]},
		{"output_type":"display_data","data":{"image/png":"AAAA","text/plain":"<Figure>"}}
	]}}`
	var r JupyterResult
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if !r.Success || r.Data.SessionID != "s1" || len(r.Data.Outputs) != 3 {
		t.Fatalf("字段不对: %+v", r.Data)
	}
	if r.Data.Outputs[0].Text != "42\n" || r.Data.Outputs[1].Ename != "ValueError" {
		t.Fatalf("输出解析不对: %+v", r.Data.Outputs)
	}
	if png, _ := r.Data.Outputs[2].Data["image/png"].(string); png != "AAAA" {
		t.Fatalf("image/png 解析不对: %+v", r.Data.Outputs[2].Data)
	}
}

func TestShellResponseUnmarshal(t *testing.T) {
	raw := `{"success":true,"data":{"session_id":"s1","status":"completed","output":"hi\n","exit_code":0}}`
	var r ShellResult
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Data.Output != "hi\n" || r.Data.ExitCode != 0 {
		t.Fatalf("shell 解析不对: %+v", r.Data)
	}
}

// —— 整合测试(需真实 sandbox)：Jupyter / 会话保持 / Shell / File ——

func TestIntegrationJupyterCompute(t *testing.T) {
	c := testClient(t)
	res, err := c.Jupyter(context.Background(), "print(6*7)", "ut-compute")
	if err != nil {
		t.Fatalf("jupyter 失败: %v", err)
	}
	if !strings.Contains(joinStreams(res), "42") {
		t.Fatalf("期望输出含 42，实际: %s", joinStreams(res))
	}
}

func TestIntegrationJupyterSessionPersist(t *testing.T) {
	c := testClient(t)
	sid := "ut-persist"
	if _, err := c.Jupyter(context.Background(), "x = 123", sid); err != nil {
		t.Fatalf("设变量失败: %v", err)
	}
	res, err := c.Jupyter(context.Background(), "print(x + 1)", sid)
	if err != nil {
		t.Fatalf("读变量失败: %v", err)
	}
	if !strings.Contains(joinStreams(res), "124") {
		t.Fatalf("会话内核状态未保留，期望 124，实际: %s", joinStreams(res))
	}
}

func TestIntegrationJupyterMatplotlibImage(t *testing.T) {
	c := testClient(t)
	// 不强制 Agg：沙箱内核默认 inline 后端会产出 image/png display_data(强制 Agg 反而不出图)。
	// 用唯一 session 避免复用被污染的内核(jupyter 内核状态按 session_id 服务端持久)。
	code := "import matplotlib.pyplot as plt\nplt.plot([1,2,3],[1,4,9])\nplt.show()"
	sid := "ut-plot-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	res, err := c.Jupyter(context.Background(), code, sid)
	if err != nil {
		t.Fatalf("画图失败: %v", err)
	}
	hasImg := false
	for _, o := range res.Data.Outputs {
		if o.Data != nil {
			if png, _ := o.Data["image/png"].(string); png != "" {
				hasImg = true
			}
		}
	}
	if !hasImg {
		t.Fatalf("期望有 image/png 输出，实际: %+v", res.Data.Outputs)
	}
}

func TestIntegrationJupyterError(t *testing.T) {
	c := testClient(t)
	res, err := c.Jupyter(context.Background(), "1/0", "ut-err")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	found := false
	for _, o := range res.Data.Outputs {
		if o.OutputType == "error" && strings.Contains(o.Ename, "ZeroDivision") {
			found = true
		}
	}
	if !found {
		t.Fatalf("期望 ZeroDivisionError，实际: %+v", res.Data.Outputs)
	}
}

func TestIntegrationShell(t *testing.T) {
	c := testClient(t)
	res, err := c.Shell(context.Background(), "echo hello-shell", "ut-shell")
	if err != nil {
		t.Fatalf("shell 失败: %v", err)
	}
	if !strings.Contains(res.Data.Output, "hello-shell") || res.Data.ExitCode != 0 {
		t.Fatalf("shell 结果不对: output=%q exit=%d", res.Data.Output, res.Data.ExitCode)
	}
}

func TestIntegrationFileWriteRead(t *testing.T) {
	c := testClient(t)
	path := "/tmp/ht-sandbox-ut.txt"
	content := "hello-from-agent-test-12345"
	if err := c.WriteFile(context.Background(), path, content); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
	got, err := c.ReadFile(context.Background(), path)
	if err != nil {
		t.Fatalf("读文件失败: %v", err)
	}
	if !strings.Contains(got, content) {
		t.Fatalf("读回内容不含写入值: %q", got)
	}
}

// —— 单元测试：shellQuote 安全包裹路径 ——

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"/tmp/x.xlsx":  "'/tmp/x.xlsx'",
		"/tmp/报表.xlsx": "'/tmp/报表.xlsx'",
		"/tmp/a b.pdf": "'/tmp/a b.pdf'",
		"/tmp/o'brien": `'/tmp/o'\''brien'`,
		"; rm -rf /":   "'; rm -rf /'",
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Fatalf("shellQuote(%q)=%q，期望 %q", in, got, want)
		}
	}
}

// —— 单元测试：VNC ws path 按 base-url 路径前缀拼接 ——

func TestVncWSPath(t *testing.T) {
	if got := vncWSPath("http://1.2.3.4:8080", "T1"); got != "websockify?ticket=T1" {
		t.Fatalf("无前缀: %q", got)
	}
	if got := vncWSPath("https://x.com/sandbox", "T2"); got != "sandbox/websockify?ticket=T2" {
		t.Fatalf("带前缀: %q", got)
	}
	if got := vncWSPath("https://x.com/a/b/", "T3"); got != "a/b/websockify?ticket=T3" {
		t.Fatalf("多级前缀: %q", got)
	}
}

// —— 整合测试：二进制安全下载(写文件→base64 取回→字节一致) ——

func TestIntegrationDownloadFileBytes(t *testing.T) {
	c := testClient(t)
	path := "/tmp/ht-sandbox-dl.txt"
	// 含空格与非 ASCII，验证 shellQuote + base64 往返
	content := "二进制安全 round-trip 测试 líne\nwith newline 12345"
	if err := c.WriteFile(context.Background(), path, content); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
	got, err := c.DownloadFileBytes(context.Background(), path)
	if err != nil {
		t.Fatalf("DownloadFileBytes 失败: %v", err)
	}
	if string(got) != content {
		t.Fatalf("字节不一致:\n got=%q\nwant=%q", string(got), content)
	}
}

// —— 整合测试：文档转 Markdown(写 HTML→convert_to_markdown 取回正文) ——

func TestIntegrationConvertToMarkdown(t *testing.T) {
	c := testClient(t)
	path := "/tmp/ht-conv.html"
	html := "<html><body><h1>心声标题</h1><p>可下载交付物测试段落</p></body></html>"
	if err := c.WriteFile(context.Background(), path, html); err != nil {
		t.Fatalf("写 HTML 失败: %v", err)
	}
	md, err := c.ConvertToMarkdown(context.Background(), "file://"+path)
	if err != nil {
		t.Fatalf("ConvertToMarkdown 失败: %v", err)
	}
	if !strings.Contains(md, "心声标题") {
		t.Fatalf("转换结果缺标题正文: %q", md)
	}
}

// —— 整合测试：UploadBytes 传任意类型到七牛并可回取(需 QINIU_TEST=1，从 ../../../../config.yaml 读七牛配置) ——

func TestIntegrationUploadBytes(t *testing.T) {
	if os.Getenv("QINIU_TEST") == "" {
		t.Skip("跳过七牛上传整合测试：需设 QINIU_TEST=1")
	}
	// 从仓库 config.yaml 载入七牛配置到 global.GVA_CONFIG
	cfgPath := os.Getenv("QINIU_CONFIG")
	if cfgPath == "" {
		wd, _ := os.Getwd()
		cfgPath = filepath.Join(wd, "..", "..", "..", "..", "config.yaml")
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("读 config.yaml 失败: %v", err)
	}
	var parsed struct {
		Qiniu config.Qiniu `yaml:"qiniu"`
	}
	if err := yaml.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("解析 config.yaml 失败: %v", err)
	}
	global.GVA_CONFIG.Qiniu = parsed.Qiniu

	payload := []byte("PK\x03\x04 fake-xlsx bytes 心声报表 12345")
	url, err := UploadBytes(context.Background(), payload, ".xlsx")
	if err != nil {
		t.Fatalf("UploadBytes 失败: %v", err)
	}
	if !strings.HasSuffix(url, ".xlsx") {
		t.Fatalf("key 未带 .xlsx 后缀: %s", url)
	}
	// 回取校验字节一致
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("回取失败: %v", err)
	}
	defer resp.Body.Close()
	got, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(got) != string(payload) {
		t.Fatalf("回取不一致: status=%d got=%q", resp.StatusCode, string(got))
	}
	t.Logf("uploaded ok: %s", url)
}

func joinStreams(res *JupyterResult) string {
	var b strings.Builder
	for _, o := range res.Data.Outputs {
		b.WriteString(o.Text)
		if o.Data != nil {
			if txt, _ := o.Data["text/plain"].(string); txt != "" {
				b.WriteString(txt)
			}
		}
	}
	return b.String()
}
