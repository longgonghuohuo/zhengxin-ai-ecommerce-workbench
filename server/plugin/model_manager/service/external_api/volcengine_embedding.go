package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

const (
	volcengineEmbeddingBaseURL        = "https://ark.cn-beijing.volces.com/api/v3"
	volcengineEmbeddingMaxConcurrency = 8
)

var volcengineEmbeddingSemaphore = make(chan struct{}, volcengineEmbeddingMaxConcurrency)

// VolcengineEmbeddingClient calls the multimodal embeddings API used by
// Doubao-embedding-vision. That API accepts one text item per request.
type VolcengineEmbeddingClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	configErr  error
}

func NewVolcengineEmbeddingClient(baseURL, apiKey string, httpClient *http.Client) *VolcengineEmbeddingClient {
	validatedBaseURL, configErr := validateVolcengineEmbeddingBaseURL(baseURL)
	if httpClient == nil {
		httpClient = pluginutils.NewSafePublicHTTPClient(30 * time.Second)
	} else {
		clonedClient := *httpClient
		httpClient = &clonedClient
		if httpClient.Timeout <= 0 || httpClient.Timeout > 30*time.Second {
			httpClient.Timeout = 30 * time.Second
		}
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &VolcengineEmbeddingClient{
		baseURL:    validatedBaseURL,
		apiKey:     apiKey,
		httpClient: httpClient,
		configErr:  configErr,
	}
}

func validateVolcengineEmbeddingBaseURL(rawURL string) (string, error) {
	parsed, err := pluginutils.ParsePublicHTTPURL(rawURL)
	if err != nil {
		return "", fmt.Errorf("火山向量服务地址无效: %w", err)
	}
	if parsed.Scheme != "https" ||
		!strings.EqualFold(parsed.Hostname(), "ark.cn-beijing.volces.com") ||
		(parsed.Port() != "" && parsed.Port() != "443") ||
		strings.TrimRight(parsed.Path, "/") != "/api/v3" ||
		parsed.RawPath != "" ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", fmt.Errorf("火山向量服务地址必须使用官方端点 %s", volcengineEmbeddingBaseURL)
	}
	return volcengineEmbeddingBaseURL, nil
}

func (c *VolcengineEmbeddingClient) Embed(
	ctx context.Context,
	modelName string,
	texts []string,
	dimensions int,
) ([][]float64, error) {
	if c.configErr != nil {
		return nil, c.configErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.baseURL == "" || strings.TrimSpace(c.apiKey) == "" {
		return nil, errors.New("火山向量服务地址和 API Key 不能为空")
	}
	if strings.TrimSpace(modelName) == "" {
		return nil, errors.New("火山向量模型不能为空")
	}
	if len(texts) == 0 {
		return nil, errors.New("火山向量输入不能为空")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([][]float64, len(texts))
	jobs := make(chan int)
	errCh := make(chan error, 1)
	workers := min(volcengineEmbeddingMaxConcurrency, len(texts))

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for index := range jobs {
				vector, err := c.embedOne(ctx, modelName, texts[index], dimensions)
				if err != nil {
					select {
					case errCh <- fmt.Errorf("第 %d 条文本向量化失败: %w", index+1, err):
						cancel()
					default:
					}
					return
				}
				results[index] = vector
			}
		}()
	}

sendLoop:
	for index := range texts {
		select {
		case jobs <- index:
		case <-ctx.Done():
			break sendLoop
		}
	}
	close(jobs)
	wg.Wait()

	select {
	case err := <-errCh:
		return nil, err
	default:
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (c *VolcengineEmbeddingClient) embedOne(
	ctx context.Context,
	modelName string,
	text string,
	dimensions int,
) ([]float64, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("文本不能为空")
	}
	select {
	case volcengineEmbeddingSemaphore <- struct{}{}:
		defer func() {
			<-volcengineEmbeddingSemaphore
		}()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	payload := map[string]any{
		"model": modelName,
		"input": []map[string]string{
			{"type": "text", "text": text},
		},
		"encoding_format": "float",
	}
	if dimensions > 0 {
		payload["dimensions"] = dimensions
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("编码请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/embeddings/multimodal",
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回状态码 %d: %s", resp.StatusCode, embeddingAPIError(responseBody))
	}

	var response struct {
		Data struct {
			Embedding json.RawMessage `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	vector, err := parseVolcengineEmbedding(response.Data.Embedding)
	if err != nil {
		return nil, err
	}
	if dimensions > 0 && len(vector) != dimensions {
		return nil, fmt.Errorf("向量维度为 %d，期望 %d", len(vector), dimensions)
	}
	return vector, nil
}

func parseVolcengineEmbedding(raw json.RawMessage) ([]float64, error) {
	var nested [][]float64
	if err := json.Unmarshal(raw, &nested); err == nil && len(nested) == 1 {
		return nested[0], nil
	}

	var flat []float64
	if err := json.Unmarshal(raw, &flat); err == nil && len(flat) > 0 {
		return flat, nil
	}
	return nil, errors.New("API 未返回有效向量")
}

func embeddingAPIError(body []byte) string {
	var response struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &response); err == nil && response.Error.Code != "" {
		code := strings.TrimSpace(response.Error.Code)
		if len(code) <= 64 {
			for _, char := range code {
				if (char >= 'a' && char <= 'z') ||
					(char >= 'A' && char <= 'Z') ||
					(char >= '0' && char <= '9') ||
					char == '.' || char == '_' || char == '-' {
					continue
				}
				return "未知错误"
			}
			return code
		}
	}
	return "未知错误"
}
