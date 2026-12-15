package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

// GptImage2Generator 调用 OpenAI 兼容网关（如 MuskLove AI）上的 gpt-image 系列模型。
// gpt-image 不走 chat/completions，必须用标准 Images 接口：
//   - 文生图：POST /images/generations (application/json)
//   - 图生图：POST /images/edits        (multipart/form-data)
//
// 网关凭证(base_url + api_key)由 media_driver 从 model_manager 的 provider 注入。
type GptImage2Generator struct {
	config    config.Config
	logger    *zap.Logger
	modelName string

	circuitMu            sync.Mutex
	circuitOpenUntil     time.Time
	circuitMessage       string
	circuitGeneration    uint64
	circuitProbeInFlight bool
}

type gptImageCircuitPermit struct {
	generation uint64
	halfOpen   bool
}

const maxGptImageAttempts = 3

func gptImageProviderError(statusCode int, body []byte) error {
	message := strings.ToLower(string(body))
	switch {
	case strings.Contains(message, "no available codex auth candidates"),
		strings.Contains(message, "all candidates are auto-banned"):
		return fmt.Errorf("GPT Image 2 暂无可用认证通道，请管理员检查图片模型服务商的账号池、额度和权限")
	case statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden:
		return fmt.Errorf("GPT Image 2 认证或权限无效，请管理员检查图片模型服务商配置")
	case statusCode == http.StatusPaymentRequired || strings.Contains(message, "quota is not enough") ||
		strings.Contains(message, "insufficient quota") || strings.Contains(message, "insufficient balance"):
		return fmt.Errorf("GPT Image 2 额度或余额不足，请管理员补充额度或切换图片模型服务商")
	case statusCode == http.StatusTooManyRequests:
		return fmt.Errorf("GPT Image 2 当前请求繁忙，已自动重试，请稍后再试")
	case statusCode == http.StatusServiceUnavailable:
		return fmt.Errorf("GPT Image 2 服务暂时不可用，已自动重试，请稍后再试")
	case statusCode == http.StatusBadGateway || statusCode == http.StatusGatewayTimeout:
		return fmt.Errorf("GPT Image 2 响应链路异常，请稍后检查任务结果；为避免重复生成，本次不会自动重试或切换供应商")
	default:
		return fmt.Errorf("GPT Image 2 请求失败(HTTP %d)，请检查图片、提示词和模型配置后重试", statusCode)
	}
}

func waitGptImageRetry(attempt int) {
	time.Sleep(time.Second << attempt)
}

// isSafeGptImageNetworkRetry 仅允许在连接建立前重试，避免请求已送达但响应丢失时重复出图和计费。
func isSafeGptImageNetworkRetry(err error) bool {
	return IsDefinitePreSendNetworkError(err)
}

func (g *GptImage2Generator) beginCircuitRequest() (gptImageCircuitPermit, error) {
	g.circuitMu.Lock()
	defer g.circuitMu.Unlock()
	permit := gptImageCircuitPermit{generation: g.circuitGeneration}
	if g.circuitOpenUntil.IsZero() {
		return permit, nil
	}
	if time.Now().Before(g.circuitOpenUntil) || g.circuitProbeInFlight {
		return permit, fmt.Errorf("%s", g.circuitMessage)
	}
	g.circuitProbeInFlight = true
	permit.halfOpen = true
	return permit, nil
}

func (g *GptImage2Generator) finishCircuitProbe(permit gptImageCircuitPermit) {
	if !permit.halfOpen {
		return
	}
	g.circuitMu.Lock()
	if g.circuitGeneration == permit.generation {
		g.circuitProbeInFlight = false
	}
	g.circuitMu.Unlock()
}

func (g *GptImage2Generator) openCircuit(statusCode int, body []byte, providerErr error) {
	openUntil := time.Now().Add(30 * time.Second)
	bodyText := string(body)
	message := strings.ToLower(bodyText)
	if statusCode == http.StatusUnauthorized || statusCode == http.StatusPaymentRequired ||
		statusCode == http.StatusForbidden || strings.Contains(message, "no available codex auth candidates") ||
		strings.Contains(message, "all candidates are auto-banned") {
		openUntil = time.Now().Add(5 * time.Minute)
	}
	if resetAt, ok := parseAutobanResetTime(bodyText); ok && resetAt.After(time.Now()) {
		openUntil = resetAt
	}

	g.circuitMu.Lock()
	if openUntil.After(g.circuitOpenUntil) {
		g.circuitOpenUntil = openUntil
		g.circuitMessage = providerErr.Error()
		g.circuitGeneration++
		g.circuitProbeInFlight = false
	}
	g.circuitMu.Unlock()
	g.logger.Warn("gpt-image-2 Provider 熔断已开启",
		zap.Int("status", statusCode), zap.Time("openUntil", openUntil), zap.Error(providerErr))
}

func (g *GptImage2Generator) clearCircuit(permit gptImageCircuitPermit) {
	g.circuitMu.Lock()
	defer g.circuitMu.Unlock()
	if g.circuitGeneration != permit.generation {
		return
	}
	g.circuitOpenUntil = time.Time{}
	g.circuitMessage = ""
	g.circuitProbeInFlight = false
}

func shouldOpenGptImageCircuit(statusCode int, body []byte) bool {
	if statusCode == http.StatusUnauthorized || statusCode == http.StatusPaymentRequired ||
		statusCode == http.StatusForbidden || statusCode == http.StatusTooManyRequests || statusCode >= 500 {
		return true
	}
	message := strings.ToLower(string(body))
	for _, marker := range []string{
		"no available codex auth candidates",
		"all candidates are auto-banned",
		"quota is not enough",
		"insufficient quota",
		"insufficient balance",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func parseAutobanResetTime(message string) (time.Time, bool) {
	const marker = "earliest autoban reset at "
	index := strings.Index(strings.ToLower(message), marker)
	if index < 0 {
		return time.Time{}, false
	}
	value := message[index+len(marker):]
	if end := strings.IndexAny(value, `"',} ]`); end >= 0 {
		value = value[:end]
	}
	parsed, err := time.Parse(time.RFC3339, value)
	return parsed, err == nil
}

func NewGptImage2Generator(cfg config.Config, logger *zap.Logger) *GptImage2Generator {
	return NewGptImageGenerator(cfg, "gpt-image-2", logger)
}

// NewGptImageGenerator 保留注册表中的完整模型 ID，用于文生图和图生图请求。
func NewGptImageGenerator(cfg config.Config, modelName string, logger *zap.Logger) *GptImage2Generator {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &GptImage2Generator{config: cfg, logger: logger, modelName: strings.TrimSpace(modelName)}
}

func (g *GptImage2Generator) GetModelName() string {
	if g.modelName != "" {
		return g.modelName
	}
	return "gpt-image-2"
}

func (g *GptImage2Generator) Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	if OpenAICompatV1Base(g.config.ApiURL) == "" {
		return nil, fmt.Errorf("gpt-image-2 服务商未配置 API 地址(base_url)，请在「模型管理」补全该模型服务商的网关地址")
	}
	permit, circuitErr := g.beginCircuitRequest()
	if circuitErr != nil {
		return nil, circuitErr
	}
	defer g.finishCircuitProbe(permit)
	size := gptImageSize(req.AspectRatio)
	refs := compactStrings(req.ImageUrls)

	var (
		resp *http.Response
		err  error
	)
	if len(refs) == 0 {
		// 文生图
		body, marshalErr := json.Marshal(map[string]interface{}{
			"model":  g.GetModelName(),
			"prompt": req.Prompt,
			"size":   size,
			"n":      1,
		})
		if marshalErr != nil {
			return nil, fmt.Errorf("序列化 gpt-image-2 请求失败: %w", marshalErr)
		}
		resp, err = g.postWithFallback(g.imagesURL("/images/generations"), "application/json", body, req, req.PrivateContent)
	} else {
		// 图生图
		body, contentType, buildErr := g.buildEditMultipart(req.Prompt, size, refs, req.PrivateContent)
		if buildErr != nil {
			return nil, buildErr
		}
		resp, err = g.postWithFallback(g.imagesURL("/images/edits"), contentType, body, req, req.PrivateContent)
	}
	if err != nil {
		providerErr := fmt.Errorf("GPT Image 2 网络连接失败，请稍后再试；为避免重复生成，本次不会自动切换供应商")
		g.logger.Error("gpt-image-2 网络请求最终失败", providerErrorField(req.PrivateContent, err))
		g.openCircuit(0, nil, providerErr)
		if IsProviderPreSendError(err) || IsDefinitePreSendNetworkError(err) {
			return nil, providerErr
		}
		return nil, ProviderOutcomeUnknown(providerErr)
	}
	defer resp.Body.Close()

	respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
	if readErr != nil {
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return nil, fmt.Errorf("gpt-image-2 拒绝响应读取失败(HTTP %d): %w", resp.StatusCode, readErr)
		}
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gpt-image-2 响应读取失败: %w", readErr))
	}
	if resp.StatusCode != http.StatusOK {
		providerErr := gptImageProviderError(resp.StatusCode, respBody)
		g.logger.Error("gpt-image-2 Provider 返回错误",
			zap.Int("status", resp.StatusCode), zap.String("response", providerLogValue(req.PrivateContent, ProviderResponseSnippet(respBody))))
		if shouldOpenGptImageCircuit(resp.StatusCode, respBody) {
			g.openCircuit(resp.StatusCode, respBody, providerErr)
		} else if permit.halfOpen {
			g.clearCircuit(permit)
		}
		if IsAmbiguousProviderHTTPStatus(resp.StatusCode) {
			return nil, ProviderOutcomeUnknown(providerErr)
		}
		return nil, providerErr
	}
	g.clearCircuit(permit)

	if LooksLikeHTMLResponse(respBody) {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gpt-image-2 网关返回了网页而非 JSON：请求路径未命中网关 API，请检查服务商 base_url 是否指向 OpenAI 兼容接口(通常以 /v1 结尾)"))
	}
	var parsed struct {
		Data []struct {
			URL     string `json:"url"`
			B64JSON string `json:"b64_json"`
		} `json:"data"`
	}
	if jsonErr := json.Unmarshal(respBody, &parsed); jsonErr != nil {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gpt-image-2 解析响应失败: %v, body: %s", jsonErr, ProviderResponseSnippet(respBody)))
	}
	if len(parsed.Data) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gpt-image-2 returned no images: %s", ProviderResponseSnippet(respBody)))
	}

	client := newDirectHTTPClient(120 * time.Second)
	var images []string
	for i, d := range parsed.Data {
		key := fmt.Sprintf("ai-gen/gpt-image-2-%d-%d.png", time.Now().UnixNano(), i)
		var (
			uploaded string
			upErr    error
		)
		switch {
		case d.URL != "":
			uploaded, upErr = DownloadAndUploadAsset(client, d.URL, key)
		case d.B64JSON != "":
			raw, decErr := DecodeBase64Limited(d.B64JSON, MaxRemoteGeneratedBytes)
			if decErr != nil {
				upErr = decErr
			} else {
				uploaded, upErr = UploadBytes(raw, key)
			}
		default:
			continue
		}
		if upErr != nil {
			g.logger.Warn("gpt-image-2 上传结果失败", providerErrorField(req.PrivateContent, upErr))
			continue
		}
		images = append(images, uploaded)
	}
	if len(images) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gpt-image-2 failed to upload images to qiniu"))
	}
	return &ImageGenerateResponse{Images: images}, nil
}

func (g *GptImage2Generator) imagesURL(path string) string {
	return OpenAICompatV1Base(g.config.ApiURL) + path
}

// gptImageSize 把宽高比映射到 gpt-image-2 的真实尺寸。
// gpt-image-2 接受任意 WxH（两边都是 16 的倍数、长边 ≤ 3840、长短比 1:3~3:1、总像素 65.5万~829万），
// 所以这里给每个比例返回「比例精确」的尺寸——别再把 3:4 映射成最近的 1024x1536(其实是 2:3)，
// 否则渲染时按比例铺满 3:4 槽位会被上下裁掉。各边取 16 倍数且尽量沿用网关常见档(1024/1536/2048/1152)。
func gptImageSize(aspectRatio string) string {
	switch aspectRatio {
	case "1:1":
		return "1024x1024"
	case "4:5":
		return "1024x1280"
	case "5:4":
		return "1280x1024"
	case "3:4":
		return "1536x2048"
	case "4:3":
		return "2048x1536"
	case "2:3":
		return "1024x1536"
	case "3:2":
		return "1536x1024"
	case "9:16":
		return "1152x2048"
	case "16:9":
		return "2048x1152"
	case "21:9":
		return "2016x864"
	case "9:21":
		return "864x2016"
	default:
		return "1024x1024"
	}
}

// buildEditMultipart 组装 /images/edits 的 multipart 请求体(下载参考图作为文件字段)。
func (g *GptImage2Generator) buildEditMultipart(prompt, size string, refs []string, privateContent bool) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fields := map[string]string{
		"model":  g.GetModelName(),
		"prompt": prompt,
		"size":   size,
		"n":      "1",
	}
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			return nil, "", fmt.Errorf("写入表单字段 %s 失败: %w", name, err)
		}
	}

	field := "image"
	if len(refs) > 1 {
		field = "image[]"
	}

	client := newDirectHTTPClient(120 * time.Second)
	added := 0
	for i, u := range refs {
		data, ct, err := fetchImageBytes(client, u)
		if err != nil {
			g.logger.Warn("gpt-image-2 下载参考图失败", zap.String("url", providerLogValue(privateContent, u)), providerErrorField(privateContent, err))
			continue
		}
		if err := addImageFilePart(w, field, fmt.Sprintf("image-%d%s", i, extFromContentType(ct)), ct, data); err != nil {
			return nil, "", fmt.Errorf("写入参考图失败: %w", err)
		}
		added++
	}
	if added == 0 {
		return nil, "", fmt.Errorf("gpt-image-2 图生图：参考图下载全部失败")
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// postWithFallback only retries a provable dial-time failure. Any HTTP response
// ends the POST attempt; a 5xx gateway response may follow an already accepted
// upstream generation and must be classified by Generate without replay.
func (g *GptImage2Generator) postWithFallback(url, contentType string, body []byte, imageReq *ImageGenerateRequest, privateContent ...bool) (*http.Response, error) {
	private := len(privateContent) > 0 && privateContent[0]
	boundary := NewImageProviderRequestBoundary(imageReq)
	attempts := []struct {
		label  string
		client *http.Client
	}{
		{"direct", newDirectPaidProviderHTTPClient(600 * time.Second)},
		{"proxied", newProxiedPaidProviderHTTPClient(600 * time.Second)},
		{"direct-retry", newDirectPaidProviderHTTPClient(600 * time.Second)},
	}

	var lastErr error
	for attempt, a := range attempts {
		ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
		ctx = boundary.TraceContext(ctx)
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Authorization", "Bearer "+g.config.ApiKey)

		start := time.Now()
		resp, err := a.client.Do(req)
		if err == nil {
			if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
				if resp != nil && resp.Body != nil {
					_ = resp.Body.Close()
				}
				cancel()
				return nil, boundaryErr
			}
		}
		if err == nil && resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
			g.logger.Info("gpt-image-2 连通",
				zap.String("attempt", a.label),
				zap.Duration("elapsed", time.Since(start)),
				zap.Int("status", resp.StatusCode),
			)
			resp.Body = &cancelOnCloseReadCloser{ReadCloser: resp.Body, cancel: cancel}
			return resp, nil
		}
		if err == nil {
			respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
			if closeErr := resp.Body.Close(); closeErr != nil {
				g.logger.Warn("关闭 gpt-image-2 错误响应失败", zap.Error(closeErr))
			}
			cancel()
			if readErr != nil {
				return nil, fmt.Errorf("读取 gpt-image-2 错误响应失败: %w", readErr)
			}
			resp.Body = io.NopCloser(bytes.NewReader(respBody))
			return resp, nil
		}
		cancel()
		classifiedErr := boundary.TransportError(err)
		lastErr = classifiedErr
		g.logger.Warn("gpt-image-2 网络尝试失败",
			zap.String("attempt", a.label), zap.Int("attemptNumber", attempt+1), providerErrorField(private, classifiedErr))
		if !isSafeGptImageNetworkRetry(classifiedErr) {
			return nil, classifiedErr
		}
		if attempt < maxGptImageAttempts-1 {
			waitGptImageRetry(attempt)
		}
	}
	return nil, lastErr
}

type cancelOnCloseReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (r *cancelOnCloseReadCloser) Close() error {
	err := r.ReadCloser.Close()
	r.cancel()
	return err
}

func fetchImageBytes(client *http.Client, url string) ([]byte, string, error) {
	if err := ValidateRemoteAssetURL(url); err != nil {
		return nil, "", fmt.Errorf("参考图地址不安全: %w", err)
	}
	timeout := 120 * time.Second
	if client != nil && client.Timeout > 0 {
		timeout = client.Timeout
	}
	client = NewSafeRemoteHTTPClient(timeout)
	resp, err := client.Get(url)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, "", fmt.Errorf("下载参考图失败(%d)", resp.StatusCode)
	}
	data, err := ReadAllLimited(resp.Body, MaxRemoteImageBytes)
	if err != nil {
		return nil, "", err
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func addImageFilePart(w *multipart.Writer, field, filename, contentType string, data []byte) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, field, filename))
	h.Set("Content-Type", contentType)
	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = part.Write(data)
	return err
}

func extFromContentType(ct string) string {
	switch {
	case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
		return ".jpg"
	case strings.Contains(ct, "webp"):
		return ".webp"
	default:
		return ".png"
	}
}

// markdownImageRegex 捕获 markdown 图片源(外链或 data: 内联)。
// 仍被 gemini_generator 复用（那条链路是 chat/completions + markdown 输出）。
var markdownImageRegex = regexp.MustCompile(`!\[[^\]]*\]\(([^)]+)\)`)

func extractMarkdownImageURLs(content string) []string {
	matches := markdownImageRegex.FindAllStringSubmatch(content, -1)
	var urls []string
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		src := m[1]
		if !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "https://") && !strings.HasPrefix(src, "data:") {
			continue
		}
		if seen[src] {
			continue
		}
		urls = append(urls, src)
		seen[src] = true
	}
	return urls
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
