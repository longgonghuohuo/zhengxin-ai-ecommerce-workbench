// Package external_api 封装模型管理插件直接对接的第三方原子能力客户端。
// 这里实现火山引擎录音文件识别：传入音视频 URL，服务端拉取并转写。
package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	legacyAUCCodeSuccess    = 1000
	legacyAUCCodeProcessing = 2000

	bigModelCodeSuccess    = "20000000"
	bigModelCodeProcessing = "20000001"
	bigModelCodeQueued     = "20000002"
	defaultAUCResourceID   = "volc.seedasr.auc"

	maxAUCSubmitResponseBytes = 1 << 20
	maxAUCQueryResponseBytes  = 64 << 20
)

// VolcengineAUCClient 火山引擎录音文件识别客户端。
type VolcengineAUCClient struct {
	BaseURL     string
	AppID       string
	Token       string
	ResourceID  string
	Cluster     string
	UseLegacyV1 bool
	Client      *http.Client
}

// NewVolcengineAUCClient 构造客户端。
// target 为空时使用 v3 录音文件识别 2.0；只有明确的 volc_auc_* cluster 才回退旧版 v1。
func NewVolcengineAUCClient(baseURL, appID, token, target string) *VolcengineAUCClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "https://openspeech.bytedance.com"
	}

	client := &VolcengineAUCClient{
		BaseURL:    baseURL,
		AppID:      strings.TrimSpace(appID),
		Token:      strings.TrimSpace(token),
		ResourceID: defaultAUCResourceID,
		Client:     newNoRedirectHTTPClient(30 * time.Second),
	}

	target = strings.TrimSpace(target)
	switch {
	case target == "":
	case strings.HasPrefix(target, "volc_auc_"):
		client.Cluster = target
		client.UseLegacyV1 = true
	default:
		client.ResourceID = target
	}
	return client
}

// AUCWord 词级识别结果（中文为逐字，毫秒偏移）。
type AUCWord struct {
	Text      string `json:"text"`
	StartTime int    `json:"start_time"`
	EndTime   int    `json:"end_time"`
}

// AUCUtterance 分句结果（毫秒偏移），含词级 Words。
type AUCUtterance struct {
	Text      string    `json:"text"`
	StartTime int       `json:"start_time"`
	EndTime   int       `json:"end_time"`
	SpeakerID *int      `json:"speaker_id,omitempty"`
	Words     []AUCWord `json:"words"`
}

// TranscribeResult 转写结果。
type TranscribeResult struct {
	Text       string
	Utterances []AUCUtterance
	DurationMs int
}

type legacyAUCSubmitResp struct {
	Resp struct {
		Code    int    `json:"code"`
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"resp"`
}

type legacyAUCQueryResp struct {
	Resp struct {
		Code       int            `json:"code"`
		Message    string         `json:"message"`
		Text       string         `json:"text"`
		Utterances []AUCUtterance `json:"utterances"`
	} `json:"resp"`
}

type bigModelQueryResp struct {
	Result struct {
		Text       string         `json:"text"`
		Utterances []AUCUtterance `json:"utterances"`
	} `json:"result"`
}

// TranscribeURL 提交音视频 URL 并轮询直到转写完成。
// 两段式凭证默认使用 v3 大模型协议；显式传旧版 cluster 时保留 v1 兼容。
func (c *VolcengineAUCClient) TranscribeURL(
	ctx context.Context,
	audioURL string,
	format string,
) (*TranscribeResult, error) {
	if strings.TrimSpace(audioURL) == "" {
		return nil, fmt.Errorf("音视频 URL 不能为空")
	}
	if c.AppID == "" || c.Token == "" {
		return nil, fmt.Errorf("火山语音识别凭证缺失(需 AppID 与 Token)")
	}

	if c.UseLegacyV1 {
		return c.transcribeLegacy(ctx, audioURL, format)
	}
	return c.transcribeBigModel(ctx, audioURL, format)
}

func (c *VolcengineAUCClient) transcribeBigModel(
	ctx context.Context,
	audioURL string,
	format string,
) (*TranscribeResult, error) {
	start := time.Now()
	requestID, logID, err := c.submitBigModel(ctx, audioURL, format)
	if err != nil {
		return nil, err
	}

	deadline := time.NewTimer(180 * time.Second)
	defer deadline.Stop()

	for {
		out, done, queryErr := c.queryBigModel(ctx, requestID, logID)
		if queryErr != nil {
			return nil, queryErr
		}
		if done {
			return buildTranscribeResult(
				out.Result.Text,
				out.Result.Utterances,
				time.Since(start),
			)
		}

		timer := time.NewTimer(2 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-deadline.C:
			timer.Stop()
			return nil, fmt.Errorf("转写超时(任务 id=%s)", requestID)
		case <-timer.C:
		}
	}
}

func (c *VolcengineAUCClient) submitBigModel(
	ctx context.Context,
	audioURL string,
	format string,
) (requestID string, logID string, err error) {
	requestID = uuid.NewString()
	audio := map[string]any{"url": audioURL}
	if format = strings.TrimSpace(format); format != "" {
		audio["format"] = format
	}
	payload, err := json.Marshal(map[string]any{
		"user":  map[string]any{"uid": c.AppID},
		"audio": audio,
		"request": map[string]any{
			"model_name": "bigmodel",
		},
	})
	if err != nil {
		return "", "", fmt.Errorf("序列化提交请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/api/v3/auc/bigmodel/submit",
		bytes.NewReader(payload),
	)
	if err != nil {
		return "", "", fmt.Errorf("创建提交请求失败: %w", err)
	}
	c.setBigModelHeaders(req, requestID, "", true)

	resp, err := c.Client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("提交转写任务失败: %w", err)
	}
	defer resp.Body.Close()

	_, err = readLimitedAUCBody(
		resp.Body,
		maxAUCSubmitResponseBytes,
		"火山语音提交响应",
	)
	if err != nil {
		return "", "", fmt.Errorf("读取提交响应失败: %w", err)
	}
	code := strings.TrimSpace(resp.Header.Get("X-Api-Status-Code"))
	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices ||
		code != bigModelCodeSuccess {
		return "", "", newBigModelAPIError("提交转写任务被拒绝", resp)
	}

	return requestID, strings.TrimSpace(resp.Header.Get("X-Tt-Logid")), nil
}

func (c *VolcengineAUCClient) queryBigModel(
	ctx context.Context,
	requestID string,
	logID string,
) (result *bigModelQueryResp, done bool, err error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/api/v3/auc/bigmodel/query",
		strings.NewReader("{}"),
	)
	if err != nil {
		return nil, false, fmt.Errorf("创建查询请求失败: %w", err)
	}
	c.setBigModelHeaders(req, requestID, logID, false)

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("查询转写结果失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := readLimitedAUCBody(
		resp.Body,
		maxAUCQueryResponseBytes,
		"火山语音查询响应",
	)
	if err != nil {
		return nil, false, fmt.Errorf("读取查询响应失败: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, false, newBigModelAPIError("查询转写结果失败", resp)
	}
	code := strings.TrimSpace(resp.Header.Get("X-Api-Status-Code"))
	switch code {
	case bigModelCodeSuccess:
		var out bigModelQueryResp
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, false, newBigModelParseError("解析查询响应失败", err, resp)
		}
		return &out, true, nil
	case bigModelCodeProcessing, bigModelCodeQueued:
		return nil, false, nil
	default:
		return nil, false, newBigModelAPIError("转写失败", resp)
	}
}

func (c *VolcengineAUCClient) setBigModelHeaders(
	req *http.Request,
	requestID string,
	logID string,
	includeSequence bool,
) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-App-Key", c.AppID)
	req.Header.Set("X-Api-Access-Key", c.Token)
	req.Header.Set("X-Api-Resource-Id", c.ResourceID)
	req.Header.Set("X-Api-Request-Id", requestID)
	if includeSequence {
		req.Header.Set("X-Api-Sequence", "-1")
	}
	if logID != "" {
		req.Header.Set("X-Tt-Logid", logID)
	}
}

func newBigModelAPIError(action string, resp *http.Response) error {
	return fmt.Errorf(
		"%s: HTTP=%d, code=%s, request_id=%s, logid=%s, msg=%s",
		action,
		resp.StatusCode,
		valueOr(strings.TrimSpace(resp.Header.Get("X-Api-Status-Code")), "unknown"),
		valueOr(bigModelRequestID(resp), "unknown"),
		valueOr(safeHeaderValue(resp.Header.Get("X-Tt-Logid")), "unknown"),
		valueOr(safeHeaderValue(resp.Header.Get("X-Api-Message")), "unknown"),
	)
}

func newBigModelParseError(action string, parseErr error, resp *http.Response) error {
	return fmt.Errorf(
		"%s: %w, request_id=%s, logid=%s",
		action,
		parseErr,
		valueOr(bigModelRequestID(resp), "unknown"),
		valueOr(safeHeaderValue(resp.Header.Get("X-Tt-Logid")), "unknown"),
	)
}

func bigModelRequestID(resp *http.Response) string {
	if resp.Request == nil {
		return ""
	}
	return safeHeaderValue(resp.Request.Header.Get("X-Api-Request-Id"))
}

func safeHeaderValue(value string) string {
	value = strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == '\t' {
			return ' '
		}
		return r
	}, strings.TrimSpace(value))
	return truncate(value, 200)
}

func (c *VolcengineAUCClient) transcribeLegacy(
	ctx context.Context,
	audioURL string,
	format string,
) (*TranscribeResult, error) {
	if strings.TrimSpace(format) == "" {
		format = "mp4"
	}

	start := time.Now()
	id, err := c.submitLegacy(ctx, audioURL, format)
	if err != nil {
		return nil, err
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	deadline := time.NewTimer(180 * time.Second)
	defer deadline.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, fmt.Errorf("转写超时(任务 id=%s)", id)
		case <-ticker.C:
			out, done, queryErr := c.queryLegacy(ctx, id)
			if queryErr != nil {
				return nil, queryErr
			}
			if done {
				return buildTranscribeResult(
					out.Resp.Text,
					out.Resp.Utterances,
					time.Since(start),
				)
			}
		}
	}
}

func (c *VolcengineAUCClient) submitLegacy(
	ctx context.Context,
	audioURL string,
	format string,
) (string, error) {
	payload, err := json.Marshal(map[string]any{
		"app": map[string]any{
			"appid":   c.AppID,
			"token":   c.Token,
			"cluster": c.Cluster,
		},
		"user": map[string]any{"uid": "model_manager_asr"},
		"audio": map[string]any{
			"format": format,
			"url":    audioURL,
		},
		"additions": map[string]any{"use_itn": "True"},
	})
	if err != nil {
		return "", fmt.Errorf("序列化提交请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/api/v1/auc/submit",
		bytes.NewReader(payload),
	)
	if err != nil {
		return "", fmt.Errorf("创建提交请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer; %s", c.Token))

	resp, err := c.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("提交转写任务失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := readLimitedAUCBody(
		resp.Body,
		maxAUCSubmitResponseBytes,
		"火山语音旧版提交响应",
	)
	if err != nil {
		return "", fmt.Errorf("读取提交响应失败: %w", err)
	}
	var out legacyAUCSubmitResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("解析提交响应失败: %w", err)
	}
	if out.Resp.Code != legacyAUCCodeSuccess || out.Resp.ID == "" {
		return "", fmt.Errorf(
			"提交转写任务被拒绝: code=%d, msg=%s",
			out.Resp.Code,
			out.Resp.Message,
		)
	}
	return out.Resp.ID, nil
}

func (c *VolcengineAUCClient) queryLegacy(
	ctx context.Context,
	id string,
) (result *legacyAUCQueryResp, done bool, err error) {
	payload, err := json.Marshal(map[string]any{
		"appid":   c.AppID,
		"token":   c.Token,
		"cluster": c.Cluster,
		"id":      id,
	})
	if err != nil {
		return nil, false, fmt.Errorf("序列化查询请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/api/v1/auc/query",
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, false, fmt.Errorf("创建查询请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer; %s", c.Token))

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("查询转写结果失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := readLimitedAUCBody(
		resp.Body,
		maxAUCQueryResponseBytes,
		"火山语音旧版查询响应",
	)
	if err != nil {
		return nil, false, fmt.Errorf("读取查询响应失败: %w", err)
	}
	var out legacyAUCQueryResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false, fmt.Errorf("解析查询响应失败: %w", err)
	}
	switch out.Resp.Code {
	case legacyAUCCodeSuccess:
		return &out, true, nil
	case legacyAUCCodeProcessing:
		return &out, false, nil
	default:
		return nil, false, fmt.Errorf(
			"转写失败: code=%d, msg=%s",
			out.Resp.Code,
			out.Resp.Message,
		)
	}
}

func buildTranscribeResult(
	text string,
	utterances []AUCUtterance,
	elapsed time.Duration,
) (*TranscribeResult, error) {
	text = strings.TrimSpace(text)
	if text == "" && len(utterances) > 0 {
		parts := make([]string, 0, len(utterances))
		for _, utterance := range utterances {
			if part := strings.TrimSpace(utterance.Text); part != "" {
				parts = append(parts, part)
			}
		}
		text = strings.Join(parts, "")
	}
	if text == "" {
		return nil, fmt.Errorf("未识别到语音内容(可能为纯音乐/无人声)")
	}
	return &TranscribeResult{
		Text:       text,
		Utterances: utterances,
		DurationMs: int(elapsed.Milliseconds()),
	}, nil
}

func valueOr(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func readLimitedAUCBody(reader io.Reader, limit int64, label string) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, fmt.Errorf("读取%s失败: %w", label, err)
	}
	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("%s超过 %d 字节限制", label, limit)
	}
	return raw, nil
}
