package service

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func makeResumeDOCX(t *testing.T, documentXML string) []byte {
	t.Helper()
	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	part, err := archive.Create("word/document.xml")
	if err != nil {
		t.Fatalf("创建 DOCX 测试正文失败: %v", err)
	}
	if _, err := part.Write([]byte(documentXML)); err != nil {
		t.Fatalf("写入 DOCX 测试正文失败: %v", err)
	}
	if err := archive.Close(); err != nil {
		t.Fatalf("关闭 DOCX 测试文件失败: %v", err)
	}
	return output.Bytes()
}

func makeResumePDF() []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	stream := "BT /F1 12 Tf 72 720 Td (Gu Chen - FDE engineer) Tj ET"
	objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))

	var output bytes.Buffer
	output.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for index, object := range objects {
		offsets[index+1] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	xrefOffset := output.Len()
	fmt.Fprintf(&output, "xref\n0 %d\n", len(objects)+1)
	output.WriteString("0000000000 65535 f \n")
	for index := 1; index < len(offsets); index++ {
		fmt.Fprintf(&output, "%010d 00000 n \n", offsets[index])
	}
	fmt.Fprintf(&output, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefOffset)
	return output.Bytes()
}

func TestParseLocalResumeDocumentExtractsDOCXParagraphsAndTables(t *testing.T) {
	document := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:r><w:t>顾晨</w:t></w:r></w:p>
    <w:p><w:r><w:t>4 年 B2B AI 项目交付经验</w:t></w:r></w:p>
    <w:tbl><w:tr>
      <w:tc><w:p><w:r><w:t>项目</w:t></w:r></w:p></w:tc>
      <w:tc><w:p><w:r><w:t>独立完成需求澄清与上线验收</w:t></w:r></w:p></w:tc>
    </w:tr></w:tbl>
  </w:body>
</w:document>`

	text, parser, err := parseLocalResumeDocument(
		makeResumeDOCX(t, document),
		"顾晨-FDE.docx",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)
	if err != nil {
		t.Fatalf("解析 DOCX 简历失败: %v", err)
	}
	if parser != "local-docx-text" {
		t.Fatalf("解析器 = %q，期望 local-docx-text", parser)
	}
	for _, want := range []string{"顾晨", "4 年 B2B AI 项目交付经验", "独立完成需求澄清与上线验收"} {
		if !strings.Contains(text, want) {
			t.Errorf("解析结果 %q 不包含 %q", text, want)
		}
	}
}

func TestParseLocalResumeDocumentExtractsTextLayerPDF(t *testing.T) {
	text, parser, err := parseLocalResumeDocument(makeResumePDF(), "顾晨-FDE.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("解析文字层 PDF 失败: %v", err)
	}
	if parser != "local-pdf-text" {
		t.Fatalf("解析器 = %q，期望 local-pdf-text", parser)
	}
	if !strings.Contains(text, "Gu Chen") || !strings.Contains(text, "FDE engineer") {
		t.Fatalf("PDF 解析结果 = %q，未包含测试简历文字", text)
	}
}

func TestParseLocalResumeDocumentRejectsLegacyDOC(t *testing.T) {
	_, _, err := parseLocalResumeDocument([]byte("legacy doc"), "旧版简历.doc", "application/msword")
	if err == nil || !strings.Contains(err.Error(), "另存为 PDF 或 DOCX") {
		t.Fatalf("旧版 DOC 错误 = %v，期望提示另存为 PDF 或 DOCX", err)
	}
}

func TestParseLocalResumeDocumentRejectsDOCXWithoutReadableText(t *testing.T) {
	document := `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p/></w:body></w:document>`
	_, _, err := parseLocalResumeDocument(
		makeResumeDOCX(t, document),
		"空白简历.docx",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)
	if err == nil || !strings.Contains(err.Error(), "未提取到可读文字") {
		t.Fatalf("空白 DOCX 错误 = %v，期望提示未提取到可读文字", err)
	}
}

func TestParseLocalResumeDocumentRejectsOverlongDOCXText(t *testing.T) {
	document := `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>` +
		strings.Repeat("经", maxLocalResumeTextBytes+1) +
		`</w:t></w:r></w:p></w:body></w:document>`
	_, _, err := parseLocalResumeDocument(
		makeResumeDOCX(t, document),
		"过长简历.docx",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)
	if err == nil || !strings.Contains(err.Error(), "文字过长") {
		t.Fatalf("过长 DOCX 错误 = %v，期望提示文字过长", err)
	}
}

func TestNormalizeLocalResumeTextRemovesEmptyLinesAndRepeatedSpaces(t *testing.T) {
	got := normalizeLocalResumeText("  顾晨  \r\n\r\n  FDE\t工程师  \x00")
	if got != "顾晨\nFDE 工程师" {
		t.Fatalf("归一化结果 = %q，期望 %q", got, "顾晨\nFDE 工程师")
	}
}

func TestValidateLocalResumeURLAllowsOnlyConfiguredSignedEndpoint(t *testing.T) {
	base := "https://buzhiman.com/nuwa-recruitment-api"
	valid := base + "/recruitment/public/resume-intake?token=signed-value"
	if _, err := validateLocalResumeURL(valid, base); err != nil {
		t.Fatalf("合法的短时签名地址被拒绝: %v", err)
	}

	invalid := []string{
		"https://example.com/nuwa-recruitment-api/recruitment/public/resume-intake?token=signed-value",
		base + "/other/path?token=signed-value",
		base + "/recruitment/public/resume-intake",
		base + "/recruitment/public/resume-intake?token=signed-value&target=https://example.com",
	}
	for _, candidate := range invalid {
		if _, err := validateLocalResumeURL(candidate, base); err == nil {
			t.Errorf("不安全地址 %q 未被拒绝", candidate)
		}
	}
}

func TestResumeAnalysisUserMessageKeepsSafeActionableParserErrors(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  string
	}{
		{name: "legacy-doc", cause: fmt.Errorf("文档解析失败: 旧版 DOC 暂无法在本地解析"), want: "另存为 PDF 或 DOCX"},
		{name: "scanned-pdf", cause: fmt.Errorf("未提取到可读文字"), want: "扫描件"},
		{name: "internal-error", cause: fmt.Errorf("provider secret failure"), want: "检查文档和 AI 模型"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := resumeAnalysisUserMessage(test.cause); !strings.Contains(got, test.want) {
				t.Fatalf("用户错误信息 = %q，期望包含 %q", got, test.want)
			}
		})
	}
}
