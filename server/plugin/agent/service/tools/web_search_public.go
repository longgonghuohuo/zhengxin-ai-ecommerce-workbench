package tools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html/charset"
)

// 对外复用的全网搜索入口。
//
// web_search 工具本身是给模型调的（入参出参都是 JSON 文本），业务插件想直接搜网页时
// 没法复用。这里把「解析当前引擎 → 分发到具体引擎实现」这段能力以普通函数暴露出来，
// 业务插件(如 dy 素材夹的「全网找素材」)单向 import agent 即可使用，
// 引擎仍由「模型管理 → 默认搜索引擎」统一切换(知乎/博查/brave/tavily)，调用方无需关心。

// WebHit 一条搜索命中（字段与工具输出保持一致，便于前端复用同一渲染）。
type WebHit struct {
	Title     string `json:"title"`
	Url       string `json:"url"`
	Snippet   string `json:"snippet,omitempty"`
	Author    string `json:"author,omitempty"`
	EditTime  string `json:"editTime,omitempty"`
	Authority string `json:"authority,omitempty"`
}

// SearchWeb 用当前生效的搜索引擎做一次全网搜索。
// 返回错误的场景：query 为空、引擎报错（错误文本由各引擎实现给出，直接透给调用方展示）。
func SearchWeb(ctx context.Context, query string, count int) ([]WebHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("搜索词不能为空")
	}
	if count <= 0 {
		count = 10
	}
	if count > 30 {
		count = 30
	}

	engine := resolveSearchEngine(ctx)
	var hits []webSearchHit
	var errText string
	switch engine.Type {
	case "bocha":
		hits, errText = bochaSearch(ctx, engine, query, count)
	case "brave":
		hits, errText = braveSearch(ctx, engine, query, count)
	case "tavily":
		hits, errText = tavilySearch(ctx, engine, query, count)
	default:
		hits, errText = zhihuSearch(ctx, engine, query, count)
	}
	if errText != "" {
		return nil, errors.New(errText)
	}

	out := make([]WebHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, WebHit{
			Title:     h.Title,
			Url:       h.Url,
			Snippet:   h.Snippet,
			Author:    h.Author,
			EditTime:  h.EditTime,
			Authority: h.Authority,
		})
	}
	return out, nil
}

// CurrentSearchEngineType 返回当前生效的搜索引擎类型(zhihu/bocha/brave/tavily)，供 UI 标注来源。
func CurrentSearchEngineType(ctx context.Context) string {
	return resolveSearchEngine(ctx).Type
}

// FetchWebPage 抓取一个网页并抽出「标题 + 正文纯文本」，供业务插件复用
// （如 dy 素材夹收藏一条普通网页链接时，把正文存成可用素材）。
//
// 完整复用 web_fetch 工具的既有实现：SSRF 内网拦截(Dialer.Control)、编码自动识别(GBK 等)、
// HTML→纯文本抽取、体积上限。maxRunes<=0 时用工具默认截断。
func FetchWebPage(ctx context.Context, rawURL string, maxRunes int) (title, content string, err error) {
	u, perr := url.Parse(strings.TrimSpace(rawURL))
	if perr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", errors.New("必须是合法的 http/https 链接")
	}
	if isSearchEngineResultPage(u) {
		return "", "", errors.New("不支持抓取搜索引擎结果页")
	}

	req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if rerr != nil {
		return "", "", rerr
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,*/*;q=0.5")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.6")

	resp, derr := webFetchClient.Do(req)
	if derr != nil {
		return "", "", derr
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", "", fmt.Errorf("目标页面返回 HTTP %s", resp.Status)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	body := io.LimitReader(resp.Body, webFetchMaxBody)
	switch {
	case strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml"):
		decoded, cerr := charset.NewReader(body, resp.Header.Get("Content-Type"))
		if cerr != nil {
			decoded = body
		}
		title, content = extractHTMLText(decoded)
	case strings.Contains(ct, "text/") || strings.Contains(ct, "json") || strings.Contains(ct, "xml"):
		raw, ierr := io.ReadAll(body)
		if ierr != nil {
			return "", "", ierr
		}
		content = string(raw)
	default:
		return "", "", fmt.Errorf("不支持的内容类型 %s", ct)
	}

	content = strings.TrimSpace(content)
	if content == "" {
		return title, "", errors.New("未抽取到正文(页面可能是纯 JS 渲染或反爬)")
	}
	if maxRunes <= 0 {
		maxRunes = webFetchMaxRunes
	}
	if r := []rune(content); len(r) > maxRunes {
		content = string(r[:maxRunes])
	}
	return title, content, nil
}
