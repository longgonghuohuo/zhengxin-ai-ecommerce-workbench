package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// WebFetchTool 网页正文阅读工具：读取指定 URL 的页面正文（HTML→纯文本，自动识别编码，截断）。
//
// 与 web_search 组成行业标配的「搜索+读全文」两段式：search 只回摘要片段，模型对最相关的
// 链接调用本工具读取全文后再回答。与 web_search 共用联网开关(webSearchEnabledFromCtx)。
//
// 安全：URL 由模型（进而可能由用户输入）驱动，服务端发起请求存在 SSRF 风险——
// 拨号层校验解析后的 IP，回环/内网/链路本地地址一律拒绝（重定向的每一跳都会重新拨号校验）。

const (
	webFetchMaxBody  = 4 << 20 // 响应体读取上限 4MB
	webFetchMaxRunes = 8000    // 正文输出截断（约几千 token）
)

// webFetchDialControl 在连接建立前校验目标 IP：拒绝回环/内网/链路本地/未指定地址。
// 挂在 Dialer.Control 上意味着 DNS 解析后的真实 IP 才是被校验对象，重定向逐跳生效。
func webFetchDialControl(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("非法目标地址: %s", address)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("目标地址未解析为 IP: %s", host)
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("禁止访问内网地址: %s", host)
	}
	return nil
}

// serpPatterns 搜索引擎结果页特征：host 后缀 → 命中即拒的路径前缀（空串=整站拒绝）。
// 模型拿到 URL 抓取能力后有强烈的「自己拼 SERP 当搜索引擎」倾向，这类页面反爬必拦
// (400/验证码/乱码)，白白烧轮次；正确姿势是 web_search(知乎接口，一次返回结构化结果)。
// 注意只拦搜索入口，不拦同域内容站(如 baijiahao.baidu.com、tieba.baidu.com 不在列)。
var serpPatterns = map[string][]string{
	"www.baidu.com":       {"/s", "/baidu"},
	"m.baidu.com":         {"/s"},
	"www.bing.com":        {"/search", "/news/search"},
	"cn.bing.com":         {"/search", "/news/search"},
	"www.sogou.com":       {"/web", "/sogou"},
	"m.sogou.com":         {"/web"},
	"www.google.com":      {"/search"},
	"www.so.com":          {"/s"},
	"m.so.com":            {"/s"},
	"duckduckgo.com":      {""},
	"html.duckduckgo.com": {""},
	"search.yahoo.com":    {""},
	"yandex.com":          {"/search"},
	"s.weibo.com":         {""},
	"quark.sm.cn":         {""},
}

// isSearchEngineResultPage 判断 URL 是否是搜索引擎结果页。
func isSearchEngineResultPage(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	prefixes, ok := serpPatterns[host]
	if !ok {
		return false
	}
	for _, p := range prefixes {
		if p == "" || strings.HasPrefix(u.Path, p) {
			return true
		}
	}
	return false
}

var webFetchClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 8 * time.Second,
			Control: webFetchDialControl,
		}).DialContext,
		MaxIdleConns:        10,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 8 * time.Second,
	},
}

// WebFetchTool 网页阅读工具实体。
type WebFetchTool struct{}

// Info 返回工具信息。
func (t *WebFetchTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "web_fetch",
		Desc: "读取指定网页 URL 的正文全文。仅两种场景调用：1) web_search 命中结果只有摘要，需要细节时对最相关的 1-2 条链接调用；" +
			"2) 用户消息里直接给了链接需要阅读其内容时。返回页面标题与正文纯文本（超长会截断）。" +
			"【严禁】把本工具当搜索引擎用——不要自己拼百度/必应/搜狗/Google 等搜索结果页 URL 来抓（一律被反爬拦截且会被本工具拒绝），搜索必须调用 web_search 工具。也不要用于下载文件或访问需要登录的页面。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"url": {Type: "string", Desc: "要读取的网页完整 URL(http/https)", Required: true},
		}),
	}, nil
}

type webFetchParams struct {
	Url string `json:"url"`
}

// InvokableRun 抓取并抽取正文。失败以描述性文本返回（nil error），让模型自纠而非中断整轮。
func (t *WebFetchTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in webFetchParams
	if err := json.Unmarshal([]byte(params), &in); err != nil {
		return "web_fetch 调用失败：参数不是合法JSON，请以 {\"url\":\"https://...\"} 形式重新调用。", nil
	}
	in.Url = strings.TrimSpace(in.Url)
	u, err := url.Parse(in.Url)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "读取失败：url 必须是合法的 http/https 链接", nil
	}
	if isSearchEngineResultPage(u) {
		return "已拒绝：web_fetch 不能抓取搜索引擎结果页（必被反爬拦截）。要搜索请立即调用 web_search 工具" +
			"（参数 {\"query\":\"关键词\"}，一次即返回带标题/摘要/链接的结构化结果），拿到结果后再对具体内容页链接使用 web_fetch。", nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "读取失败：" + err.Error(), nil
	}
	// 部分站点屏蔽默认 Go UA，伪装成常规浏览器
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,*/*;q=0.5")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.6")

	resp, err := webFetchClient.Do(req)
	if err != nil {
		global.GVA_LOG.Warn("web_fetch 请求失败", zap.Error(err), zap.String("url", in.Url))
		return "读取失败：" + err.Error(), nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "读取失败：目标页面返回 HTTP " + resp.Status, nil
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	body := io.LimitReader(resp.Body, webFetchMaxBody)

	var title, content string
	switch {
	case strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml"):
		// charset.NewReader 按 Content-Type/meta/BOM 自动识别编码（GBK 等中文站点常见）
		decoded, cerr := charset.NewReader(body, resp.Header.Get("Content-Type"))
		if cerr != nil {
			decoded = body
		}
		title, content = extractHTMLText(decoded)
	case strings.Contains(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml"):
		raw, rerr := io.ReadAll(body)
		if rerr != nil {
			return "读取失败：读取响应出错 " + rerr.Error(), nil
		}
		content = string(raw)
	default:
		return "读取失败：不支持的内容类型 " + ct + "（只支持网页/文本类内容，不能下载文件）", nil
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return "读取成功但未抽取到正文（页面可能是纯 JS 渲染或反爬）。可换一条 web_search 结果链接重试。", nil
	}
	truncated := false
	if r := []rune(content); len(r) > webFetchMaxRunes {
		content = string(r[:webFetchMaxRunes]) + "…"
		truncated = true
	}

	out, err := json.Marshal(map[string]any{
		"url":       in.Url,
		"title":     title,
		"content":   content,
		"truncated": truncated,
	})
	if err != nil {
		return "读取失败：结果序列化出错", nil
	}
	return string(out), nil
}

// htmlSkipTags 不参与正文抽取的标签（脚本/样式/导航等噪声）。
var htmlSkipTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "iframe": true,
	"svg": true, "head": true, "nav": true, "footer": true, "form": true,
}

// htmlBlockTags 视作换行边界的块级标签。
var htmlBlockTags = map[string]bool{
	"p": true, "div": true, "br": true, "li": true, "tr": true, "section": true, "article": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "blockquote": true, "pre": true,
}

// extractHTMLText 用 tokenizer 流式抽取 <title> 与可见正文文本。
func extractHTMLText(r io.Reader) (title, content string) {
	z := html.NewTokenizer(r)
	var b strings.Builder
	skipDepth := 0
	inTitle := false
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			return title, collapseWhitespace(b.String())
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if htmlSkipTags[tag] && tt == html.StartTagToken {
				skipDepth++
			}
			if tag == "title" && tt == html.StartTagToken {
				inTitle = true
			}
			if htmlBlockTags[tag] {
				b.WriteByte('\n')
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			tag := string(name)
			if htmlSkipTags[tag] && skipDepth > 0 {
				skipDepth--
			}
			if tag == "title" {
				inTitle = false
			}
			if htmlBlockTags[tag] {
				b.WriteByte('\n')
			}
		case html.TextToken:
			text := string(z.Text())
			if inTitle {
				if t := strings.TrimSpace(text); t != "" && title == "" {
					title = t
				}
				continue
			}
			if skipDepth == 0 {
				b.WriteString(text)
			}
		}
	}
}

// collapseWhitespace 逐行 trim 并压缩连续空行，保持段落结构又不浪费 token。
func collapseWhitespace(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
			}
			blank = true
			continue
		}
		blank = false
		out = append(out, ln)
	}
	return strings.Join(out, "\n")
}

// CreateWebFetchTool 网页阅读工具工厂函数。
func CreateWebFetchTool() tool.BaseTool {
	return &WebFetchTool{}
}
