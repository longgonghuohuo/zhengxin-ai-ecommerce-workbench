package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	ledongpdf "github.com/ledongthuc/pdf"
)

const (
	maxLocalResumeTextBytes = 500_000
	maxLocalResumeXMLBytes  = 10_000_000
	maxLocalResumeDOCXParts = 32
)

func parseResumeLocally(ctx context.Context, fileURL string) (resumeParseResult, error) {
	data, name, contentType, err := downloadResumeForLocalParse(ctx, fileURL)
	if err != nil {
		return resumeParseResult{}, err
	}
	text, parserName, err := parseLocalResumeDocument(data, name, contentType)
	if err != nil {
		return resumeParseResult{}, err
	}
	return resumeParseResult{Markdown: text, ProviderType: "local_document_parser", ModelName: parserName}, nil
}

func downloadResumeForLocalParse(ctx context.Context, rawURL string) ([]byte, string, string, error) {
	publicBaseURL, err := ConfiguredRecruitmentPublicBaseURL()
	if err != nil {
		return nil, "", "", err
	}
	parsed, err := validateLocalResumeURL(rawURL, publicBaseURL)
	if err != nil {
		return nil, "", "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, "", "", fmt.Errorf("创建本地简历解析请求失败: %w", err)
	}
	client := &http.Client{
		Timeout: 90 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, "", "", fmt.Errorf("读取待解析简历失败: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		if closeErr := response.Body.Close(); closeErr != nil {
			return nil, "", "", errors.Join(
				fmt.Errorf("读取待解析简历失败: HTTP %d", response.StatusCode),
				fmt.Errorf("关闭待解析简历响应失败: %w", closeErr),
			)
		}
		return nil, "", "", fmt.Errorf("读取待解析简历失败: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResumeFileSize+1))
	closeErr := response.Body.Close()
	if err != nil {
		return nil, "", "", errors.Join(
			fmt.Errorf("读取待解析简历失败: %w", err),
			wrapLocalResumeCloseError(closeErr),
		)
	}
	if closeErr != nil {
		return nil, "", "", fmt.Errorf("关闭待解析简历响应失败: %w", closeErr)
	}
	if int64(len(data)) > maxResumeFileSize {
		return nil, "", "", fmt.Errorf("待解析简历超过 100MB")
	}
	name := "resume"
	if disposition := strings.TrimSpace(response.Header.Get("Content-Disposition")); disposition != "" {
		_, params, parseErr := mime.ParseMediaType(disposition)
		if parseErr != nil {
			return nil, "", "", fmt.Errorf("读取待解析简历文件名失败: %w", parseErr)
		}
		if candidate := strings.TrimSpace(filepath.Base(params["filename"])); candidate != "" && candidate != "." {
			name = candidate
		}
	}
	contentType := ""
	if header := strings.TrimSpace(response.Header.Get("Content-Type")); header != "" {
		contentType, _, err = mime.ParseMediaType(header)
		if err != nil {
			return nil, "", "", fmt.Errorf("读取待解析简历类型失败: %w", err)
		}
	}
	return data, name, strings.ToLower(strings.TrimSpace(contentType)), nil
}

func wrapLocalResumeCloseError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("关闭待解析简历响应失败: %w", err)
}

func validateLocalResumeURL(rawURL, publicBaseURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	base, baseErr := url.Parse(strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"))
	if err != nil || baseErr != nil || parsed.Scheme != "https" || base.Scheme != "https" ||
		parsed.Host == "" || !strings.EqualFold(parsed.Host, base.Host) || parsed.User != nil || parsed.Fragment != "" {
		return nil, fmt.Errorf("本地简历解析地址无效")
	}
	expectedPath := strings.TrimRight(base.Path, "/") + "/recruitment/public/resume-intake"
	query, queryErr := url.ParseQuery(parsed.RawQuery)
	if queryErr != nil {
		return nil, fmt.Errorf("本地简历解析地址无效: %w", queryErr)
	}
	if parsed.Path != expectedPath || len(query) != 1 || strings.TrimSpace(query.Get("token")) == "" {
		return nil, fmt.Errorf("本地简历解析地址不属于招聘私有材料入口")
	}
	return parsed, nil
}

func parseLocalResumeDocument(data []byte, name, contentType string) (string, string, error) {
	if len(data) == 0 {
		return "", "", fmt.Errorf("简历文件为空")
	}
	text := ""
	parserName := ""
	extension := strings.ToLower(filepath.Ext(name))
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")) || contentType == "application/pdf" || extension == ".pdf":
		var err error
		text, err = extractPDFText(data)
		if err != nil {
			return "", "", err
		}
		parserName = "local-pdf-text"
	case extension == ".docx" || strings.Contains(contentType, "officedocument.wordprocessingml") || bytes.HasPrefix(data, []byte("PK")):
		var err error
		text, err = extractDOCXText(data)
		if err != nil {
			return "", "", err
		}
		parserName = "local-docx-text"
	case extension == ".doc" || contentType == "application/msword":
		return "", "", fmt.Errorf("旧版 DOC 暂无法在本地解析，请另存为 PDF 或 DOCX 后重试")
	default:
		return "", "", fmt.Errorf("本地简历解析只支持 PDF 和 DOCX")
	}
	text = normalizeLocalResumeText(text)
	if text == "" {
		return "", "", fmt.Errorf("简历未提取到可读文字；如为扫描件，请上传可选中文字的 PDF 或 DOCX")
	}
	if len([]byte(text)) > maxLocalResumeTextBytes {
		return "", "", fmt.Errorf("简历提取文字过长，请上传简化版本")
	}
	return text, parserName, nil
}

func extractPDFText(data []byte) (text string, resultErr error) {
	temporary, err := os.CreateTemp("", "nuwa-recruitment-resume-*.pdf")
	if err != nil {
		return "", fmt.Errorf("创建 PDF 解析临时文件失败: %w", err)
	}
	name := temporary.Name()
	defer func() {
		if cleanupErr := os.Remove(name); cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) {
			resultErr = errors.Join(resultErr, fmt.Errorf("清理 PDF 解析临时文件失败: %w", cleanupErr))
		}
	}()
	if _, err := temporary.Write(data); err != nil {
		writeErr := fmt.Errorf("写入 PDF 解析临时文件失败: %w", err)
		if closeErr := temporary.Close(); closeErr != nil {
			return "", errors.Join(writeErr, fmt.Errorf("关闭 PDF 解析临时文件失败: %w", closeErr))
		}
		return "", writeErr
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("关闭 PDF 解析临时文件失败: %w", err)
	}
	file, reader, err := ledongpdf.Open(name)
	if err != nil {
		return "", fmt.Errorf("解析 PDF 失败: %w", err)
	}
	plain, err := reader.GetPlainText()
	if err != nil {
		plainErr := fmt.Errorf("提取 PDF 文字失败: %w", err)
		if closeErr := file.Close(); closeErr != nil {
			return "", errors.Join(plainErr, fmt.Errorf("关闭 PDF 解析文件失败: %w", closeErr))
		}
		return "", plainErr
	}
	content, err := io.ReadAll(io.LimitReader(plain, maxLocalResumeTextBytes+1))
	closeErr := file.Close()
	if err != nil {
		return "", errors.Join(
			fmt.Errorf("读取 PDF 文字失败: %w", err),
			wrapLocalPDFCloseError(closeErr),
		)
	}
	if closeErr != nil {
		return "", fmt.Errorf("关闭 PDF 解析文件失败: %w", closeErr)
	}
	return string(content), nil
}

func wrapLocalPDFCloseError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("关闭 PDF 解析文件失败: %w", err)
}

func extractDOCXText(data []byte) (string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("解析 DOCX 失败: %w", err)
	}
	parts := make([]string, 0, 4)
	totalTextBytes := 0
	parsedParts := 0
	for _, item := range archive.File {
		if item.Name != "word/document.xml" &&
			!strings.HasPrefix(item.Name, "word/header") && !strings.HasPrefix(item.Name, "word/footer") {
			continue
		}
		parsedParts++
		if parsedParts > maxLocalResumeDOCXParts || item.UncompressedSize64 > maxLocalResumeXMLBytes {
			return "", fmt.Errorf("DOCX 正文结构过大，请上传简化版本")
		}
		content, err := readDOCXPart(item)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(content) != "" {
			totalTextBytes += len([]byte(content))
			if totalTextBytes > maxLocalResumeTextBytes {
				return "", fmt.Errorf("简历提取文字过长，请上传简化版本")
			}
			parts = append(parts, content)
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	return strings.Join(parts, "\n"), nil
}

func readDOCXPart(item *zip.File) (string, error) {
	reader, err := item.Open()
	if err != nil {
		return "", fmt.Errorf("读取 DOCX 正文失败: %w", err)
	}
	rawXML, err := io.ReadAll(io.LimitReader(reader, maxLocalResumeXMLBytes+1))
	closeErr := reader.Close()
	if err != nil {
		return "", errors.Join(
			fmt.Errorf("读取 DOCX 正文失败: %w", err),
			wrapLocalDOCXCloseError(closeErr),
		)
	}
	if closeErr != nil {
		return "", fmt.Errorf("关闭 DOCX 正文失败: %w", closeErr)
	}
	if len(rawXML) > maxLocalResumeXMLBytes {
		return "", fmt.Errorf("DOCX 正文结构过大，请上传简化版本")
	}
	decoder := xml.NewDecoder(bytes.NewReader(rawXML))
	var result strings.Builder
	inText := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("解码 DOCX 正文失败: %w", err)
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "t":
				inText = true
			case "tab":
				result.WriteByte('\t')
			case "br":
				result.WriteByte('\n')
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "t":
				inText = false
			case "p", "tr":
				result.WriteByte('\n')
			case "tc":
				result.WriteByte('\t')
			}
		case xml.CharData:
			if inText {
				result.Write([]byte(value))
			}
		}
	}
	return result.String(), nil
}

func wrapLocalDOCXCloseError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("关闭 DOCX 正文失败: %w", err)
}

func normalizeLocalResumeText(value string) string {
	value = strings.ReplaceAll(value, "\x00", "")
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	lines := strings.Split(value, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}
