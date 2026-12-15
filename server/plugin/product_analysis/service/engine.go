package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	modelManagerModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

const (
	MaxUploadBytes           int64 = 200 * 1024 * 1024
	MaxAnalyzeRequestBytes   int64 = MaxUploadBytes + 1024*1024 // 附加表单字段余量
	MaxNeigongRequestBytes   int64 = 200 * 1024 * 1024
	multipartMemoryBytes     int64 = 32 * 1024 * 1024 // 超出部分落临时文件，避免 200MB 全进内存
	MaxUpstreamResponseBytes int64 = 2 * 1024 * 1024
	MaxKnowledgeContextChars       = 12_000
	MaxKnowledgeBaseIDs            = 5
	// DefaultAnalysisModel 本板块固定使用的模型（对话与看图共用），可用 PRODUCT_ANALYSIS_MODEL 覆盖。
	DefaultAnalysisModel     = "claude-opus-4-7"
	proxyTokenHeader         = "X-Product-Analysis-Token"
	modelAPIKeyHeader        = "X-Nuwa-Model-Api-Key"
	modelBaseURLHeader       = "X-Nuwa-Model-Base-Url"
	modelNameHeader          = "X-Nuwa-Model-Name"
	modelProviderTypeHeader  = "X-Nuwa-Model-Provider-Type"
	visionAPIKeyHeader       = "X-Nuwa-Vision-Api-Key"
	visionBaseURLHeader      = "X-Nuwa-Vision-Base-Url"
	visionModelNameHeader    = "X-Nuwa-Vision-Model-Name"
	visionProviderTypeHeader = "X-Nuwa-Vision-Provider-Type"
)

// uploadBudget 是 writeMultipart 实际使用的文件总量上限；测试可临时调小，避免真造 200MB 数据。
var uploadBudget = MaxUploadBytes

var ErrEngineNotConfigured = errors.New("产品分析服务未配置")

const (
	ConfigReasonAvailable            = "available"
	ConfigReasonEngineNotConfigured  = "engine_not_configured"
	ConfigReasonDefaultModelNotReady = "default_model_not_ready"
)

type modelEndpoint struct {
	apiKey       string
	baseURL      string
	model        string
	providerType string
}

type modelRuntime struct {
	primary modelEndpoint
	vision  modelEndpoint
}

type Engine struct {
	baseURL *url.URL
	token   string
	client  *http.Client
	models  *modelRuntime
}

type Config struct {
	Available                bool   `json:"available"`
	Reason                   string `json:"reason"`
	MaxUploadBytes           int64  `json:"maxUploadBytes"`
	MaxKnowledgeBaseIDs      int    `json:"maxKnowledgeBaseIDs"`
	MaxKnowledgeContextChars int    `json:"maxKnowledgeContextChars"`
}

type KnowledgeHit struct {
	KnowledgeBaseName string
	Score             float64
	Title             string
	Content           string
}

func GetConfig(ctx context.Context) Config {
	reason := ConfigReasonAvailable
	available := strings.TrimSpace(os.Getenv("PRODUCT_ANALYSIS_ENGINE_URL")) != "" && strings.TrimSpace(os.Getenv("PRODUCT_ANALYSIS_ENGINE_TOKEN")) != ""
	if !available {
		reason = ConfigReasonEngineNotConfigured
	} else if _, err := resolveModelRuntime(ctx); err != nil {
		available = false
		reason = ConfigReasonDefaultModelNotReady
	}
	return Config{
		Available:                available,
		Reason:                   reason,
		MaxUploadBytes:           MaxUploadBytes,
		MaxKnowledgeBaseIDs:      MaxKnowledgeBaseIDs,
		MaxKnowledgeContextChars: MaxKnowledgeContextChars,
	}
}

func NewEngineFromEnv() (*Engine, error) {
	engine, err := NewEngine(
		os.Getenv("PRODUCT_ANALYSIS_ENGINE_URL"),
		os.Getenv("PRODUCT_ANALYSIS_ENGINE_TOKEN"),
		nil,
	)
	if err != nil {
		return nil, err
	}
	runtime, err := resolveModelRuntime(context.Background())
	if err != nil {
		return nil, fmt.Errorf("读取分析模型失败: %w", err)
	}
	engine.models = &runtime
	return engine, nil
}

func resolveModelRuntime(ctx context.Context) (modelRuntime, error) {
	name := AnalysisModelName()
	var candidates []modelManagerModel.Model
	if err := global.GVA_DB.WithContext(ctx).
		Where("name = ? AND status = ?", name, true).
		Order("vision DESC, id ASC").
		Find(&candidates).Error; err != nil {
		return modelRuntime{}, fmt.Errorf("查询分析模型 %s 失败: %w", name, err)
	}
	for _, candidate := range candidates {
		var provider modelManagerModel.ModelProvider
		if err := global.GVA_DB.WithContext(ctx).
			Where("id = ? AND status = ?", candidate.ProviderId, true).
			First(&provider).Error; err != nil {
			continue
		}
		candidate.Provider = provider
		if err := modelManagerModel.RequireModel(&candidate, modelManagerModel.DefaultKeyLLM); err != nil {
			continue
		}
		endpoint, err := endpointFromModel(candidate)
		if err != nil {
			return modelRuntime{}, fmt.Errorf("分析模型 %s 配置无效: %w", name, err)
		}
		return modelRuntime{primary: endpoint, vision: endpoint}, nil
	}
	return modelRuntime{}, fmt.Errorf("模型管理中未找到已启用的分析模型 %s（或其服务商未启用）", name)
}

// AnalysisModelName 返回本板块使用的模型名。
func AnalysisModelName() string {
	if name := strings.TrimSpace(os.Getenv("PRODUCT_ANALYSIS_MODEL")); name != "" {
		return name
	}
	return DefaultAnalysisModel
}

// MultipartMemoryBytes 解析上传表单时保留在内存中的上限。
func MultipartMemoryBytes() int64 { return multipartMemoryBytes }

func endpointFromModel(model modelManagerModel.Model) (modelEndpoint, error) {
	endpoint := modelEndpoint{
		apiKey:       strings.TrimSpace(model.Provider.ApiKey),
		baseURL:      strings.TrimRight(strings.TrimSpace(model.Provider.BaseUrl), "/"),
		model:        strings.TrimSpace(model.Name),
		providerType: strings.TrimSpace(model.Provider.Type),
	}
	if endpoint.apiKey == "" || endpoint.baseURL == "" || endpoint.model == "" {
		return modelEndpoint{}, errors.New("模型名称、API Key 或 Base URL 为空")
	}
	parsed, err := url.Parse(endpoint.baseURL)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return modelEndpoint{}, errors.New("模型 Base URL 无效")
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLoopbackHost(parsed.Hostname())) {
		return modelEndpoint{}, errors.New("模型 Base URL 必须使用 HTTPS")
	}
	return endpoint, nil
}

func NewEngine(rawURL, token string, client *http.Client) (*Engine, error) {
	rawURL = strings.TrimSpace(rawURL)
	token = strings.TrimSpace(token)
	if rawURL == "" || token == "" {
		return nil, ErrEngineNotConfigured
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() == "" {
		return nil, errors.New("产品分析服务地址无效")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("产品分析服务地址包含不允许的凭据、查询或片段")
	}
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && isLoopbackHost(parsed.Hostname())) {
		return nil, errors.New("产品分析服务地址必须使用 HTTPS")
	}
	if ip := net.ParseIP(parsed.Hostname()); ip != nil && !ip.IsLoopback() && (!ip.IsGlobalUnicast() || ip.IsPrivate()) {
		return nil, errors.New("产品分析服务地址不能使用私网或非公开 IP")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if client == nil {
		client = &http.Client{}
	}
	clone := *client
	if clone.Timeout <= 0 {
		clone.Timeout = 290 * time.Second // 大文件 + Opus 推理，略低于 nginx 300s
	}
	clone.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client = &clone
	return &Engine{baseURL: parsed, token: token, client: client}, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func BuildKnowledgeContext(hits []KnowledgeHit) string {
	if len(hits) == 0 {
		return ""
	}
	var builder strings.Builder
	for index, hit := range hits {
		if builder.Len() > 0 {
			builder.WriteString("\n\n")
		}
		builder.WriteString(fmt.Sprintf(
			"[%d] 知识库：%s｜标题：%s｜相关度：%.4f\n",
			index+1,
			cleanContextLabel(hit.KnowledgeBaseName, "未命名知识库"),
			cleanContextLabel(hit.Title, "未命名资料"),
			hit.Score,
		))
		builder.WriteString(strings.TrimSpace(hit.Content))
		if len([]rune(builder.String())) >= MaxKnowledgeContextChars {
			break
		}
	}
	runes := []rune(builder.String())
	if len(runes) > MaxKnowledgeContextChars {
		runes = runes[:MaxKnowledgeContextChars]
	}
	return strings.TrimSpace(string(runes))
}

func cleanContextLabel(value, fallback string) string {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if value == "" {
		return fallback
	}
	runes := []rune(value)
	if len(runes) > 120 {
		value = string(runes[:120])
	}
	return value
}

func (e *Engine) Analyze(ctx context.Context, form *multipart.Form, knowledgeContext string) (json.RawMessage, int, error) {
	if form == nil {
		return nil, 0, errors.New("上传表单无效")
	}
	// 上限 200MB，重建的请求体落临时文件再流式转发，避免整包驻留内存。
	tmp, err := os.CreateTemp("", "product-analysis-*.multipart")
	if err != nil {
		return nil, 0, fmt.Errorf("无法创建临时文件: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		if removeErr := os.Remove(tmp.Name()); removeErr != nil {
			global.GVA_LOG.Warn("清理产品分析临时文件失败: " + removeErr.Error())
		}
	}()
	contentType, size, err := writeMultipart(tmp, form, knowledgeContext)
	if err != nil {
		return nil, 0, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return nil, 0, fmt.Errorf("无法读取临时文件: %w", err)
	}
	return e.do(ctx, http.MethodPost, "api/nuwa/analyze", contentType, io.NopCloser(tmp), size)
}

func rebuildMultipart(form *multipart.Form, knowledgeContext string) ([]byte, string, error) {
	var body bytes.Buffer
	contentType, _, err := writeMultipart(&body, form, knowledgeContext)
	if err != nil {
		return nil, "", err
	}
	return body.Bytes(), contentType, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func writeMultipart(dst io.Writer, form *multipart.Form, knowledgeContext string) (string, int64, error) {
	body := &countingWriter{w: dst}
	writer := multipart.NewWriter(body)
	for key, values := range form.Value {
		if key == "knowledgeBaseIDs" || key == "knowledgeContext" {
			continue
		}
		for _, value := range values {
			if err := writer.WriteField(key, value); err != nil {
				return "", 0, errors.New("无法构造分析请求")
			}
		}
	}
	if knowledgeContext != "" {
		if err := writer.WriteField("knowledgeContext", knowledgeContext); err != nil {
			return "", 0, errors.New("无法构造知识库上下文")
		}
	}

	var uploaded int64
	for field, headers := range form.File {
		for _, fileHeader := range headers {
			disposition, err := browserMultipartDisposition(field, fileHeader.Filename)
			if err != nil {
				return "", 0, err
			}
			file, err := fileHeader.Open()
			if err != nil {
				return "", 0, errors.New("无法读取上传文件")
			}
			header := make(textproto.MIMEHeader)
			header.Set("Content-Disposition", disposition)
			contentType := fileHeader.Header.Get("Content-Type")
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			header.Set("Content-Type", contentType)
			part, createErr := writer.CreatePart(header)
			if createErr != nil {
				_ = file.Close()
				return "", 0, errors.New("无法构造上传文件")
			}
			remaining := uploadBudget - uploaded
			if remaining < 0 {
				_ = file.Close()
				return "", 0, errors.New("上传资料总大小超过 200MB")
			}
			written, copyErr := io.Copy(part, io.LimitReader(file, remaining+1))
			closeErr := file.Close()
			uploaded += written
			if copyErr != nil || closeErr != nil {
				return "", 0, errors.New("读取上传文件失败")
			}
			if uploaded > uploadBudget {
				return "", 0, errors.New("上传资料总大小超过 200MB")
			}
		}
	}
	if err := writer.Close(); err != nil {
		return "", 0, errors.New("无法完成分析请求")
	}
	if body.n > MaxAnalyzeRequestBytes {
		return "", 0, errors.New("分析请求超过允许大小")
	}
	return writer.FormDataContentType(), body.n, nil
}

// Match browser FormData: older Node Fetch parsers require the quoted name
// parameter before filename. FormatMediaType sorts filename first instead.
func browserMultipartDisposition(field, filename string) (string, error) {
	if strings.ContainsAny(field+filename, "\r\n") {
		return "", errors.New("上传文件名或字段包含不允许的换行符")
	}
	// Fetch FormData percent-encodes quotes and leaves backslashes unchanged.
	escape := strings.NewReplacer(`"`, "%22")
	return fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escape.Replace(field), escape.Replace(filename)), nil
}

func (e *Engine) AnalyzeNeigong(ctx context.Context, rawRequest json.RawMessage) (json.RawMessage, int, error) {
	var payload map[string]any
	if len(rawRequest) == 0 || json.Unmarshal(rawRequest, &payload) != nil || payload == nil {
		return nil, 0, errors.New("内功问诊请求格式无效")
	}
	delete(payload, "knowledgeBaseIDs")
	delete(payload, "knowledgeContext")
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, errors.New("内功问诊请求格式无效")
	}
	if int64(len(body)) > MaxNeigongRequestBytes {
		return nil, 0, errors.New("内功问诊请求超过 200MB")
	}
	return e.do(ctx, http.MethodPost, "api/nuwa/neigong/analyze", "application/json", io.NopCloser(bytes.NewReader(body)), int64(len(body)))
}

func (e *Engine) do(ctx context.Context, method, endpoint, contentType string, body io.ReadCloser, size int64) (json.RawMessage, int, error) {
	target, err := url.JoinPath(e.baseURL.String(), endpoint)
	if err != nil {
		return nil, 0, errors.New("产品分析服务地址无效")
	}
	request, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, 0, errors.New("无法构造产品分析请求")
	}
	request.ContentLength = size
	request.Header.Set("Content-Type", contentType)
	request.Header.Set(proxyTokenHeader, e.token)
	if e.models != nil {
		request.Header.Set(modelAPIKeyHeader, e.models.primary.apiKey)
		request.Header.Set(modelBaseURLHeader, e.models.primary.baseURL)
		request.Header.Set(modelNameHeader, e.models.primary.model)
		request.Header.Set(modelProviderTypeHeader, e.models.primary.providerType)
		request.Header.Set(visionAPIKeyHeader, e.models.vision.apiKey)
		request.Header.Set(visionBaseURLHeader, e.models.vision.baseURL)
		request.Header.Set(visionModelNameHeader, e.models.vision.model)
		request.Header.Set(visionProviderTypeHeader, e.models.vision.providerType)
	}
	response, err := e.client.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("产品分析服务暂时不可用: %w", err)
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, MaxUpstreamResponseBytes+1))
	if err != nil {
		return nil, 0, errors.New("无法读取产品分析结果")
	}
	if int64(len(responseBody)) > MaxUpstreamResponseBytes {
		return nil, 0, errors.New("产品分析结果超过允许大小")
	}
	if !json.Valid(responseBody) {
		return nil, response.StatusCode, fmt.Errorf("产品分析服务返回格式无效（状态 %d）: %s", response.StatusCode, Snippet(string(responseBody), 500))
	}
	return json.RawMessage(responseBody), response.StatusCode, nil
}
