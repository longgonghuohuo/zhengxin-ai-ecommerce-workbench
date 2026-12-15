// Package external_api 封装模型管理插件直接对接的第三方原子能力客户端。
//
// 本文件定义「文档解析」（PDF/扫描件/Office → Markdown）的统一抽象。
// 三家协议差异极大，只共享这一层接口，不强行抽公共实现：
//   - 火山 LAS：Bearer token + JSON，submit/poll 异步，整篇 Markdown 内联返回
//   - 阿里云文档智能：RPC 风格 OpenAPI + AK/SK 签名，结果需二次下载
//   - TextIn：单次同步 POST，双 header 鉴权
package external_api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// docParseMaxFileBytes 拉取待解析文件的体积上限（TextIn 需把文件字节整包 POST 上去）。
// 火山/阿里云走 URL 直传，不经过这里。
const docParseMaxFileBytes = 100 << 20 // 100MB

// downloadForParse 下载待解析文件，带体积上限
func downloadForParse(ctx context.Context, fileURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, fmt.Errorf("构造下载请求失败: %v", err)
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载文件失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载文件失败，状态码: %d", resp.StatusCode)
	}
	// 多读 1 字节判溢出
	content, err := io.ReadAll(io.LimitReader(resp.Body, docParseMaxFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("读取文件内容失败: %v", err)
	}
	if len(content) > docParseMaxFileBytes {
		return nil, fmt.Errorf("文件超过 %d MB 上限", docParseMaxFileBytes>>20)
	}
	return content, nil
}

// DocParseResult 文档解析结果
type DocParseResult struct {
	// Markdown 整篇文档的 Markdown
	Markdown string
	// NumPages 文档实际页数
	NumPages int
	// BillablePages 计费页数。火山会把超长页自动切段、每段算一页，
	// 因此可能大于 NumPages；其它家不区分时与 NumPages 相同。
	BillablePages int
}

// DocParser 文档解析服务商客户端
type DocParser interface {
	// ProviderType 服务商类型，与 mm_provider.type 一致
	ProviderType() string
	// Parse 解析一个可公开访问的文件 URL，返回 Markdown
	Parse(ctx context.Context, fileURL string) (*DocParseResult, error)
}

// DocParserCredential 构造解析客户端所需的凭证，由 mm_provider 一行映射而来
type DocParserCredential struct {
	// BaseURL 服务商 API 根地址
	BaseURL string
	// APIKey 主凭证：火山=LAS API Key，阿里云=AccessKeyId，TextIn=AppID
	APIKey string
	// APISecret 副凭证：火山不用，阿里云=AccessKeySecret，TextIn=AppSecret
	APISecret string
	// ModelName mm_model.name，用于区分同一服务商下的档位
	// （如火山 las_pdf_parse_doubao vs ..._detail、阿里云基础/增强链路）
	ModelName string
}

// NewDocParser 按服务商类型构造对应客户端
func NewDocParser(providerType string, cred DocParserCredential) (DocParser, error) {
	switch providerType {
	case ProviderTypeVolcengineDocParse:
		return NewVolcengineDocParseClient(cred), nil
	case ProviderTypeAliyunDocMind:
		return NewAliyunDocMindClient(cred), nil
	case ProviderTypeTextin:
		return NewTextinDocParseClient(cred), nil
	default:
		return nil, fmt.Errorf("不支持的文档解析服务商: %s", providerType)
	}
}

// 文档解析服务商类型（与 mm_provider.type 一致）
const (
	ProviderTypeVolcengineDocParse = "volcengine_docparse"
	ProviderTypeAliyunDocMind      = "aliyun_docmind"
	ProviderTypeTextin             = "textin"
)
