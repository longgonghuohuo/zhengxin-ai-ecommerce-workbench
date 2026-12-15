package utils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/nguyenthenguyen/docx"
	"github.com/xuri/excelize/v2"

	mmsvc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// downloadFile 下载文件内容，并强制执行网络与体积上限。
func downloadFile(ctx context.Context, url string) ([]byte, error) {
	resp, err := OpenRemoteFile(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("下载文件失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载文件失败，状态码: %d", resp.StatusCode)
	}

	cfg := ProcessorConfigInstance()
	maxBytes := cfg.MaxFileSizeBytes()

	// Content-Length 可信时提前拒绝，省掉整包下载
	if resp.ContentLength > 0 {
		if err := cfg.ValidateFile(url, resp.ContentLength); err != nil {
			return nil, err
		}
	}

	// Content-Length 可能缺失（chunked）或不可信，用 LimitReader 兜底：
	// 多读 1 字节，读满即判定超限
	fileContent, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("读取文件内容失败: %v", err)
	}
	if int64(len(fileContent)) > maxBytes {
		return nil, fmt.Errorf("文件大小超过限制 %d MB", cfg.OCRThresholds.MaxFileSizeMB)
	}

	return fileContent, nil
}

// File2Textin 调用「模型管理 → 默认文档解析服务」把文件转成 Markdown。
//
// 函数名沿用历史（原先只有 TextIn 一家硬编码），实际走哪家由后台配置决定：
// 火山 LAS(默认) / 阿里云文档智能 / TextIn，凭证与单价都在模型管理里维护。
// 返回的 total 是「计费页数」——火山会把超长页切段、每段算一页，
// 用它计费才与账单一致。
func File2Textin(url string) (md string, total int, err error) {
	outcome, err := mmsvc.Service.DocParseService.Parse(context.Background(), url)
	if err != nil {
		return "", 0, err
	}
	return outcome.Markdown, outcome.BillablePages, nil
}

// nativeParser 原生解析器签名
type nativeParser struct {
	name  string
	parse func(context.Context, string) (string, int, error)
}

// nativeParsers 按扩展名注册的原生解析器；未命中的格式（.pdf/.doc/.xls/.ppt/图片等）直接走 OCR。
// 解析失败时统一降级到 OCR，不再依赖 switch fallthrough（fallthrough 是无条件的，
// 会串到下一个 case 的解析器上，比如把 .txt 当 .docx(zip) 解，导致真正的 OCR 兜底永远不触发）。
var nativeParsers = map[string]nativeParser{
	".txt":      {"纯文本", processPlainText},
	".md":       {"纯文本", processPlainText},
	".markdown": {"纯文本", processPlainText},
	".html":     {"HTML", processHTML},
	".htm":      {"HTML", processHTML},
	".csv":      {"CSV", processCSV},
	".docx":     {"Word文档", processWordDocument},
	".xlsx":     {"Excel文档", processExcelDocument},
}

func File2Markdown(ctx context.Context, fileUrl string) (md string, total int, err error) {
	fileExt, err := RemoteFileExtension(fileUrl)
	if err != nil {
		return "", 0, err
	}
	if fileExt == "" {
		return "", 0, fmt.Errorf("无法确定文件类型")
	}

	// 扩展名白名单：不支持的类型直接拒绝，不下载、不发 OCR
	if err := ProcessorConfigInstance().ValidateFileType(fileExt); err != nil {
		return "", 0, err
	}

	fmt.Printf("开始处理文件，类型: %s\n", fileExt)

	if p, ok := nativeParsers[fileExt]; ok {
		md, total, err = p.parse(ctx, fileUrl)
		if err == nil {
			fmt.Printf("%s原生处理成功\n", p.name)
		} else {
			fmt.Printf("%s原生处理失败，降级到OCR: %v\n", p.name, err)
			md, total, err = File2Textin(fileUrl)
			if err != nil {
				return "", 0, fmt.Errorf("OCR降级处理失败: %v", err)
			}
		}
	} else {
		// 其他格式（.doc, .xls, .pdf等）直接用OCR
		fmt.Printf("使用OCR处理文件类型: %s\n", fileExt)
		md, total, err = File2Textin(fileUrl)
		if err != nil {
			return "", 0, fmt.Errorf("OCR处理失败: %v", err)
		}
	}

	// 清理和标准化内容
	md = cleanAndStandardizeContent(md)

	// 验证内容
	if len(strings.TrimSpace(md)) == 0 {
		return "", 0, fmt.Errorf("提取的内容为空")
	}

	fmt.Printf("成功提取内容，长度: %d 字符\n", len(md))
	return md, total, nil
}

// processPlainText 处理纯文本文件
func processPlainText(ctx context.Context, fileUrl string) (string, int, error) {
	fileContent, err := downloadFile(ctx, fileUrl)
	if err != nil {
		return "", 0, err
	}

	content := string(fileContent)
	content = strings.TrimSpace(content)

	if len(content) == 0 {
		return "", 0, fmt.Errorf("文本文件内容为空")
	}

	return content, 1, nil
}

// processHTML 处理HTML文件
func processHTML(ctx context.Context, fileUrl string) (string, int, error) {
	fileContent, err := downloadFile(ctx, fileUrl)
	if err != nil {
		return "", 0, err
	}

	content := string(fileContent)

	// 去除HTML标签
	re := regexp.MustCompile(`<[^>]*>`)
	content = re.ReplaceAllString(content, "")

	// 处理HTML实体
	content = strings.ReplaceAll(content, "&nbsp;", " ")
	content = strings.ReplaceAll(content, "&lt;", "<")
	content = strings.ReplaceAll(content, "&gt;", ">")
	content = strings.ReplaceAll(content, "&amp;", "&")
	content = strings.ReplaceAll(content, "&quot;", "\"")

	content = strings.TrimSpace(content)
	if len(content) == 0 {
		return "", 0, fmt.Errorf("HTML文件内容为空")
	}

	return content, 1, nil
}

// processCSV 处理CSV文件
func processCSV(ctx context.Context, fileUrl string) (string, int, error) {
	fileContent, err := downloadFile(ctx, fileUrl)
	if err != nil {
		return "", 0, err
	}

	content := string(fileContent)
	lines := strings.Split(content, "\n")
	var formattedLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 简单的CSV解析
		fields := strings.Split(line, ",")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
			fields[i] = strings.Trim(fields[i], "\"")
		}

		formattedLine := "| " + strings.Join(fields, " | ") + " |"
		formattedLines = append(formattedLines, formattedLine)
	}

	if len(formattedLines) == 0 {
		return "", 0, fmt.Errorf("CSV文件内容为空")
	}

	return strings.Join(formattedLines, "\n"), len(formattedLines), nil
}

// processWordDocument 处理Word文档
func processWordDocument(ctx context.Context, fileUrl string) (string, int, error) {
	// 下载文件
	fileContent, err := downloadFile(ctx, fileUrl)
	if err != nil {
		return "", 0, err
	}

	// 创建临时文件
	tmpFile, err := createTempFile(fileContent, ".docx")
	if err != nil {
		return "", 0, err
	}
	defer cleanupTempFile(tmpFile)

	// 使用docx库解析
	doc, err := docx.ReadDocxFile(tmpFile)
	if err != nil {
		return "", 0, fmt.Errorf("打开Word文档失败: %v", err)
	}
	defer doc.Close()

	docx := doc.Editable()

	var content strings.Builder

	// 提取段落内容
	paragraphs := docx.GetContent()
	content.WriteString(paragraphs)

	result := strings.TrimSpace(content.String())
	if len(result) == 0 {
		return "", 0, fmt.Errorf("Word文档内容为空")
	}

	// 清理一些Word特有的格式
	result = strings.ReplaceAll(result, "\r\n", "\n")
	result = strings.ReplaceAll(result, "\r", "\n")

	return result, 1, nil
}

// processExcelDocument 处理Excel文档
func processExcelDocument(ctx context.Context, fileUrl string) (string, int, error) {
	// 下载文件
	fileContent, err := downloadFile(ctx, fileUrl)
	if err != nil {
		return "", 0, err
	}

	// 创建临时文件
	tmpFile, err := createTempFile(fileContent, ".xlsx")
	if err != nil {
		return "", 0, err
	}
	defer cleanupTempFile(tmpFile)

	// 使用excelize库解析
	f, err := excelize.OpenFile(tmpFile)
	if err != nil {
		return "", 0, fmt.Errorf("打开Excel文档失败: %v", err)
	}
	defer f.Close()

	var content strings.Builder
	sheetCount := 0

	// 获取所有工作表
	sheets := f.GetSheetList()
	for _, sheetName := range sheets {
		sheetCount++
		content.WriteString(fmt.Sprintf("## 工作表: %s\n\n", sheetName))

		// 获取所有行
		rows, err := f.GetRows(sheetName)
		if err != nil {
			continue
		}

		// 处理每一行
		for _, row := range rows {
			if len(row) == 0 {
				continue
			}

			// 检查是否有非空数据
			hasData := false
			var rowData []string

			for _, cell := range row {
				cellValue := strings.TrimSpace(cell)
				if cellValue != "" {
					hasData = true
				}
				rowData = append(rowData, cellValue)
			}

			if hasData {
				content.WriteString("| " + strings.Join(rowData, " | ") + " |\n")
			}
		}
		content.WriteString("\n")
	}

	result := strings.TrimSpace(content.String())
	if len(result) == 0 {
		return "", 0, fmt.Errorf("Excel文档内容为空")
	}

	return result, sheetCount, nil
}

// 工具函数
func createTempFile(content []byte, suffix string) (string, error) {
	// 用 os.CreateTemp 保证并发唯一：文档处理有 5 个 worker 并行，
	// 若按内容长度命名，两个同样大小的文件会互相覆盖、且一方的 defer 会删掉另一方的临时文件。
	f, err := os.CreateTemp("", "doc_process_*"+suffix)
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer f.Close()

	if _, err := f.Write(content); err != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("写入临时文件失败: %v", err)
	}

	return f.Name(), nil
}

func cleanupTempFile(filepath string) {
	if filepath != "" {
		os.Remove(filepath)
	}
}

// cleanAndStandardizeContent 清理和标准化内容
func cleanAndStandardizeContent(content string) string {
	// Remove HTML tags
	re := regexp.MustCompile("<[^>]*>")
	content = re.ReplaceAllString(content, "")

	// 标准化标题标记
	content = strings.ReplaceAll(content, "＃", "#")

	// 清理多余的空行
	lines := strings.Split(content, "\n")
	var cleanedLines []string
	var prevEmpty bool

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if !prevEmpty {
				cleanedLines = append(cleanedLines, "")
				prevEmpty = true
			}
		} else {
			cleanedLines = append(cleanedLines, line)
			prevEmpty = false
		}
	}

	return strings.Join(cleanedLines, "\n")
}
