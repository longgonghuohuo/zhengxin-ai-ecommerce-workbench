package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	dashScopeTaskResponseLimit = 1 << 20
	dashScopeResultLimit       = 64 << 20
)

// DashScopeFileTransClient implements Qwen recorded-file transcription. The
// source URL must remain reachable by DashScope while the asynchronous task is
// running; callers are responsible for issuing a sufficiently long-lived URL.
type DashScopeFileTransClient struct {
	BaseURL      string
	APIKey       string
	Model        string
	Client       *http.Client
	PollInterval time.Duration
	MaxWait      time.Duration
}

func NewDashScopeFileTransClient(baseURL, apiKey, modelName string) *DashScopeFileTransClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com/api/v1"
	}
	return &DashScopeFileTransClient{
		BaseURL:      baseURL,
		APIKey:       strings.TrimSpace(apiKey),
		Model:        strings.TrimSpace(modelName),
		Client:       newNoRedirectHTTPClient(45 * time.Second),
		PollInterval: 2 * time.Second,
		MaxWait:      8 * time.Minute,
	}
}

type dashScopeTaskResponse struct {
	RequestID string `json:"request_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Output    struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
		Code       string `json:"code"`
		Message    string `json:"message"`
		Results    []struct {
			SubtaskStatus    string `json:"subtask_status"`
			TranscriptionURL string `json:"transcription_url"`
			Code             string `json:"code"`
			Message          string `json:"message"`
		} `json:"results"`
	} `json:"output"`
	Usage struct {
		Duration int `json:"duration"`
	} `json:"usage"`
}

type dashScopeTranscriptionResult struct {
	Properties struct {
		OriginalDurationMs int `json:"original_duration_in_milliseconds"`
	} `json:"properties"`
	Transcripts []struct {
		Text              string `json:"text"`
		ContentDurationMs int    `json:"content_duration_in_milliseconds"`
		Sentences         []struct {
			BeginTime int    `json:"begin_time"`
			EndTime   int    `json:"end_time"`
			Text      string `json:"text"`
			SpeakerID *int   `json:"speaker_id"`
			Words     []struct {
				BeginTime int    `json:"begin_time"`
				EndTime   int    `json:"end_time"`
				Text      string `json:"text"`
			} `json:"words"`
		} `json:"sentences"`
	} `json:"transcripts"`
}

func (c *DashScopeFileTransClient) TranscribeURL(ctx context.Context, audioURL string) (*TranscribeResult, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return nil, fmt.Errorf("千问录音转写未配置 API Key")
	}
	if strings.TrimSpace(c.Model) == "" {
		return nil, fmt.Errorf("千问录音转写模型不能为空")
	}
	parsedSource, err := url.Parse(strings.TrimSpace(audioURL))
	if err != nil || parsedSource.Scheme == "" || parsedSource.Host == "" {
		return nil, fmt.Errorf("录音公网地址无效")
	}

	taskID, err := c.submit(ctx, audioURL)
	if err != nil {
		return nil, err
	}
	deadline := time.NewTimer(c.MaxWait)
	defer deadline.Stop()
	for {
		resultURL, usageSeconds, done, queryErr := c.query(ctx, taskID)
		if queryErr != nil {
			return nil, queryErr
		}
		if done {
			return c.downloadResult(ctx, resultURL, usageSeconds)
		}
		timer := time.NewTimer(c.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-deadline.C:
			timer.Stop()
			return nil, fmt.Errorf("千问录音转写等待超时")
		case <-timer.C:
		}
	}
}

func (c *DashScopeFileTransClient) submit(ctx context.Context, audioURL string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":      c.Model,
		"input":      map[string]any{"file_urls": []string{audioURL}},
		"parameters": map[string]any{"channel_id": []int{0}, "diarization_enabled": true},
	})
	if err != nil {
		return "", fmt.Errorf("编码千问录音转写请求失败: %w", err)
	}
	var response dashScopeTaskResponse
	if err := c.doJSON(ctx, http.MethodPost, c.BaseURL+"/services/audio/asr/transcription", bytes.NewReader(body), true, &response); err != nil {
		return "", fmt.Errorf("提交千问录音转写失败: %w", err)
	}
	if strings.TrimSpace(response.Output.TaskID) == "" {
		return "", dashScopeTaskError("千问录音转写未返回任务 ID", response)
	}
	return response.Output.TaskID, nil
}

func (c *DashScopeFileTransClient) query(ctx context.Context, taskID string) (resultURL string, usageSeconds int, done bool, err error) {
	var response dashScopeTaskResponse
	endpoint := c.BaseURL + "/tasks/" + url.PathEscape(taskID)
	if err := c.doJSON(ctx, http.MethodGet, endpoint, nil, false, &response); err != nil {
		return "", 0, false, fmt.Errorf("查询千问录音转写状态失败: %w", err)
	}
	switch strings.ToUpper(strings.TrimSpace(response.Output.TaskStatus)) {
	case "PENDING", "RUNNING":
		return "", response.Usage.Duration, false, nil
	case "SUCCEEDED":
		if len(response.Output.Results) == 0 {
			return "", 0, false, fmt.Errorf("千问录音转写成功但没有返回结果")
		}
		item := response.Output.Results[0]
		if strings.ToUpper(strings.TrimSpace(item.SubtaskStatus)) != "SUCCEEDED" || strings.TrimSpace(item.TranscriptionURL) == "" {
			message := strings.TrimSpace(item.Message)
			if message == "" {
				message = strings.TrimSpace(item.Code)
			}
			if message == "" {
				message = "子任务未成功"
			}
			return "", 0, false, fmt.Errorf("千问录音转写失败: %s", message)
		}
		return item.TranscriptionURL, response.Usage.Duration, true, nil
	case "FAILED", "CANCELED", "UNKNOWN":
		return "", 0, false, dashScopeTaskError("千问录音转写任务失败", response)
	default:
		return "", 0, false, fmt.Errorf("千问录音转写返回未知任务状态")
	}
}

func (c *DashScopeFileTransClient) downloadResult(ctx context.Context, resultURL string, usageSeconds int) (*TranscribeResult, error) {
	parsed, err := url.Parse(strings.TrimSpace(resultURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("千问录音转写结果地址无效")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, resultURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造千问录音转写结果请求失败: %w", err)
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载千问录音转写结果失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载千问录音转写结果失败，状态码 %d", resp.StatusCode)
	}
	var decoded dashScopeTranscriptionResult
	if err := decodeLimitedJSON(resp.Body, dashScopeResultLimit, &decoded); err != nil {
		return nil, fmt.Errorf("解析千问录音转写结果失败: %w", err)
	}
	result := &TranscribeResult{DurationMs: decoded.Properties.OriginalDurationMs}
	parts := make([]string, 0, len(decoded.Transcripts))
	for _, transcript := range decoded.Transcripts {
		if text := strings.TrimSpace(transcript.Text); text != "" {
			parts = append(parts, text)
		}
		if transcript.ContentDurationMs > result.DurationMs {
			result.DurationMs = transcript.ContentDurationMs
		}
		for _, sentence := range transcript.Sentences {
			utterance := AUCUtterance{Text: strings.TrimSpace(sentence.Text), StartTime: sentence.BeginTime, EndTime: sentence.EndTime, SpeakerID: sentence.SpeakerID}
			for _, word := range sentence.Words {
				utterance.Words = append(utterance.Words, AUCWord{Text: word.Text, StartTime: word.BeginTime, EndTime: word.EndTime})
			}
			result.Utterances = append(result.Utterances, utterance)
		}
	}
	result.Text = strings.Join(parts, "")
	if result.DurationMs <= 0 && usageSeconds > 0 {
		result.DurationMs = usageSeconds * 1000
	}
	if strings.TrimSpace(result.Text) == "" {
		return nil, fmt.Errorf("千问录音转写返回空文字")
	}
	return result, nil
}

func (c *DashScopeFileTransClient) doJSON(ctx context.Context, method, endpoint string, body io.Reader, async bool, target any) error {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	if async {
		req.Header.Set("X-DashScope-Async", "enable")
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("上游返回状态码 %d", resp.StatusCode)
	}
	return decodeLimitedJSON(resp.Body, dashScopeTaskResponseLimit, target)
}

func decodeLimitedJSON(reader io.Reader, limit int64, target any) error {
	content, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return err
	}
	if int64(len(content)) > limit {
		return fmt.Errorf("响应超过安全上限")
	}
	if err := json.Unmarshal(content, target); err != nil {
		return err
	}
	return nil
}

func dashScopeTaskError(prefix string, response dashScopeTaskResponse) error {
	message := strings.TrimSpace(response.Output.Message)
	if message == "" {
		message = strings.TrimSpace(response.Message)
	}
	if message == "" {
		message = strings.TrimSpace(response.Output.Code)
	}
	if message == "" {
		message = strings.TrimSpace(response.Code)
	}
	if message == "" {
		return fmt.Errorf("%s", prefix)
	}
	return fmt.Errorf("%s: %s", prefix, message)
}
