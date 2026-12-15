package external_api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

// chat/completions 多模态出图协议的「请求」类型。
// 原放在 gpt_image_2.go(已改走 Images API)，gemini 这条链路仍走 chat completions，
// 故沿用这套类型(命名保留 gptImage2 前缀仅为历史)。
type gptImage2ImageURL struct {
	URL string `json:"url"`
}

type gptImage2ContentPart struct {
	Type     string             `json:"type"`
	Text     string             `json:"text,omitempty"`
	ImageURL *gptImage2ImageURL `json:"image_url,omitempty"`
}

type gptImage2Message struct {
	Role    string                 `json:"role"`
	Content []gptImage2ContentPart `json:"content"`
}

type gptImage2RequestBody struct {
	Model    string             `json:"model"`
	Stream   bool               `json:"stream"`
	Messages []gptImage2Message `json:"messages"`
}

// geminiImageRef 收拢不同网关给「图片引用」的多种字段写法：
//
//	{"url":"https://..."} | {"image_url":{"url":"data:..."}} | {"b64_json":"..."}
//
// 逆向网关与官方/中转网关返回结构不一，这里统一成一个 src()。
type geminiImageRef struct {
	URL      string `json:"url"`
	B64JSON  string `json:"b64_json"`
	ImageURL *struct {
		URL string `json:"url"`
	} `json:"image_url"`
}

func (r geminiImageRef) src() string {
	if r.URL != "" {
		return r.URL
	}
	if r.ImageURL != nil && r.ImageURL.URL != "" {
		return r.ImageURL.URL
	}
	if r.B64JSON != "" {
		return "data:image/png;base64," + r.B64JSON
	}
	return ""
}

// bareDataImageRegex 匹配「未包在 markdown 里」的裸 data:image base64(部分网关直接吐 base64)。
var bareDataImageRegex = regexp.MustCompile(`data:image/[A-Za-z0-9.+-]+;base64,[A-Za-z0-9+/=]+`)

// GeminiGenerator 走 OpenAI 兼容网关的 gemini 出图模型(chat/completions)。
//
// 上游可能是「逆向网关」也可能是「官方/中转网关」，出图字段与流式行为都不稳定：
//   - 多数逆向(实测 api3.wlai.vip)只在【非流式】里吐 `![image](data:...)`；
//     【流式】只回 "Image generated successfully." 文本，图片根本不下发 → 老的纯流式解析必失败。
//   - 部分网关只支持流式，或把图片放在 message.images / 结构化 content part / b64_json 里。
//
// 安全策略只发送一次非流式请求；收到 200 后若无法解析图片，结果记为 unknown，
// 不再自动改用流式协议重发付费请求。
type GeminiGenerator struct {
	config config.Config
	logger *zap.Logger
}

func NewGeminiGenerator(cfg config.Config, logger *zap.Logger) *GeminiGenerator {
	return &GeminiGenerator{config: cfg, logger: logger}
}

func (g *GeminiGenerator) GetModelName() string {
	return "gemini-3-pro-image-preview"
}

func (g *GeminiGenerator) Generate(req *ImageGenerateRequest) (*ImageGenerateResponse, error) {
	if OpenAICompatV1Base(g.config.ApiURL) == "" {
		return nil, fmt.Errorf("gemini 出图服务商未配置 API 地址(base_url)，请在「模型管理」为该模型的服务商配置 OpenAI 兼容网关地址")
	}
	prompt := req.Prompt
	if req.AspectRatio != "" {
		prompt = fmt.Sprintf("%s\n\n图片宽高比: %s", prompt, req.AspectRatio)
	}

	parts := []gptImage2ContentPart{{Type: "text", Text: prompt}}
	for _, imgURL := range req.ImageUrls {
		if imgURL == "" {
			continue
		}
		parts = append(parts, gptImage2ContentPart{
			Type:     "image_url",
			ImageURL: &gptImage2ImageURL{URL: imgURL},
		})
	}

	// 先非流式(官方/中转/逆向多数走这条出图)。
	srcs, content, err := g.requestImageSources(req, parts, false)
	if err != nil {
		if IsProviderOutcomeUnknown(err) {
			if req.PrivateContent {
				return nil, ProviderOutcomeUnknown(fmt.Errorf("gemini 出图请求结果不确定；为避免重复生成，本次不会自动重试或切换供应商"))
			}
			return nil, err
		}
		return nil, err
	}
	if len(srcs) == 0 {
		// A valid 200 response may already represent a billable generation. Retrying
		// with a second protocol would create a second paid request.
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gemini 未返回可确认的图片结果；为避免重复生成，本次不会自动重试或切换供应商"))
	}

	g.logger.Info("gemini parsed image sources", zap.Int("count", len(srcs)), zap.Int("contentLen", len(content)))

	if len(srcs) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gemini returned no images, content: %s", truncate(content, 500)))
	}

	var images []string
	for i, src := range srcs {
		qiniuURL, err := processMarkdownImageSource(src, fmt.Sprintf("ai-gen/gemini-%d-%d.png", time.Now().UnixNano(), i))
		if err != nil {
			g.logger.Warn("process image source failed", zap.String("srcPrefix", providerLogValue(req.PrivateContent, truncate(src, 80))), providerErrorField(req.PrivateContent, err))
			continue
		}
		images = append(images, qiniuURL)
	}

	if len(images) == 0 {
		return nil, ProviderOutcomeUnknown(fmt.Errorf("gemini failed to upload images to qiniu"))
	}

	return &ImageGenerateResponse{Images: images}, nil
}

// requestImageSources 发一次 chat/completions(stream 由参数决定)，
// 返回解析到的图片源列表 + 拼接出的文本(无图时用于报错展示)。
func (g *GeminiGenerator) requestImageSources(req *ImageGenerateRequest, parts []gptImage2ContentPart, stream bool) ([]string, string, error) {
	body := gptImage2RequestBody{
		Model:    "gemini-3-pro-image-preview",
		Stream:   stream,
		Messages: []gptImage2Message{{Role: "user", Content: parts}},
	}
	bodyBytes, _ := json.Marshal(body)

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, "POST", OpenAICompatV1Base(g.config.ApiURL)+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, "", fmt.Errorf("build request failed: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.config.ApiKey)
	if stream {
		httpReq.Header.Set("Accept", "text/event-stream")
	}

	client := newDirectPaidProviderHTTPClient(600 * time.Second)
	boundary := NewImageProviderRequestBoundary(req)
	httpReq = httpReq.WithContext(boundary.TraceContext(httpReq.Context()))
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, "", boundary.TransportError(fmt.Errorf("gemini request failed: %w", err))
	}
	if boundaryErr := boundary.ConfirmResponse(); boundaryErr != nil {
		_ = resp.Body.Close()
		return nil, "", boundaryErr
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, readErr := ReadAllLimited(resp.Body, MaxProviderJSONBytes)
		if readErr != nil {
			return nil, "", fmt.Errorf("read error response failed: %v", readErr)
		}
		providerErr := fmt.Errorf("gemini error %d: %s", resp.StatusCode, ProviderResponseSnippet(respBody))
		if IsAmbiguousProviderHTTPStatus(resp.StatusCode) {
			return nil, "", ProviderOutcomeUnknown(providerErr)
		}
		return nil, "", providerErr
	}

	if stream {
		srcs, content, parseErr := g.parseStream(resp.Body)
		if parseErr != nil {
			return nil, "", ProviderOutcomeUnknown(parseErr)
		}
		return srcs, content, nil
	}
	srcs, content, parseErr := g.parseNonStream(resp.Body)
	if parseErr != nil {
		return nil, "", ProviderOutcomeUnknown(parseErr)
	}
	return srcs, content, nil
}

// parseNonStream 解析非流式响应：choices[].message.{content, images}。
func (g *GeminiGenerator) parseNonStream(r io.Reader) ([]string, string, error) {
	respBody, err := ReadAllLimited(r, MaxProviderJSONBytes)
	if err != nil {
		return nil, "", fmt.Errorf("read response failed: %v", err)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content json.RawMessage  `json:"content"`
				Images  []geminiImageRef `json:"images"`
			} `json:"message"`
		} `json:"choices"`
	}
	if LooksLikeHTMLResponse(respBody) {
		return nil, "", fmt.Errorf("网关返回了网页而非 JSON：请求路径未命中网关 API，请检查服务商 base_url 是否指向 OpenAI 兼容接口(通常以 /v1 结尾)")
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, "", fmt.Errorf("parse response failed: %v (body: %s)", err, ProviderResponseSnippet(respBody))
	}

	var srcs []string
	var text string
	for _, ch := range parsed.Choices {
		s, t := collectImageSources(ch.Message.Content, ch.Message.Images)
		srcs = append(srcs, s...)
		if t != "" {
			text = t
		}
	}
	return dedupeStrings(srcs), text, nil
}

// parseStream 解析流式响应：累加 delta.content，并收集散落在 delta.images / 结构化分片里的图片。
func (g *GeminiGenerator) parseStream(r io.Reader) ([]string, string, error) {
	var contentBuilder strings.Builder
	var imageRefs []geminiImageRef

	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			if strings.HasPrefix(line, "data: ") {
				payload := strings.TrimPrefix(line, "data: ")
				if payload == "[DONE]" {
					break
				}
				var chunk struct {
					Choices []struct {
						Delta struct {
							Content json.RawMessage  `json:"content"`
							Images  []geminiImageRef `json:"images"`
						} `json:"delta"`
					} `json:"choices"`
				}
				if json.Unmarshal([]byte(payload), &chunk) == nil {
					for _, ch := range chunk.Choices {
						imageRefs = append(imageRefs, ch.Delta.Images...)
						// delta.content 多为字符串增量;偶有网关用结构化分片数组。
						var s string
						if json.Unmarshal(ch.Delta.Content, &s) == nil {
							contentBuilder.WriteString(s)
						} else if len(ch.Delta.Content) > 0 {
							if frag, _ := collectImageSources(ch.Delta.Content, nil); len(frag) > 0 {
								for _, src := range frag {
									imageRefs = append(imageRefs, geminiImageRef{URL: src})
								}
							}
						}
					}
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, "", fmt.Errorf("read stream failed: %v", err)
		}
	}

	content := contentBuilder.String()
	srcs := append(refsToSrcs(imageRefs), extractImageSourcesFromText(content)...)
	return dedupeStrings(srcs), content, nil
}

// collectImageSources 从一段 content(string 或 parts 数组) + images 数组里榨取所有图片源，
// 并返回拼接出的文本(无图时报错展示用)。覆盖各网关的不同写法。
func collectImageSources(content json.RawMessage, images []geminiImageRef) (srcs []string, text string) {
	srcs = refsToSrcs(images)

	if len(content) > 0 {
		var asStr string
		if json.Unmarshal(content, &asStr) == nil {
			// content 是普通字符串(最常见)。
			text = asStr
		} else {
			// content 是结构化分片数组(多模态)。
			var parts []json.RawMessage
			if json.Unmarshal(content, &parts) == nil {
				var sb strings.Builder
				for _, p := range parts {
					var obj struct {
						Text     string `json:"text"`
						ImageURL *struct {
							URL string `json:"url"`
						} `json:"image_url"`
						Source *geminiImageRef `json:"source"`
						Image  *geminiImageRef `json:"image"`
					}
					if json.Unmarshal(p, &obj) != nil {
						continue
					}
					sb.WriteString(obj.Text)
					if obj.ImageURL != nil && obj.ImageURL.URL != "" {
						srcs = append(srcs, obj.ImageURL.URL)
					}
					if obj.Source != nil {
						srcs = append(srcs, obj.Source.src())
					}
					if obj.Image != nil {
						srcs = append(srcs, obj.Image.src())
					}
				}
				text = sb.String()
			}
		}
	}

	// 再从文本里抠 markdown 图片 / 裸 data: base64(老的逆向网关走这条)。
	srcs = append(srcs, extractImageSourcesFromText(text)...)
	return dedupeStrings(srcs), text
}

// extractImageSourcesFromText 从文本里抠图片源:markdown `![](url|data:)` + 裸 data:image base64。
func extractImageSourcesFromText(content string) []string {
	if content == "" {
		return nil
	}
	srcs := extractMarkdownImageURLs(content)
	srcs = append(srcs, bareDataImageRegex.FindAllString(content, -1)...)
	return dedupeStrings(srcs)
}

func refsToSrcs(refs []geminiImageRef) []string {
	var out []string
	for _, r := range refs {
		if s := r.src(); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
