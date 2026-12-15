package utils

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/plugin"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmsvc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
	openaisdk "github.com/sashabaranov/go-openai"
)

// 定义错误类型
var (
	ErrEmbedderConnection = errors.New("无法创建Embedder")
	ErrEmbedderParams     = errors.New("无效的Embedder参数")
)

const (
	knowledgeVectorDimensions = 1024
	embeddingBatchSize        = 4
	embeddingMaxAttempts      = 3
	embeddingMaxInputRunes    = 6000
	embeddingMaxConcurrency   = 2
)

var embeddingRequestSemaphore = make(chan struct{}, embeddingMaxConcurrency)

type reliableEmbedderConfig struct {
	BatchSize     int
	MaxAttempts   int
	MaxInputRunes int
	Semaphore     chan struct{}
	RetryDelay    func(error, int) time.Duration
	Sleep         func(context.Context, time.Duration) error
}

type reliableEmbedder struct {
	client embedding.Embedder
	config reliableEmbedderConfig
}

type retryAfterError interface {
	RetryAfter() time.Duration
}

func defaultReliableEmbedderConfig() reliableEmbedderConfig {
	return reliableEmbedderConfig{
		BatchSize:     embeddingBatchSize,
		MaxAttempts:   embeddingMaxAttempts,
		MaxInputRunes: embeddingMaxInputRunes,
		Semaphore:     embeddingRequestSemaphore,
		RetryDelay:    embeddingRetryDelay,
		Sleep:         sleepWithContext,
	}
}

func newReliableEmbedder(client embedding.Embedder, config reliableEmbedderConfig) embedding.Embedder {
	defaults := defaultReliableEmbedderConfig()
	if config.BatchSize <= 0 {
		config.BatchSize = defaults.BatchSize
	}
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = defaults.MaxAttempts
	}
	if config.MaxInputRunes <= 0 {
		config.MaxInputRunes = defaults.MaxInputRunes
	}
	if config.Semaphore == nil {
		config.Semaphore = defaults.Semaphore
	}
	if config.RetryDelay == nil {
		config.RetryDelay = defaults.RetryDelay
	}
	if config.Sleep == nil {
		config.Sleep = defaults.Sleep
	}
	return &reliableEmbedder{client: client, config: config}
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func embeddingRetryDelay(err error, attempt int) time.Duration {
	var retryAfter retryAfterError
	if errors.As(err, &retryAfter) {
		if delay := retryAfter.RetryAfter(); delay > 0 {
			return delay
		}
	}
	base := 300 * time.Millisecond * time.Duration(1<<(attempt-1))
	jitterLimit := base / 4
	if jitterLimit <= 0 {
		return base
	}
	return base + time.Duration(rand.Int63n(int64(jitterLimit)+1))
}

func embeddingHTTPStatus(err error) int {
	var apiErr *openaisdk.APIError
	if errors.As(err, &apiErr) {
		return apiErr.HTTPStatusCode
	}
	var requestErr *openaisdk.RequestError
	if errors.As(err, &requestErr) {
		return requestErr.HTTPStatusCode
	}
	return 0
}

func isTransientEmbeddingError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) && networkErr.Timeout() {
		return true
	}
	if status := embeddingHTTPStatus(err); status == http.StatusTooManyRequests || status >= 500 {
		return true
	}
	message := strings.ToLower(err.Error())
	transientMarkers := []string{
		"429", "too many requests", "rate limit", "timeout", "timed out",
		"status code: 500", "status code: 502", "status code: 503", "status code: 504",
		"status=500", "status=502", "status=503", "status=504",
		"service unavailable", "bad gateway", "gateway timeout",
	}
	for _, marker := range transientMarkers {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func (e *reliableEmbedder) EmbedStrings(
	ctx context.Context,
	texts []string,
	opts ...embedding.Option,
) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("%w: 文本列表不能为空", ErrEmbedderParams)
	}
	for i, text := range texts {
		if runeCount := len([]rune(text)); runeCount > e.config.MaxInputRunes {
			return nil, fmt.Errorf(
				"%w: 第 %d 条输入过长（%d 字），安全上限为 %d 字，请先分块",
				ErrEmbedderParams,
				i+1,
				runeCount,
				e.config.MaxInputRunes,
			)
		}
	}

	allEmbeddings := make([][]float64, 0, len(texts))
	for start := 0; start < len(texts); start += e.config.BatchSize {
		end := start + e.config.BatchSize
		if end > len(texts) {
			end = len(texts)
		}
		batchEmbeddings, err := e.embedBatch(ctx, texts[start:end], opts...)
		if err != nil {
			return nil, fmt.Errorf("嵌入批次 %d-%d 失败: %w", start+1, end, err)
		}
		allEmbeddings = append(allEmbeddings, batchEmbeddings...)
	}
	return allEmbeddings, nil
}

func (e *reliableEmbedder) embedBatch(
	ctx context.Context,
	texts []string,
	opts ...embedding.Option,
) ([][]float64, error) {
	for attempt := 1; attempt <= e.config.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		select {
		case e.config.Semaphore <- struct{}{}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		embeddings, err := e.client.EmbedStrings(ctx, texts, opts...)
		<-e.config.Semaphore

		if err == nil {
			if len(embeddings) != len(texts) {
				return nil, fmt.Errorf("向量数量不匹配: 请求 %d 条，返回 %d 条", len(texts), len(embeddings))
			}
			return embeddings, nil
		}
		if !isTransientEmbeddingError(err) || attempt == e.config.MaxAttempts {
			return nil, fmt.Errorf("上游向量化失败（尝试 %d 次）: %w", attempt, err)
		}

		delay := e.config.RetryDelay(err, attempt)
		log.Printf("向量化遇到瞬时错误，第 %d/%d 次请求失败，%s 后重试: %v", attempt, e.config.MaxAttempts, delay, err)
		if err := e.config.Sleep(ctx, delay); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("向量化重试流程异常结束")
}

// embeddingDimensions keeps variable-dimension embeddings compatible
// with the knowledge tables' vector(1024) columns. Fixed-dimension providers
// reject the dimensions request field, so it stays omitted for them.
func embeddingDimensions(modelName string, configured int) *int {
	if configured > 0 {
		dimensions := configured
		return &dimensions
	}
	normalized := strings.ToLower(strings.TrimSpace(modelName))
	if strings.HasPrefix(normalized, "text-embedding-3-") ||
		strings.HasPrefix(normalized, "doubao-embedding-large-text-") ||
		strings.HasPrefix(normalized, "doubao-embedding-vision") {
		dimensions := knowledgeVectorDimensions
		return &dimensions
	}
	return nil
}

func useVolcengineMultimodalEmbedding(providerType, modelName string) bool {
	normalizedProviderType := strings.TrimSpace(providerType)
	return (normalizedProviderType == "" || strings.EqualFold(normalizedProviderType, "volcengine")) &&
		strings.HasPrefix(strings.ToLower(strings.TrimSpace(modelName)), "doubao-embedding-vision")
}

type volcengineMultimodalEmbedder struct {
	client     *external_api.VolcengineEmbeddingClient
	model      string
	dimensions int
}

func (e *volcengineMultimodalEmbedder) EmbedStrings(
	ctx context.Context,
	texts []string,
	opts ...embedding.Option,
) ([][]float64, error) {
	options := embedding.GetCommonOptions(&embedding.Options{Model: &e.model}, opts...)
	modelName := e.model
	if options.Model != nil {
		modelName = *options.Model
	}
	return e.client.Embed(ctx, modelName, texts, e.dimensions)
}

// EmbedderManager 管理文本向量化模型
type EmbedderManager struct {
	Client embedding.Embedder
}

var newEmbedderManager = NewEmbedderManager

// GetEmbedderManager resolves the current default embedding configuration on
// every call. Initialization is local and cheap; caching it would permanently
// retain a startup error or keep using a model after administrators switch the
// default at runtime.
func GetEmbedderManager(ctx context.Context) (*EmbedderManager, error) {
	return newEmbedderManager(ctx)
}

func GetEmbedder(ctx context.Context) (embedding.Embedder, error) {
	embedderManager, err := GetEmbedderManager(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取EmbedderManager失败: %v", err)
	}
	return embedderManager.Client, nil
}

// NewEmbedderManager 创建Embedder管理器并初始化连接
func NewEmbedderManager(ctx context.Context) (*EmbedderManager, error) {
	// 凭证优先取 model_manager「默认嵌入模型」(mm_default.key='embedding')，回退 config.yaml
	config := plugin.Config.EmbeddingConfig
	providerType := ""
	if m, err := mmsvc.Service.DefaultService.GetDefaultEmbedding(ctx); err == nil &&
		m.Provider.BaseUrl != "" && m.Provider.ApiKey != "" {
		config.APIKey = m.Provider.ApiKey
		config.BaseURL = m.Provider.BaseUrl
		config.Model = m.Name
		config.Dimensions = 0 // 用模型原生维度(bge-m3=1024 等固定维度模型不接受 dimensions 入参)
		providerType = m.Provider.Type
	}

	// 没有可用的默认嵌入模型时会用到 config.yaml 里的地址，它同样只能指向中转站。
	if providerType == "" && mmModel.RelayReadsEnforced() {
		if err := mmModel.ValidateRelayBaseURL(config.BaseURL); err != nil {
			return nil, fmt.Errorf("%w: 嵌入模型需要在「模型管理」的 MuskLove AI 下配置", ErrEmbedderParams)
		}
	}

	if config.APIKey == "" {
		return nil, fmt.Errorf("%w: API密钥不能为空", ErrEmbedderParams)
	}

	if config.Model == "" {
		config.Model = "text-embedding-3-small" // 默认模型
	}

	// 创建HTTP客户端
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	if useVolcengineMultimodalEmbedding(providerType, config.Model) {
		client := &volcengineMultimodalEmbedder{
			client: external_api.NewVolcengineEmbeddingClient(
				config.BaseURL,
				config.APIKey,
				nil,
			),
			model:      config.Model,
			dimensions: knowledgeVectorDimensions,
		}
		return &EmbedderManager{
			Client: newReliableEmbedder(client, defaultReliableEmbedderConfig()),
		}, nil
	}

	// 创建Embedder
	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:     config.APIKey,
		Model:      config.Model,
		BaseURL:    config.BaseURL,
		HTTPClient: httpClient,
		Dimensions: embeddingDimensions(config.Model, config.Dimensions),
	})

	if err != nil {
		log.Printf("创建Embedder失败: %v", err)
		return nil, fmt.Errorf("%w: %v", ErrEmbedderConnection, err)
	}

	return &EmbedderManager{
		Client: newReliableEmbedder(embedder, defaultReliableEmbedderConfig()),
	}, nil
}

// EmbedText 将文本转换为向量
func (e *EmbedderManager) EmbedText(ctx context.Context, text string) ([]float64, error) {
	if text == "" {
		return nil, fmt.Errorf("%w: 文本不能为空", ErrEmbedderParams)
	}

	embeddings, err := e.Client.EmbedStrings(ctx, []string{text})
	if err != nil {
		log.Printf("文本向量化失败: %v", err)
		return nil, fmt.Errorf("向量化失败: %v", err)
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("未返回向量数据")
	}

	return embeddings[0], nil
}

// EmbedTexts 批量将多个文本转换为向量
func (e *EmbedderManager) EmbedTexts(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("%w: 文本列表不能为空", ErrEmbedderParams)
	}

	embeddings, err := e.Client.EmbedStrings(ctx, texts)
	if err != nil {
		log.Printf("批量文本向量化失败: %v", err)
		return nil, fmt.Errorf("批量向量化失败: %v", err)
	}

	return embeddings, nil
}
