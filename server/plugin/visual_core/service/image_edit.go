package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"

	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils/aimedia"
	"go.uber.org/zap"
)

// 共享视觉底座：所有场景插件的图生图出口。
// 场景插件禁止自行拼 /images/edits 请求，也禁止互相借用彼此的私有图生图实现。
const (
	// MaxImageBytes 单张输入图与生成图的体积上限。
	MaxImageBytes = 20 * 1024 * 1024
	// MaxImageInputs 单次图片编辑允许携带的参考图数量上限。
	MaxImageInputs = 8
	// imageEditTimeout 图生图属于长耗时调用，真实链路观测到过 400 秒以上。
	imageEditTimeout = 6 * time.Minute
	// imageEditMaxAttempts 单次出图允许的总尝试次数（含首次）。
	//
	// OpenAI 兼容网关（new-api / 账号池系）在账号池被打空或触发限流时会立刻返回 5xx/429，
	// 这类失败与请求内容无关，隔几秒重发往往就能成功。生产上一批 5 张出图被
	// `HTTP 503 {"message":"No available compatible accounts"}` 整批秒失败，用户只能一张张
	// 手动点重试——瞬时故障应该由出口自己扛掉，而不是丢给人。
	imageEditMaxAttempts = 3
)

// 退避参数写成变量只为让测试把等待缩短到毫秒级，生产代码不要改它们。
var (
	// imageEditRetryBaseDelay 退避基数：第 n 次失败后等 n × base，给上游账号池腾出恢复时间。
	imageEditRetryBaseDelay = 3 * time.Second
	// imageEditRetryJitter 抖动上界。同一批槽位是并发失败的，不加抖动它们会在同一毫秒
	// 一起重发，把刚缓过来的账号池再打空一次。
	imageEditRetryJitter = 1 * time.Second
)

// imageEditClient 是本底座唯一的图生图出口客户端，**强制 HTTP/1.1**。
//
// 别改回 http.DefaultTransport：默认 Transport 会启用 HTTP/2，多个并发出图请求
// 被复用到同一条 h2 连接上多路复用，OpenAI 兼容网关（new-api 系）在大体积 multipart
// 上传时会直接 RST_STREAM 把流全掐掉，表现为整批任务同时失败：
//
//	Post ".../v1/images/edits": stream error: stream ID 35; INTERNAL_ERROR; received from peer
//
// stream ID 是 HTTP/2 独有概念，同批次里递增的奇数流即同一条连接的铁证。
// ai_image_gen 早已因同一现象强制 HTTP/1.1（见其 external_api/http_client.go 的 baseTransport），
// 这里是同一条结论在共享底座上的收口。
var imageEditClient = &http.Client{
	Timeout: imageEditTimeout,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   60 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   60 * time.Second,
		ResponseHeaderTimeout: imageEditTimeout,
		IdleConnTimeout:       90 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		// 每个并发槽位各占一条连接，闲置后留着复用，避免每张图都重新握手。
		MaxIdleConnsPerHost: maxConcurrentImageEdits,
		ForceAttemptHTTP2:   false,
		TLSNextProto:        make(map[string]func(string, *tls.Conn) http.RoundTripper),
	},
}

// maxConcurrentImageEdits 是各场景插件出图并发数的经验上界，只用于给连接池定容。
const maxConcurrentImageEdits = 8

// ImageInput 是一张送进图片模型的输入图，顺序即提示词里的「图1 / 图2」。
type ImageInput struct {
	Content  []byte
	MIMEType string
	Filename string
}

// ImageEditInput 描述一次图片编辑调用。
type ImageEditInput struct {
	Model  mmModel.Model
	Inputs []ImageInput
	Prompt string
	Width  int
	Height int
}

// ImageEditOutput 是图片模型返回的单张结果。
type ImageEditOutput struct {
	Content   []byte
	MIMEType  string
	Width     int
	Height    int
	ModelName string
}

type imageEditResponse struct {
	Data []struct {
		Base64JSON string `json:"b64_json"`
		URL        string `json:"url"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ValidateImageEditModel 校验模型是否具备参考图编辑能力。
// 调用方应在创建任务时就先调它做前置拦截，避免把注定失败的任务放进队列。
func ValidateImageEditModel(imageModel mmModel.Model) error {
	if strings.TrimSpace(imageModel.Name) == "" {
		return fmt.Errorf("默认图片模型名称为空")
	}
	if strings.ToLower(strings.TrimSpace(imageModel.ModelType)) != mmModel.DefaultKeyImage {
		return fmt.Errorf("默认图片模型类型必须为 image，当前为 %s", imageModel.ModelType)
	}
	if !aimedia.SupportsGPTImageEditProtocol(imageModel.Name, imageModel.Provider.Type) {
		return fmt.Errorf("当前图片模型供应商不支持参考图编辑协议: %s", imageModel.Provider.Type)
	}
	if strings.TrimSpace(imageModel.Provider.BaseUrl) == "" || strings.TrimSpace(imageModel.Provider.ApiKey) == "" {
		return fmt.Errorf("图片模型 BaseURL 或 API Key 未配置")
	}
	return nil
}

// ImageEdit 以一张或多张参考图 + 提示词生成一张新图。
// 与场景插件私有实现的区别：输入数量下限是 1（服装提取只有一张源图），
// 上限由 MaxImageInputs 控制；输出比例是否符合业务预期由调用方自行判断。
func ImageEdit(ctx context.Context, in ImageEditInput) (ImageEditOutput, error) {
	if err := ValidateImageEditModel(in.Model); err != nil {
		return ImageEditOutput{}, err
	}
	body, contentType, err := BuildImageEditMultipart(in.Model.Name, in.Inputs, in.Prompt, in.Width, in.Height)
	if err != nil {
		return ImageEditOutput{}, err
	}
	endpoint := strings.TrimRight(in.Model.Provider.BaseUrl, "/") + "/images/edits"

	var lastErr error
	for attempt := 1; attempt <= imageEditMaxAttempts; attempt++ {
		generated, mimeType, err := requestImageEdit(ctx, endpoint, in.Model.Provider.ApiKey, contentType, body)
		if err == nil {
			width, height, err := DecodeImageDimensions(generated)
			if err != nil {
				return ImageEditOutput{}, err
			}
			return ImageEditOutput{
				Content:   generated,
				MIMEType:  mimeType,
				Width:     width,
				Height:    height,
				ModelName: in.Model.Name,
			}, nil
		}
		lastErr = err

		var upstream *upstreamError
		if !errors.As(err, &upstream) || !upstream.retryable {
			return ImageEditOutput{}, err
		}
		// attempts 落在错误对象上，最终报给用户的那条消息才说得清「重试过几次仍失败」。
		upstream.attempts = attempt
		if attempt == imageEditMaxAttempts {
			break
		}
		if global.GVA_LOG != nil {
			global.GVA_LOG.Warn("图片模型瞬时失败，准备重试",
				zap.String("model", in.Model.Name), zap.Int("attempt", attempt),
				zap.Int("statusCode", upstream.statusCode), zap.String("upstream", TrimText(upstream.body, 300)))
		}
		if waitErr := waitBeforeImageEditRetry(ctx, attempt); waitErr != nil {
			// 上下文已取消：别再发请求，但报最后一次真实的上游失败，比报 context canceled 有用。
			break
		}
	}
	return ImageEditOutput{}, lastErr
}

// requestImageEdit 发一次出图请求。body 每次都用新的 Reader 包一层，所以可以安全重发。
func requestImageEdit(ctx context.Context, endpoint, apiKey, contentType string, body []byte) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("创建图片模型请求失败: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", contentType)
	response, err := imageEditClient.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("图片模型请求失败: %w", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, MaxImageBytes*2+1))
	if err != nil {
		return nil, "", fmt.Errorf("读取图片模型响应失败: %w", err)
	}
	return decodeImageEditResponse(response.StatusCode, content)
}

func waitBeforeImageEditRetry(ctx context.Context, attempt int) error {
	delay := time.Duration(attempt) * imageEditRetryBaseDelay
	if imageEditRetryJitter > 0 {
		delay += time.Duration(rand.Int63n(int64(imageEditRetryJitter)))
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// upstreamError 是上游网关返回的非 2xx。retryable 表示这次失败与请求内容无关、重发可能自愈。
type upstreamError struct {
	statusCode int
	body       string
	retryable  bool
	attempts   int
}

func (e *upstreamError) Error() string {
	retried := ""
	if e.attempts > 1 {
		retried = fmt.Sprintf("，已重试 %d 次", e.attempts-1)
	}
	if e.retryable {
		// 原文照留：账号池空了还是限流了，只有它说得清，运维要靠它定位。
		return fmt.Sprintf("图片模型暂时不可用：上游网关无可用账号或触发限流（HTTP %d%s）。请稍后重试，或在模型管理中更换默认图片模型。上游返回：%s",
			e.statusCode, retried, TrimText(e.body, 300))
	}
	return fmt.Sprintf("图片模型返回 HTTP %d%s: %s", e.statusCode, retried, TrimText(e.body, 500))
}

// isRetryableUpstreamStatus 只认「上游明确没干活」的状态：排队、限流、网关层没接上、无可用账号。
// 500 故意不在其中——它可能是上游已经出完图才炸的，重发等于让客户为同一张图多付一次上游费用。
func isRetryableUpstreamStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusRequestTimeout, http.StatusTooManyRequests,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func decodeImageEditResponse(statusCode int, content []byte) ([]byte, string, error) {
	if statusCode < 200 || statusCode >= 300 {
		return nil, "", &upstreamError{statusCode: statusCode, body: string(content), retryable: isRetryableUpstreamStatus(statusCode), attempts: 1}
	}
	var result imageEditResponse
	if err := json.Unmarshal(content, &result); err != nil {
		return nil, "", fmt.Errorf("解析图片模型响应失败: %w", err)
	}
	if result.Error != nil {
		return nil, "", fmt.Errorf("图片模型返回错误: %s", TrimText(result.Error.Message, 500))
	}
	if len(result.Data) == 0 || result.Data[0].Base64JSON == "" {
		// 不接受远程 URL：那会让服务端按模型返回的地址发起请求，等于把 SSRF 面交给上游。
		return nil, "", fmt.Errorf("图片模型未返回 b64_json；共享视觉底座不接受不受控远程 URL")
	}
	generated, err := base64.StdEncoding.DecodeString(result.Data[0].Base64JSON)
	if err != nil {
		return nil, "", fmt.Errorf("解码生成图失败: %w", err)
	}
	if len(generated) == 0 || len(generated) > MaxImageBytes {
		return nil, "", fmt.Errorf("生成图为空或超过 20MB")
	}
	mimeType := http.DetectContentType(generated)
	if !IsSupportedImageMIME(mimeType) {
		return nil, "", fmt.Errorf("图片模型返回了不支持的文件类型: %s", mimeType)
	}
	return generated, mimeType, nil
}

// DecodeImageDimensions 解析图片实际宽高，同时兼作「这确实是一张能解码的图」的校验。
func DecodeImageDimensions(content []byte) (int, int, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return 0, 0, fmt.Errorf("解码图片尺寸失败: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return 0, 0, fmt.Errorf("图片宽高无效: %dx%d", config.Width, config.Height)
	}
	return config.Width, config.Height, nil
}

// IsSupportedImageMIME 报告该 MIME 是否属于底座支持的图片类型。
func IsSupportedImageMIME(value string) bool {
	return value == "image/jpeg" || value == "image/png" || value == "image/webp"
}

// ExtensionForMIME 返回该 MIME 对应的文件扩展名。
func ExtensionForMIME(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ".jpg"
	}
}

// TrimText 按 rune 截断文本，避免把上游的长报文原样灌进日志或数据库列。
func TrimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}
