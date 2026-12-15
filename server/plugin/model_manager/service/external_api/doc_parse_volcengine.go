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
)

// VolcengineDocParseClient 火山引擎 AI 数据湖(LAS)「PDF 文档解析（豆包）」客户端。
//
// 鉴权是最简单的 `Authorization: Bearer <LAS API Key>`，不是火山 V4 签名，
// 也没有官方 Go SDK——文档给的就是裸 curl，用 net/http 直接写最省事。
//
// 协议：POST {base}/api/v1/submit 提交，POST {base}/api/v1/poll 轮询。
// 整篇 Markdown 在 poll 的 data.markdown 内联返回，无需二次下载。
type VolcengineDocParseClient struct {
	BaseURL   string
	APIKey    string
	ParseMode string // normal(0.02元/页) | detail(深度思考, 0.04元/页)
	Client    *http.Client
}

const (
	volcDocParseOperatorID      = "las_pdf_parse_doubao"
	volcDocParseOperatorVersion = "v1"
	volcDocParseDefaultBaseURL  = "https://operator.las.cn-beijing.volces.com"

	// 单次请求上限（火山限制：≤400 页 / ≤1GB）
	volcDocParseMaxPages = 400

	// 轮询节奏：文档没给建议间隔，取 3s 起步、最长 10 分钟
	volcDocParsePollInterval = 3 * time.Second
	volcDocParsePollTimeout  = 10 * time.Minute
)

// 火山 LAS 任务状态
const (
	volcTaskPending   = "PENDING"
	volcTaskRunning   = "RUNNING"
	volcTaskCompleted = "COMPLETED"
	volcTaskFailed    = "FAILED"
	volcTaskTimeout   = "TIMEOUT"
)

// NewVolcengineDocParseClient 构造客户端。
// ModelName 以 _detail 结尾时启用深度思考模式（单价翻倍，难文档效果更好）。
func NewVolcengineDocParseClient(cred DocParserCredential) *VolcengineDocParseClient {
	baseURL := strings.TrimRight(strings.TrimSpace(cred.BaseURL), "/")
	if baseURL == "" {
		baseURL = volcDocParseDefaultBaseURL
	}
	mode := "normal"
	if strings.HasSuffix(cred.ModelName, "_detail") {
		mode = "detail"
	}
	return &VolcengineDocParseClient{
		BaseURL:   baseURL,
		APIKey:    cred.APIKey,
		ParseMode: mode,
		Client:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *VolcengineDocParseClient) ProviderType() string { return ProviderTypeVolcengineDocParse }

// volcDocParseMetadata 提交/轮询响应共用的元数据段
type volcDocParseMetadata struct {
	TaskID       string `json:"task_id"`
	TaskStatus   string `json:"task_status"`
	BusinessCode string `json:"business_code"`
	ErrorMsg     string `json:"error_msg"`
}

type volcDocParseSubmitReq struct {
	OperatorID      string                  `json:"operator_id"`
	OperatorVersion string                  `json:"operator_version"`
	Data            volcDocParseSubmitParam `json:"data"`
}

type volcDocParseSubmitParam struct {
	URL        string `json:"url"`
	StartPage  int    `json:"start_page,omitempty"`
	NumPages   int    `json:"num_pages,omitempty"`
	ParseMode  string `json:"parse_mode,omitempty"`
	FullResult bool   `json:"full_result"`
}

type volcDocParseSubmitResp struct {
	Metadata volcDocParseMetadata `json:"metadata"`
}

type volcDocParsePollReq struct {
	OperatorID      string `json:"operator_id"`
	OperatorVersion string `json:"operator_version"`
	TaskID          string `json:"task_id"`
}

type volcDocParsePollResp struct {
	Metadata volcDocParseMetadata `json:"metadata"`
	Data     struct {
		Markdown      string `json:"markdown"`
		NumPages      int    `json:"num_pages"`
		BillablePages int    `json:"billable_pages"`
		Error         string `json:"error"`
	} `json:"data"`
}

// Parse 提交解析任务并轮询到终态
func (c *VolcengineDocParseClient) Parse(ctx context.Context, fileURL string) (*DocParseResult, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return nil, fmt.Errorf("火山文档解析未配置 API Key")
	}

	taskID, err := c.submit(ctx, fileURL)
	if err != nil {
		return nil, err
	}
	return c.poll(ctx, taskID)
}

func (c *VolcengineDocParseClient) submit(ctx context.Context, fileURL string) (string, error) {
	body := volcDocParseSubmitReq{
		OperatorID:      volcDocParseOperatorID,
		OperatorVersion: volcDocParseOperatorVersion,
		Data: volcDocParseSubmitParam{
			URL:        fileURL,
			StartPage:  1,
			NumPages:   volcDocParseMaxPages,
			ParseMode:  c.ParseMode,
			FullResult: true, // 需要内联 Markdown
		},
	}

	var resp volcDocParseSubmitResp
	if err := c.do(ctx, "/api/v1/submit", body, &resp); err != nil {
		return "", err
	}
	if resp.Metadata.TaskStatus == volcTaskFailed {
		return "", fmt.Errorf("火山文档解析提交失败: %s (code=%s)", resp.Metadata.ErrorMsg, resp.Metadata.BusinessCode)
	}
	if resp.Metadata.TaskID == "" {
		return "", fmt.Errorf("火山文档解析未返回 task_id")
	}
	return resp.Metadata.TaskID, nil
}

func (c *VolcengineDocParseClient) poll(ctx context.Context, taskID string) (*DocParseResult, error) {
	deadline := time.Now().Add(volcDocParsePollTimeout)
	ticker := time.NewTicker(volcDocParsePollInterval)
	defer ticker.Stop()

	req := volcDocParsePollReq{
		OperatorID:      volcDocParseOperatorID,
		OperatorVersion: volcDocParseOperatorVersion,
		TaskID:          taskID,
	}

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}

		var resp volcDocParsePollResp
		if err := c.do(ctx, "/api/v1/poll", req, &resp); err != nil {
			return nil, err
		}

		switch resp.Metadata.TaskStatus {
		case volcTaskCompleted:
			if strings.TrimSpace(resp.Data.Markdown) == "" {
				return nil, fmt.Errorf("火山文档解析返回空内容")
			}
			billable := resp.Data.BillablePages
			if billable <= 0 {
				billable = resp.Data.NumPages
			}
			return &DocParseResult{
				Markdown:      resp.Data.Markdown,
				NumPages:      resp.Data.NumPages,
				BillablePages: billable,
			}, nil

		case volcTaskFailed, volcTaskTimeout:
			detail := resp.Data.Error
			if detail == "" {
				detail = resp.Metadata.ErrorMsg
			}
			return nil, fmt.Errorf("火山文档解析失败(%s): %s", resp.Metadata.TaskStatus, detail)

		case volcTaskPending, volcTaskRunning:
			// 继续等

		default:
			// 未知状态：记录原始值，不当成成功
			return nil, fmt.Errorf("火山文档解析返回未知状态: %q", resp.Metadata.TaskStatus)
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("火山文档解析轮询超时(%s)，task_id=%s", volcDocParsePollTimeout, taskID)
		}
	}
}

// do 发一次带 Bearer 的 JSON POST 并解码响应
func (c *VolcengineDocParseClient) do(ctx context.Context, path string, in, out any) error {
	payload, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("构造请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.Client.Do(req)
	if err != nil {
		return fmt.Errorf("请求火山文档解析失败: %v", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		// 火山错误响应的信封结构文档未明确，原样带上便于首次联调定位
		return fmt.Errorf("火山文档解析 HTTP %d: %s", resp.StatusCode, string(raw))
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("解析响应失败: %v, 原始响应: %s", err, string(raw))
	}
	return nil
}
