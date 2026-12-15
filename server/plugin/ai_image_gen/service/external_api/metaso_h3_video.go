package external_api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

// MetasoH3VideoGenerator 调用秘塔代理的 MiniMax H3 V2 视频协议。
type MetasoH3VideoGenerator struct {
	config      MetasoH3VideoConfig
	modelName   string
	client      *http.Client
	uploadAsset func(*http.Client, string, string) (string, error)
	logger      *zap.Logger
}

type MetasoH3VideoConfig struct {
	Host string
	Key  string
}

type metasoH3HTTPError struct {
	statusCode int
	body       string
}

func (e *metasoH3HTTPError) Error() string {
	return fmt.Sprintf("秘塔 MiniMax H3 返回 %d: %s", e.statusCode, e.body)
}

func isRetryableMetasoH3PollError(err error) bool {
	var httpErr *metasoH3HTTPError
	if !errors.As(err, &httpErr) {
		return true // 传输层瞬时错误
	}
	return httpErr.statusCode == http.StatusTooManyRequests || httpErr.statusCode >= http.StatusInternalServerError
}

const (
	metasoH3CreateTimeout = 2 * time.Minute
	metasoH3PollTimeout   = 45 * time.Minute
	metasoH3PollInterval  = 5 * time.Second
)

func NewMetasoH3VideoGenerator(cfg MetasoH3VideoConfig, modelName string, logger *zap.Logger) *MetasoH3VideoGenerator {
	return &MetasoH3VideoGenerator{
		config:      cfg,
		modelName:   strings.TrimSpace(modelName),
		client:      newDirectPaidProviderHTTPClient(metasoH3PollTimeout),
		uploadAsset: DownloadAndUploadAsset,
		logger:      logger,
	}
}

func (g *MetasoH3VideoGenerator) GetModelName() string { return g.modelName }

func (g *MetasoH3VideoGenerator) Generate(req *VideoGenerateRequest) (*VideoGenerateResponse, error) {
	taskID, err := g.createTask(req)
	if err != nil {
		return nil, err
	}
	videoURL, duration, err := g.waitUntilCompleted(taskID)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("ai-gen/video-%d%s", time.Now().UnixNano(), fileExtFromURL(videoURL))
	uploadedURL, err := g.uploadAsset(g.client, videoURL, key)
	if err != nil {
		return nil, fmt.Errorf("转存秘塔 MiniMax H3 视频结果失败: %w", err)
	}
	if duration <= 0 {
		duration = NormalizeMetasoH3Duration(req.DurationSec)
	}
	return &VideoGenerateResponse{
		TaskID:      taskID,
		Videos:      []string{uploadedURL},
		DurationSec: duration,
	}, nil
}

func (g *MetasoH3VideoGenerator) base() string {
	host := strings.TrimRight(strings.TrimSpace(g.config.Host), "/")
	return strings.TrimSuffix(host, "/v2")
}

func (g *MetasoH3VideoGenerator) createTask(req *VideoGenerateRequest) (string, error) {
	resolution, err := NormalizeMetasoH3Resolution(req.Resolution)
	if err != nil {
		return "", err
	}
	content := []map[string]any{{
		"type": "text",
		"text": strings.TrimSpace(req.Prompt),
	}}
	for _, frame := range []struct {
		url  string
		role string
	}{
		{url: req.FirstFrameUrl, role: "first_frame"},
		{url: req.LastFrameUrl, role: "last_frame"},
	} {
		if url := strings.TrimSpace(frame.url); isHTTPURL(url) {
			content = append(content, map[string]any{
				"type":      "image_url",
				"image_url": map[string]string{"url": url},
				"role":      frame.role,
			})
		}
	}
	ratio := normalizeMetasoH3Ratio(req.AspectRatio, req.Orientation)
	if len(content) > 1 {
		ratio = "adaptive"
	}
	payload := map[string]any{
		"model":              g.modelName,
		"content":            content,
		"resolution":         resolution,
		"duration":           NormalizeMetasoH3Duration(req.DurationSec),
		"ratio":              ratio,
		"context_ir_enabled": false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化秘塔 MiniMax H3 请求失败: %w", err)
	}
	raw, err := g.do(http.MethodPost, g.base()+"/v2/video_generation", body, metasoH3CreateTimeout)
	if err != nil {
		return "", err
	}
	var response struct {
		TaskID string `json:"task_id"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return "", fmt.Errorf("解析秘塔 MiniMax H3 创建响应失败: %w (body=%s)", err, truncateForLog(raw))
	}
	if strings.TrimSpace(response.TaskID) == "" {
		return "", fmt.Errorf("秘塔 MiniMax H3 未返回任务ID: %s", truncateForLog(raw))
	}
	return strings.TrimSpace(response.TaskID), nil
}

func (g *MetasoH3VideoGenerator) waitUntilCompleted(taskID string) (string, int, error) {
	deadline := time.Now().Add(metasoH3PollTimeout)
	endpoint := g.base() + "/v2/query/video_generation/" + url.PathEscape(taskID)
	for {
		if time.Now().After(deadline) {
			return "", 0, fmt.Errorf("秘塔 MiniMax H3 视频生成超时(任务 %s)", taskID)
		}
		raw, err := g.do(http.MethodGet, endpoint, nil, time.Minute)
		if err != nil {
			if !isRetryableMetasoH3PollError(err) {
				return "", 0, fmt.Errorf("查询秘塔 MiniMax H3 任务失败: %w", err)
			}
			if g.logger != nil {
				g.logger.Warn("[秘塔 MiniMax H3] 轮询失败,稍后重试", zap.String("taskId", taskID), zap.Error(err))
			}
			time.Sleep(metasoH3PollInterval)
			continue
		}
		var response struct {
			Task struct {
				Status     string `json:"status"`
				Duration   int    `json:"duration"`
				FailReason string `json:"fail_reason"`
				Content    struct {
					URL string `json:"url"`
				} `json:"content"`
				Error struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"task"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(raw, &response); err != nil {
			if g.logger != nil {
				g.logger.Warn("[秘塔 MiniMax H3] 轮询响应解析失败,稍后重试",
					zap.String("taskId", taskID), zap.Error(err), zap.String("body", truncateForLog(raw)))
			}
			time.Sleep(metasoH3PollInterval)
			continue
		}
		switch strings.ToLower(strings.TrimSpace(response.Task.Status)) {
		case "succeeded", "success", "completed":
			videoURL := strings.TrimSpace(response.Task.Content.URL)
			if videoURL == "" {
				return "", 0, fmt.Errorf("秘塔 MiniMax H3 任务已完成但未返回视频地址: %s", truncateForLog(raw))
			}
			return videoURL, response.Task.Duration, nil
		case "failed", "cancelled", "canceled":
			message := firstNonEmpty(response.Error.Message, response.Task.Error.Message, response.Task.FailReason)
			if message == "" {
				message = truncateForLog(raw)
			}
			return "", 0, fmt.Errorf("秘塔 MiniMax H3 视频生成失败: %s", message)
		}
		time.Sleep(metasoH3PollInterval)
	}
}

// NormalizeMetasoH3Resolution 归一化 H3 的两个合法输出档位；空值默认 768P。
func NormalizeMetasoH3Resolution(resolution string) (string, error) {
	value := strings.TrimSpace(resolution)
	if value == "" || strings.EqualFold(value, "768p") {
		return "768P", nil
	}
	if strings.EqualFold(value, "2k") {
		return "2K", nil
	}
	return "", fmt.Errorf("MiniMax-H3 不支持分辨率 %s(可选: 768P/2K)", resolution)
}

// NormalizeMetasoH3Duration 归一化 H3 的计费与生成时长：空值默认 5 秒，合法范围 4–15 秒。
func NormalizeMetasoH3Duration(duration int) int {
	if duration <= 0 {
		return 5
	}
	if duration < 4 {
		return 4
	}
	if duration > 15 {
		return 15
	}
	return duration
}

func normalizeMetasoH3Ratio(aspectRatio, orientation string) string {
	switch strings.TrimSpace(aspectRatio) {
	case "21:9", "16:9", "4:3", "1:1", "3:4", "9:16":
		return strings.TrimSpace(aspectRatio)
	}
	switch strings.ToLower(strings.TrimSpace(orientation)) {
	case "portrait":
		return "9:16"
	case "square":
		return "1:1"
	default:
		return "16:9"
	}
}

func (g *MetasoH3VideoGenerator) do(method, url string, body []byte, timeout time.Duration) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, fmt.Errorf("创建秘塔 MiniMax H3 请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(g.config.Key))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := *g.client
	client.Timeout = timeout
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求秘塔 MiniMax H3 失败: %w", err)
	}
	defer response.Body.Close()
	raw, err := ReadAllLimited(response.Body, MaxProviderJSONBytes)
	if err != nil {
		return nil, fmt.Errorf("读取秘塔 MiniMax H3 响应失败: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, &metasoH3HTTPError{statusCode: response.StatusCode, body: truncateForLog(raw)}
	}
	return raw, nil
}
