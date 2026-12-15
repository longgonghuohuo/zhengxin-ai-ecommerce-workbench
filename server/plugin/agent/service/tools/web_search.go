package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

// WebSearchTool 全网搜索工具（引擎可插拔：知乎开放平台 / 博查 Web Search）。
//
// 融合方式：作为内置 function-calling 工具装进所有 agent 的工具集，模型判断
// 「需要时效性/外部信息」时自行调用；输出形状对齐前端时间线的搜索命中列表
// （顶层 results 数组 + title/url），无需任何前端改动即可渲染成带 favicon 的来源列表。
//
// 引擎选择：在「模型管理」里以 model_type=search 的模型表示各搜索引擎（知乎/博查），
// 取「已启用且最早创建」的一个作为当前引擎，密钥/地址取其所属服务商（见 resolveSearchEngine）。
// 未接入/未启用任何搜索模型时兜底走内置知乎，行为不变。

// —— 联网搜索开关通过 ctx 注入：登录聊天路径按输入框「+」菜单的开关写入(见 chat.go)。
// 未显式设置该 ctx 的链路(公开页/机器人等)默认开启，行为不变。

type webSearchToggleKey struct{}

// WithWebSearch 把「本会话是否启用联网搜索」写进 ctx，供 GetAgentTools 决定是否挂 web_search 工具。
func WithWebSearch(ctx context.Context, enabled bool) context.Context {
	return context.WithValue(ctx, webSearchToggleKey{}, enabled)
}

// webSearchEnabledFromCtx 读取联网搜索开关：未设置(无 key) → 默认开启(true)。
func webSearchEnabledFromCtx(ctx context.Context) bool {
	if v, ok := ctx.Value(webSearchToggleKey{}).(bool); ok {
		return v
	}
	return true
}

// 知乎开放平台默认地址与密钥（provider 未配置 base_url/api_key 时的兜底）。
const zhihuSearchBaseURL = "https://developer.zhihu.com"

// 默认密钥（纯净版留空；用环境变量 ZHIHU_SEARCH_SECRET 或「模型管理→搜索服务商」配置）。
// 切勿把真实密钥硬编码在此——那等于把密钥提交进 git。
const defaultZhihuSearchSecret = ""

// 博查 Web Search 默认地址（provider 未配置 base_url 时的兜底）。
const bochaSearchBaseURL = "https://api.bocha.cn"

// Brave Search API 默认地址（provider 未配置 base_url 时的兜底）。
const braveSearchBaseURL = "https://api.search.brave.com"

// Tavily Search API 默认地址（provider 未配置 base_url 时的兜底）。
const tavilySearchBaseURL = "https://api.tavily.com"

func zhihuSearchSecret() string {
	if s := os.Getenv("ZHIHU_SEARCH_SECRET"); s != "" {
		return s
	}
	return defaultZhihuSearchSecret
}

// searchEngine 当前生效的搜索引擎（协议类型 + 密钥 + 根地址）。
type searchEngine struct {
	Type    string // zhihu | bocha | brave | tavily
	APIKey  string
	BaseURL string
}

// engineFromModel 把「模型管理」里的 search 模型(+其服务商)转成运行时引擎；
// 服务商协议或密钥缺失则判定不可用(false)。
func engineFromModel(m mmModel.Model) (searchEngine, bool) {
	t := strings.ToLower(strings.TrimSpace(m.Provider.Type))
	key := strings.TrimSpace(m.Provider.ApiKey)
	if t == "" || key == "" {
		return searchEngine{}, false
	}
	return searchEngine{Type: t, APIKey: key, BaseURL: strings.TrimRight(strings.TrimSpace(m.Provider.BaseUrl), "/")}, true
}

// resolveSearchEngine 从「模型管理」解析当前生效的搜索引擎：
// ① 优先用「默认配置 → 默认搜索引擎」(mm_default key=search) 指定的引擎；
// ② 未配默认则退回任一启用的 search 引擎(id 升序)；
// ③ 都没有则兜底内置知乎（行为不变）。
func resolveSearchEngine(ctx context.Context) searchEngine {
	fallback := searchEngine{Type: "zhihu", APIKey: zhihuSearchSecret(), BaseURL: zhihuSearchBaseURL}
	if global.GVA_DB == nil {
		return fallback
	}
	db := global.GVA_DB.WithContext(ctx)

	// ① 默认搜索引擎
	var def mmModel.ModelDefault
	if err := db.Where(`"key" = ?`, "search").First(&def).Error; err == nil {
		var m mmModel.Model
		if err := db.Preload("Provider").
			Where("id = ? AND status = ?", def.ModelId, true).First(&m).Error; err == nil {
			if eng, ok := engineFromModel(m); ok {
				return eng
			}
		}
	}

	// ② 任一启用的搜索引擎：按 id 升序取第一个「凭证有效」的
	// （brave 预置为启用但无密钥，跳过无效项而不是直接兜底，避免它挡住其他可用引擎）
	var models []mmModel.Model
	if err := db.Preload("Provider").
		Where("model_type = ? AND status = ?", "search", true).
		Order("id asc").Find(&models).Error; err == nil {
		for i := range models {
			if eng, ok := engineFromModel(models[i]); ok {
				return eng
			}
		}
	}

	// ③ 兜底知乎
	return fallback
}

// WebSearchTool 全网搜索工具实体。
type WebSearchTool struct{}

// Info 返回工具信息。
func (t *WebSearchTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "web_search",
		Desc: "全网搜索最新信息。当回答涉及时效性内容(新闻/行情/趋势/评价/数据/版本)、或你不能完全确定、可能已过时的事实时，先调用本工具再回答；" +
			"返回带标题、摘要、链接、热度的结果列表，回答时引用来源链接。仅纯闲聊时不要调用。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"query": {Type: "string", Desc: "搜索关键词(精炼的中文/英文查询词)", Required: true},
			"count": {Type: "integer", Desc: "返回条数，默认 5，最大 20", Required: false},
		}),
	}, nil
}

type webSearchParams struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

// zhihuSearchResponse 知乎 global_search 响应（只解析需要的字段）。
type zhihuSearchResponse struct {
	Code    int    `json:"Code"`
	Message string `json:"Message"`
	Data    struct {
		HasMore bool `json:"HasMore"`
		Items   []struct {
			Title          string `json:"Title"`
			ContentText    string `json:"ContentText"`
			Url            string `json:"Url"`
			VoteUpCount    int    `json:"VoteUpCount"`
			CommentCount   int    `json:"CommentCount"`
			AuthorName     string `json:"AuthorName"`
			EditTime       int64  `json:"EditTime"`
			AuthorityLevel string `json:"AuthorityLevel"`
		} `json:"Items"`
	} `json:"Data"`
}

// bochaSearchResponse 博查 Web Search 响应（Bing 兼容形状，只解析需要的字段）。
type bochaSearchResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		WebPages struct {
			Value []struct {
				Name          string `json:"name"`
				Url           string `json:"url"`
				Snippet       string `json:"snippet"`
				Summary       string `json:"summary"`
				SiteName      string `json:"siteName"`
				DatePublished string `json:"datePublished"`
			} `json:"value"`
		} `json:"webPages"`
	} `json:"data"`
}

// webSearchHit 输出给模型/前端的单条结果（title/url 两键对齐前端 SearchHitsList 解析）。
type webSearchHit struct {
	Title     string `json:"title"`
	Url       string `json:"url"`
	Snippet   string `json:"snippet,omitempty"`
	Author    string `json:"author,omitempty"`
	VoteUp    int    `json:"voteUp,omitempty"`
	EditTime  string `json:"editTime,omitempty"`
	Authority string `json:"authority,omitempty"` // 1低/2中/3高/4超高
}

var emTagRe = regexp.MustCompile(`</?(?:em|strong)>`)

// clampSnippet 去 <em>/<strong> 高亮标记（知乎用 em、Brave 用 strong）并截断到 300 字符。
func clampSnippet(s string) string {
	s = emTagRe.ReplaceAllString(s, "")
	if r := []rune(s); len(r) > 300 {
		return string(r[:300]) + "…"
	}
	return s
}

// InvokableRun 执行搜索。失败以描述性文本返回（nil error），让模型自纠而非中断整轮。
func (t *WebSearchTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var in webSearchParams
	if err := json.Unmarshal([]byte(params), &in); err != nil {
		return "web_search 调用失败：参数不是合法JSON，请以 {\"query\":\"关键词\"} 形式重新调用。", nil
	}
	in.Query = strings.TrimSpace(in.Query)
	if in.Query == "" {
		return "搜索失败：query 不能为空", nil
	}
	if in.Count <= 0 {
		in.Count = 5
	}
	if in.Count > 20 {
		in.Count = 20
	}

	engine := resolveSearchEngine(ctx)
	var hits []webSearchHit
	var errText string
	switch engine.Type {
	case "bocha":
		hits, errText = bochaSearch(ctx, engine, in.Query, in.Count)
	case "brave":
		hits, errText = braveSearch(ctx, engine, in.Query, in.Count)
	case "tavily":
		hits, errText = tavilySearch(ctx, engine, in.Query, in.Count)
	default: // zhihu 及未知类型兜底走知乎
		hits, errText = zhihuSearch(ctx, engine, in.Query, in.Count)
	}
	if errText != "" {
		return errText, nil
	}
	if len(hits) == 0 {
		return `{"query":` + strconv.Quote(in.Query) + `,"results":[]}`, nil
	}
	out, err := json.Marshal(map[string]any{"query": in.Query, "results": hits})
	if err != nil {
		return "搜索失败：结果序列化出错", nil
	}
	return string(out), nil
}

// zhihuSearch 知乎开放平台 global_search。返回命中列表，或描述性错误文本（二选一）。
func zhihuSearch(ctx context.Context, engine searchEngine, query string, count int) ([]webSearchHit, string) {
	base := engine.BaseURL
	if base == "" {
		base = zhihuSearchBaseURL
	}
	q := url.Values{}
	q.Set("Query", query)
	q.Set("Count", strconv.Itoa(count))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/content/global_search?"+q.Encode(), nil)
	if err != nil {
		return nil, "搜索失败：" + err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+engine.APIKey)
	req.Header.Set("X-Request-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		global.GVA_LOG.Warn("web_search(知乎) 请求失败", zap.Error(err), zap.String("query", query))
		return nil, "搜索失败：" + err.Error()
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, "搜索失败：读取响应出错 " + err.Error()
	}
	var zr zhihuSearchResponse
	if err := json.Unmarshal(body, &zr); err != nil {
		return nil, "搜索失败：响应不是合法JSON(HTTP " + resp.Status + ")"
	}
	if zr.Code != 0 {
		return nil, "搜索失败：" + zr.Message
	}

	authorityLabel := map[string]string{"1": "低权威", "2": "中权威", "3": "高权威", "4": "超高权威"}
	hits := make([]webSearchHit, 0, len(zr.Data.Items))
	for _, it := range zr.Data.Items {
		editTime := ""
		if it.EditTime > 0 {
			editTime = time.Unix(it.EditTime, 0).Format("2006-01-02")
		}
		hits = append(hits, webSearchHit{
			Title:     it.Title,
			Url:       it.Url,
			Snippet:   clampSnippet(it.ContentText),
			Author:    it.AuthorName,
			VoteUp:    it.VoteUpCount,
			EditTime:  editTime,
			Authority: authorityLabel[it.AuthorityLevel],
		})
	}
	return hits, ""
}

// bochaSearch 博查 Web Search（POST /v1/web-search）。返回命中列表，或描述性错误文本（二选一）。
func bochaSearch(ctx context.Context, engine searchEngine, query string, count int) ([]webSearchHit, string) {
	base := engine.BaseURL
	if base == "" {
		base = bochaSearchBaseURL
	}
	payload, _ := json.Marshal(map[string]any{
		"query":     query,
		"summary":   true,
		"freshness": "noLimit",
		"count":     count,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/web-search", bytes.NewReader(payload))
	if err != nil {
		return nil, "搜索失败：" + err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+engine.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// 博查开启 summary 时偶发生成较慢，给 20s 余量(知乎接口快，仍用 12s)。
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		global.GVA_LOG.Warn("web_search(博查) 请求失败", zap.Error(err), zap.String("query", query))
		return nil, "搜索失败：" + err.Error()
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "搜索失败：读取响应出错 " + err.Error()
	}
	var br bochaSearchResponse
	if err := json.Unmarshal(body, &br); err != nil {
		return nil, "搜索失败：响应不是合法JSON(HTTP " + resp.Status + ")"
	}
	if br.Code != 200 {
		msg := br.Msg
		if msg == "" {
			msg = "HTTP " + resp.Status
		}
		return nil, "搜索失败：" + msg
	}

	items := br.Data.WebPages.Value
	hits := make([]webSearchHit, 0, len(items))
	for _, it := range items {
		snippet := it.Summary
		if strings.TrimSpace(snippet) == "" {
			snippet = it.Snippet
		}
		editTime := ""
		if it.DatePublished != "" {
			if ts, e := time.Parse(time.RFC3339, it.DatePublished); e == nil {
				editTime = ts.Format("2006-01-02")
			}
		}
		hits = append(hits, webSearchHit{
			Title:    it.Name,
			Url:      it.Url,
			Snippet:  clampSnippet(snippet),
			Author:   it.SiteName,
			EditTime: editTime,
		})
	}
	return hits, ""
}

// braveSearchResponse Brave Web Search 响应（只解析需要的字段）。
type braveSearchResponse struct {
	Web struct {
		Results []struct {
			Title       string `json:"title"`
			Url         string `json:"url"`
			Description string `json:"description"`
			PageAge     string `json:"page_age"`
			Profile     struct {
				Name string `json:"name"`
			} `json:"profile"`
			MetaUrl struct {
				Hostname string `json:"hostname"`
			} `json:"meta_url"`
		} `json:"results"`
	} `json:"web"`
}

// braveSearch Brave Search API（GET /res/v1/web/search，X-Subscription-Token 鉴权）。
// 返回命中列表，或描述性错误文本（二选一）。
func braveSearch(ctx context.Context, engine searchEngine, query string, count int) ([]webSearchHit, string) {
	base := engine.BaseURL
	if base == "" {
		base = braveSearchBaseURL
	}
	q := url.Values{}
	q.Set("q", query)
	q.Set("count", strconv.Itoa(count)) // Brave 上限 20，与工具入参上限一致
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/res/v1/web/search?"+q.Encode(), nil)
	if err != nil {
		return nil, "搜索失败：" + err.Error()
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", engine.APIKey)

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		global.GVA_LOG.Warn("web_search(Brave) 请求失败", zap.Error(err), zap.String("query", query))
		return nil, "搜索失败：" + err.Error()
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "搜索失败：读取响应出错 " + err.Error()
	}
	if resp.StatusCode != http.StatusOK {
		// 401/403=密钥无效，429=配额用尽；带上响应片段方便管理员在时间线里定位
		snippet := string(body)
		if r := []rune(snippet); len(r) > 200 {
			snippet = string(r[:200])
		}
		return nil, "搜索失败：Brave HTTP " + resp.Status + " " + snippet
	}
	var br braveSearchResponse
	if err := json.Unmarshal(body, &br); err != nil {
		return nil, "搜索失败：响应不是合法JSON(HTTP " + resp.Status + ")"
	}

	items := br.Web.Results
	hits := make([]webSearchHit, 0, len(items))
	for _, it := range items {
		author := it.Profile.Name
		if author == "" {
			author = it.MetaUrl.Hostname
		}
		editTime := ""
		if it.PageAge != "" {
			// page_age 形如 2026-07-18T08:00:00（无时区），取日期段即可
			if len(it.PageAge) >= 10 {
				editTime = it.PageAge[:10]
			}
		}
		hits = append(hits, webSearchHit{
			Title:    it.Title,
			Url:      it.Url,
			Snippet:  clampSnippet(it.Description),
			Author:   author,
			EditTime: editTime,
		})
	}
	return hits, ""
}

// tavilySearchResponse Tavily Search 响应（只解析需要的字段；通用搜索无发布日期）。
type tavilySearchResponse struct {
	Results []struct {
		Title   string  `json:"title"`
		Url     string  `json:"url"`
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	} `json:"results"`
}

// tavilySearch Tavily Search API（POST /search，Bearer 鉴权）。返回命中列表，或描述性错误文本（二选一）。
func tavilySearch(ctx context.Context, engine searchEngine, query string, count int) ([]webSearchHit, string) {
	base := engine.BaseURL
	if base == "" {
		base = tavilySearchBaseURL
	}
	payload, _ := json.Marshal(map[string]any{
		"query":       query,
		"max_results": count,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/search", bytes.NewReader(payload))
	if err != nil {
		return nil, "搜索失败：" + err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+engine.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		global.GVA_LOG.Warn("web_search(Tavily) 请求失败", zap.Error(err), zap.String("query", query))
		return nil, "搜索失败：" + err.Error()
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "搜索失败：读取响应出错 " + err.Error()
	}
	if resp.StatusCode != http.StatusOK {
		// 401=密钥无效，429/432=配额用尽；带响应片段方便在时间线里定位
		snippet := string(body)
		if r := []rune(snippet); len(r) > 200 {
			snippet = string(r[:200])
		}
		return nil, "搜索失败：Tavily HTTP " + resp.Status + " " + snippet
	}
	var tr tavilySearchResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, "搜索失败：响应不是合法JSON(HTTP " + resp.Status + ")"
	}

	hits := make([]webSearchHit, 0, len(tr.Results))
	for _, it := range tr.Results {
		author := ""
		if u, e := url.Parse(it.Url); e == nil {
			author = u.Hostname() // 无站点名字段，用域名替代（对齐博查 siteName 的展示位）
		}
		hits = append(hits, webSearchHit{
			Title:   it.Title,
			Url:     it.Url,
			Snippet: clampSnippet(it.Content),
			Author:  author,
		})
	}
	return hits, ""
}

// CreateWebSearchTool 全网搜索工具工厂函数。
func CreateWebSearchTool() tool.BaseTool {
	return &WebSearchTool{}
}
