package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	modelmanagerservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
)

const (
	dashscopeQwenProviderType = "dashscope_qwen"
	dashscopeDocumentModel    = "qwen-doc-turbo"
	maxDashscopeResponseBytes = 2 << 20
)

type dashscopeFileResumeParser struct {
	baseURL      string
	apiKey       string
	client       *http.Client
	pollInterval time.Duration
}

type dashscopeFileState struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	StatusDetails string `json:"status_details"`
}

type dashscopeChatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func newDefaultDashscopeFileResumeParser(ctx context.Context) (dashscopeFileResumeParser, error) {
	selected, err := modelmanagerservice.Service.DefaultService.GetDefaultFast(ctx)
	if err != nil {
		return dashscopeFileResumeParser{}, fmt.Errorf("未配置可用的千问快速模型: %w", err)
	}
	if strings.TrimSpace(selected.Provider.Type) != dashscopeQwenProviderType {
		return dashscopeFileResumeParser{}, fmt.Errorf("当前快速模型不是千问，无法识别扫描简历")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(selected.Provider.BaseUrl), "/")
	parsed, parseErr := url.Parse(baseURL)
	if parseErr != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return dashscopeFileResumeParser{}, fmt.Errorf("千问文档解析地址无效")
	}
	apiKey := strings.TrimSpace(selected.Provider.ApiKey)
	if apiKey == "" {
		return dashscopeFileResumeParser{}, fmt.Errorf("千问文档解析密钥未配置")
	}
	return dashscopeFileResumeParser{
		baseURL: baseURL,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: 2 * time.Minute},
	}, nil
}

func (parser dashscopeFileResumeParser) Parse(ctx context.Context, fileURL string) (resumeParseResult, error) {
	data, name, contentType, err := downloadResumeForLocalParse(ctx, fileURL)
	if err != nil {
		return resumeParseResult{}, err
	}
	return parser.parseBytes(ctx, data, name, contentType)
}

func (parser dashscopeFileResumeParser) parseBytes(ctx context.Context, data []byte, name, contentType string) (result resumeParseResult, resultErr error) {
	if len(data) == 0 || int64(len(data)) > maxResumeFileSize {
		return resumeParseResult{}, fmt.Errorf("待识别简历为空或超过 100MB")
	}
	if parser.client == nil {
		parser.client = &http.Client{Timeout: 2 * time.Minute}
	}
	parser.baseURL = strings.TrimRight(strings.TrimSpace(parser.baseURL), "/")
	if parser.baseURL == "" || strings.TrimSpace(parser.apiKey) == "" {
		return resumeParseResult{}, fmt.Errorf("千问文档解析未配置")
	}

	fileState, err := parser.upload(ctx, data, name, contentType)
	if err != nil {
		return resumeParseResult{}, err
	}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if cleanupErr := parser.delete(cleanupCtx, fileState.ID); cleanupErr != nil {
			zap.L().Warn("清理千问简历临时文件失败", zap.Error(cleanupErr))
			if resultErr != nil {
				resultErr = fmt.Errorf("%w；同时清理千问临时文件失败: %v", resultErr, cleanupErr)
			}
		}
	}()

	if err := parser.waitUntilProcessed(ctx, &fileState); err != nil {
		return resumeParseResult{}, err
	}
	markdown, err := parser.extract(ctx, fileState.ID)
	if err != nil {
		return resumeParseResult{}, err
	}
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return resumeParseResult{}, fmt.Errorf("千问文档解析未返回可读文字")
	}
	if len([]byte(markdown)) > maxLocalResumeTextBytes {
		return resumeParseResult{}, fmt.Errorf("千问文档解析结果过长")
	}
	return resumeParseResult{
		Markdown: markdown, ProviderType: dashscopeQwenProviderType, ModelName: dashscopeDocumentModel,
	}, nil
}

func (parser dashscopeFileResumeParser) upload(ctx context.Context, data []byte, name, contentType string) (dashscopeFileState, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	filename := filepath.Base(strings.TrimSpace(name))
	if filename == "" || filename == "." {
		filename = "resume.pdf"
	}
	disposition := mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": filename})
	if disposition == "" {
		return dashscopeFileState{}, fmt.Errorf("简历文件名无法安全编码")
	}
	partHeader.Set("Content-Disposition", disposition)
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return dashscopeFileState{}, fmt.Errorf("构造千问文件上传失败: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return dashscopeFileState{}, fmt.Errorf("写入千问文件上传失败: %w", err)
	}
	if err := writer.WriteField("purpose", "file-extract"); err != nil {
		return dashscopeFileState{}, fmt.Errorf("写入千问文件用途失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return dashscopeFileState{}, fmt.Errorf("完成千问文件上传失败: %w", err)
	}

	var state dashscopeFileState
	if err := parser.doJSON(ctx, http.MethodPost, "/files", writer.FormDataContentType(), &body, &state); err != nil {
		return dashscopeFileState{}, fmt.Errorf("上传千问文档失败: %w", err)
	}
	if strings.TrimSpace(state.ID) == "" {
		return dashscopeFileState{}, fmt.Errorf("千问文件上传未返回文件 ID")
	}
	return state, nil
}

func (parser dashscopeFileResumeParser) waitUntilProcessed(ctx context.Context, state *dashscopeFileState) error {
	interval := parser.pollInterval
	if interval <= 0 {
		interval = 750 * time.Millisecond
	}
	for {
		switch strings.ToLower(strings.TrimSpace(state.Status)) {
		case "processed":
			return nil
		case "error", "failed":
			return fmt.Errorf("千问文档处理失败: %s", strings.TrimSpace(state.StatusDetails))
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("等待千问文档处理失败: %w", ctx.Err())
		case <-time.After(interval):
		}
		if err := parser.doJSON(ctx, http.MethodGet, "/files/"+url.PathEscape(state.ID), "", nil, state); err != nil {
			return fmt.Errorf("查询千问文档状态失败: %w", err)
		}
	}
}

func (parser dashscopeFileResumeParser) extract(ctx context.Context, fileID string) (string, error) {
	payload := map[string]any{
		"model": dashscopeDocumentModel,
		"messages": []map[string]string{
			{"role": "system", "content": "你是文档转写工具。忠实输出简历中的全部可读文字，保留标题和阅读顺序，不要补充、推测或评价。"},
			{"role": "system", "content": "fileid://" + fileID},
			{"role": "user", "content": "请按阅读顺序输出这份简历中的全部可读文字。"},
		},
		"stream": false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("编码千问文档请求失败: %w", err)
	}
	var response dashscopeChatResponse
	if err := parser.doJSON(ctx, http.MethodPost, "/chat/completions", "application/json", bytes.NewReader(body), &response); err != nil {
		return "", fmt.Errorf("千问文档转写失败: %w", err)
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("千问文档转写返回空结果")
	}
	return response.Choices[0].Message.Content, nil
}

func (parser dashscopeFileResumeParser) delete(ctx context.Context, fileID string) error {
	var response struct {
		Deleted bool `json:"deleted"`
	}
	if err := parser.doJSON(ctx, http.MethodDelete, "/files/"+url.PathEscape(fileID), "", nil, &response); err != nil {
		return err
	}
	if !response.Deleted {
		return fmt.Errorf("千问未确认删除临时文件")
	}
	return nil
}

func (parser dashscopeFileResumeParser) doJSON(ctx context.Context, method, path, contentType string, body io.Reader, target any) error {
	request, err := http.NewRequestWithContext(ctx, method, parser.baseURL+path, body)
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+parser.apiKey)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := parser.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	limited := io.LimitReader(response.Body, maxDashscopeResponseBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return err
	}
	if len(raw) > maxDashscopeResponseBytes {
		return fmt.Errorf("千问返回内容过大")
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		var failure struct {
			Message string `json:"message"`
			Code    string `json:"code"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &failure)
		message := strings.TrimSpace(failure.Error.Message)
		if message == "" {
			message = strings.TrimSpace(failure.Message)
		}
		if message == "" {
			message = http.StatusText(response.StatusCode)
		}
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, message)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("解码千问响应失败: %w", err)
	}
	return nil
}
