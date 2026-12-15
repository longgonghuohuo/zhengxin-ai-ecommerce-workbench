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

	"github.com/google/go-querystring/query"
)

// TextinDocParseClient TextIn(合合信息)「pdf_to_markdown」客户端。
//
// 鉴权：x-ti-app-id / x-ti-secret-code 双 header。
// 与另外两家不同，它是单次同步 POST——直接把文件字节 POST 上去，同一响应里拿 Markdown。
//
// 逻辑原先散在 knowledge/utils/file2markdown.go 里，迁到这里统一由模型管理配置凭证。
type TextinDocParseClient struct {
	BaseURL   string
	AppID     string
	AppSecret string
	Client    *http.Client
}

const textinDefaultBaseURL = "https://api.textin.com"

// NewTextinDocParseClient 构造客户端。APIKey=AppID，APISecret=AppSecret。
func NewTextinDocParseClient(cred DocParserCredential) *TextinDocParseClient {
	baseURL := strings.TrimRight(strings.TrimSpace(cred.BaseURL), "/")
	if baseURL == "" {
		baseURL = textinDefaultBaseURL
	}
	return &TextinDocParseClient{
		BaseURL:   baseURL,
		AppID:     cred.APIKey,
		AppSecret: cred.APISecret,
		// 同步接口，大文件 OCR 耗时长，超时给足
		Client: &http.Client{Timeout: 10 * time.Minute},
	}
}

func (c *TextinDocParseClient) ProviderType() string { return ProviderTypeTextin }

// textinOptions pdf_to_markdown 查询参数
type textinOptions struct {
	PdfPwd            string `url:"pdf_pwd,omitempty"`
	Dpi               int    `url:"dpi,omitempty"`
	PageStart         int    `url:"page_start"`
	PageCount         int    `url:"page_count"`
	ApplyDocumentTree int    `url:"apply_document_tree,omitempty"`
	MarkdownDetails   int    `url:"markdown_details,omitempty"`
	TableFlavor       string `url:"table_flavor,omitempty"`
	GetImage          string `url:"get_image,omitempty"`
	ParseMode         string `url:"parse_mode,omitempty"`
	PageDetails       int    `url:"page_details,omitempty"`
}

type textinResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  struct {
		Markdown string `json:"markdown"`
		Total    int    `json:"total_page_number"`
	} `json:"result"`
}

// Parse 下载文件后同步 POST 给 TextIn
func (c *TextinDocParseClient) Parse(ctx context.Context, fileURL string) (*DocParseResult, error) {
	if strings.TrimSpace(c.AppID) == "" || strings.TrimSpace(c.AppSecret) == "" {
		return nil, fmt.Errorf("TextIn 未配置 AppID/AppSecret")
	}

	fileContent, err := downloadForParse(ctx, fileURL)
	if err != nil {
		return nil, err
	}

	opts := textinOptions{
		PageCount:         1000,
		PageStart:         0,
		TableFlavor:       "markdown",
		ParseMode:         "scan",
		MarkdownDetails:   1,
		ApplyDocumentTree: 1,
		PageDetails:       0,
		Dpi:               144,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.BaseURL+"/ai/service/v1/pdf_to_markdown", bytes.NewReader(fileContent))
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %v", err)
	}
	req.Header.Set("x-ti-app-id", c.AppID)
	req.Header.Set("x-ti-secret-code", c.AppSecret)
	req.Header.Set("Content-Type", "text/plain")
	q, _ := query.Values(opts)
	req.URL.RawQuery = q.Encode()

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("TextIn 请求失败: %v", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TextIn HTTP %d: %s", resp.StatusCode, string(raw))
	}

	var data textinResponse
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}
	// TextIn 成功码可能是 0 或 200
	if data.Code != 0 && data.Code != 200 {
		return nil, fmt.Errorf("TextIn 处理失败，错误码: %d, 错误信息: %s", data.Code, data.Message)
	}
	if strings.TrimSpace(data.Result.Markdown) == "" {
		return nil, fmt.Errorf("TextIn 未提取到任何内容")
	}

	return &DocParseResult{
		Markdown:      data.Result.Markdown,
		NumPages:      data.Result.Total,
		BillablePages: data.Result.Total,
	}, nil
}
