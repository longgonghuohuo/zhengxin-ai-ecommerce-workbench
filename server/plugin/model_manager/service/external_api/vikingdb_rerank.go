package external_api

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	ProviderTypeVolcengineRerank = "volcengine_rerank"
	defaultVikingDBRerankModel   = "doubao-seed-rerank"
	defaultVikingDBRerankBaseURL = "https://api-knowledgebase.mlp.cn-beijing.volces.com"
	vikingDBRerankPath           = "/api/knowledge/service/rerank"
	vikingDBRegion               = "cn-beijing"
	vikingDBService              = "air"
	maxVikingDBRerankDocuments   = 200
	maxVikingDBRerankResponse    = 1 << 20
)

// RerankDocument is one candidate sent to a rerank provider.
type RerankDocument struct {
	Title   string
	Content string
}

// VikingDBRerankClient calls Volcengine VikingDB's standalone rerank API.
type VikingDBRerankClient struct {
	BaseURL string
	AK      string
	SK      string
	Model   string
	Client  *http.Client
	Now     func() time.Time
}

func NewVikingDBRerankClient(baseURL, ak, sk, modelName string) *VikingDBRerankClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultVikingDBRerankBaseURL
	}
	if strings.TrimSpace(modelName) == "" {
		modelName = defaultVikingDBRerankModel
	}
	return &VikingDBRerankClient{
		BaseURL: baseURL,
		AK:      strings.TrimSpace(ak),
		SK:      strings.TrimSpace(sk),
		Model:   strings.TrimSpace(modelName),
		Client:  newNoRedirectHTTPClient(35 * time.Second),
		Now:     time.Now,
	}
}

func (c *VikingDBRerankClient) Rerank(
	ctx context.Context,
	query string,
	documents []RerankDocument,
) ([]float64, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("重排查询不能为空")
	}
	if len(documents) == 0 {
		return nil, fmt.Errorf("重排文档不能为空")
	}
	if len(documents) > maxVikingDBRerankDocuments {
		return nil, fmt.Errorf("重排文档数量不能超过 %d", maxVikingDBRerankDocuments)
	}
	if c.AK == "" || c.SK == "" {
		return nil, fmt.Errorf("火山重排凭证缺失(需 AK 与 SK)")
	}
	if c.Client == nil {
		return nil, fmt.Errorf("火山重排 HTTP 客户端不能为空")
	}

	type dataItem struct {
		Query   string `json:"query"`
		Content string `json:"content"`
		Title   string `json:"title"`
	}
	items := make([]dataItem, 0, len(documents))
	for i, document := range documents {
		content := strings.TrimSpace(document.Content)
		if content == "" {
			return nil, fmt.Errorf("第 %d 个重排文档内容为空", i+1)
		}
		items = append(items, dataItem{
			Query:   query,
			Content: content,
			Title:   strings.TrimSpace(document.Title),
		})
	}

	payload, err := json.Marshal(struct {
		Datas       []dataItem `json:"datas"`
		RerankModel string     `json:"rerank_model"`
	}{
		Datas:       items,
		RerankModel: c.Model,
	})
	if err != nil {
		return nil, fmt.Errorf("序列化火山重排请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+vikingDBRerankPath,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("创建火山重排请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	signVikingDBRequest(req, payload, c.AK, c.SK, c.now())

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用火山重排失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxVikingDBRerankResponse+1))
	if err != nil {
		return nil, fmt.Errorf("读取火山重排响应失败: %w", err)
	}
	if len(raw) > maxVikingDBRerankResponse {
		return nil, fmt.Errorf("火山重排响应超过 %d 字节限制", maxVikingDBRerankResponse)
	}

	var result struct {
		Code            int    `json:"code"`
		Message         string `json:"message"`
		RequestID       string `json:"requestId"`
		RequestIDLegacy string `json:"request_id"`
		Data            struct {
			Scores     []float64 `json:"scores"`
			TokenUsage int       `json:"tokenUsage"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("解析火山重排响应失败: HTTP=%d", resp.StatusCode)
	}
	requestID := result.RequestID
	if requestID == "" {
		requestID = result.RequestIDLegacy
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, vikingDBRerankError(
			"火山重排请求失败",
			resp.StatusCode,
			result.Code,
			requestID,
			result.Message,
		)
	}
	if result.Code != 0 {
		return nil, vikingDBRerankError(
			"火山重排被拒绝",
			resp.StatusCode,
			result.Code,
			requestID,
			result.Message,
		)
	}
	if len(result.Data.Scores) != len(documents) {
		return nil, fmt.Errorf(
			"火山重排返回分数数量不匹配: got=%d want=%d request_id=%s",
			len(result.Data.Scores),
			len(documents),
			requestID,
		)
	}
	return result.Data.Scores, nil
}

func (c *VikingDBRerankClient) now() time.Time {
	if c.Now == nil {
		return time.Now().UTC()
	}
	return c.Now().UTC()
}

func vikingDBRerankError(prefix string, status, code int, requestID, message string) error {
	requestID = safeHeaderValue(requestID)
	message = truncate(safeHeaderValue(message), 240)
	return fmt.Errorf(
		"%s: HTTP=%d code=%d request_id=%s message=%s",
		prefix,
		status,
		code,
		requestID,
		message,
	)
}

func signVikingDBRequest(req *http.Request, payload []byte, ak, sk string, now time.Time) {
	timestamp := now.UTC().Format("20060102T150405Z")
	date := timestamp[:8]
	payloadHash := sha256Hex(payload)
	req.Header.Set("X-Date", timestamp)
	req.Header.Set("X-Content-Sha256", payloadHash)

	host := req.URL.Host
	if req.Host != "" {
		host = req.Host
	}
	host = normalizeSigningHost(host)
	signedHeaders := []string{"content-type", "host", "x-content-sha256", "x-date"}
	canonicalHeaders := strings.Join([]string{
		"content-type:" + strings.TrimSpace(req.Header.Get("Content-Type")),
		"host:" + host,
		"x-content-sha256:" + payloadHash,
		"x-date:" + timestamp,
		"",
	}, "\n")
	canonicalRequest := strings.Join([]string{
		req.Method,
		normalizedURI(req.URL),
		normalizedQuery(req.URL.Query()),
		canonicalHeaders,
		strings.Join(signedHeaders, ";"),
		payloadHash,
	}, "\n")
	credentialScope := strings.Join(
		[]string{date, vikingDBRegion, vikingDBService, "request"},
		"/",
	)
	stringToSign := strings.Join([]string{
		"HMAC-SHA256",
		timestamp,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	kDate := hmacSHA256([]byte(sk), date)
	kRegion := hmacSHA256(kDate, vikingDBRegion)
	kService := hmacSHA256(kRegion, vikingDBService)
	kSigning := hmacSHA256(kService, "request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
	req.Header.Set(
		"Authorization",
		"HMAC-SHA256 Credential="+ak+"/"+credentialScope+
			", SignedHeaders="+strings.Join(signedHeaders, ";")+
			", Signature="+signature,
	)
}

func normalizeSigningHost(host string) string {
	if parsed, err := url.Parse("https://" + host); err == nil {
		if parsed.Port() == "80" || parsed.Port() == "443" {
			return parsed.Hostname()
		}
	}
	return host
}

func normalizedURI(u *url.URL) string {
	if u.EscapedPath() == "" {
		return "/"
	}
	return u.EscapedPath()
}

func normalizedQuery(values url.Values) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0)
	for _, key := range keys {
		escapedKey := url.QueryEscape(key)
		escapedKey = strings.ReplaceAll(escapedKey, "+", "%20")
		items := append([]string(nil), values[key]...)
		sort.Strings(items)
		for _, value := range items {
			escapedValue := url.QueryEscape(value)
			escapedValue = strings.ReplaceAll(escapedValue, "+", "%20")
			parts = append(parts, escapedKey+"="+escapedValue)
		}
	}
	return strings.Join(parts, "&")
}

func sha256Hex(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}
