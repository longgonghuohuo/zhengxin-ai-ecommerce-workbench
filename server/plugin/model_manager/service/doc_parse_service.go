package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

// apiSecretProviderTypes 需要「第二凭证」的服务商类型。
// 这些家用成对凭证(AK/SK、AccessKeyId/Secret、AppID/AppSecret)，
// 只有 ApiKey 一个字段填不完，前端据此多显示一个 SK 输入框。
var apiSecretProviderTypes = map[string]bool{
	external_api.ProviderTypeAliyunDocMind:    true,
	external_api.ProviderTypeTextin:           true,
	external_api.ProviderTypeVolcengineRerank: true,
	// 火山 LAS 文档解析只需一个 Bearer API Key，不在此列
}

// NeedsApiSecret 该服务商类型是否需要第二凭证
func NeedsApiSecret(providerType string) bool {
	return apiSecretProviderTypes[strings.TrimSpace(providerType)]
}

// DocParseService 文档解析服务：把 PDF/扫描件/Office 转成 Markdown。
//
// 具体走哪家（火山/阿里云/TextIn）由「模型管理 → 默认文档解析服务」决定，
// 调用方（知识库等）不关心协议差异。
type DocParseService struct{}

// DocParseOutcome 一次解析的结果 + 计费信息
type DocParseOutcome struct {
	Markdown string
	// NumPages 文档页数
	NumPages int
	// BillablePages 计费页数（火山会把超长页切段，可能大于 NumPages）
	BillablePages int
	// ProviderType 实际使用的服务商，便于排查和留痕
	ProviderType string
	// ModelName 实际使用的服务档位
	ModelName string
}

// Parse 用当前配置的默认文档解析服务解析一个可公开访问的文件 URL。
func (s *DocParseService) Parse(ctx context.Context, fileURL string) (*DocParseOutcome, error) {
	mdl, err := Service.DefaultService.GetDefaultDocParse(ctx)
	if err != nil {
		return nil, fmt.Errorf("未配置默认文档解析服务，请在「模型管理 → 文档解析」中配置: %w", err)
	}

	providerType := strings.TrimSpace(mdl.Provider.Type)
	parser, err := external_api.NewDocParser(providerType, external_api.DocParserCredential{
		BaseURL:   mdl.Provider.BaseUrl,
		APIKey:    mdl.Provider.ApiKey,
		APISecret: mdl.Provider.ApiSecret,
		ModelName: mdl.Name,
	})
	if err != nil {
		return nil, err
	}

	result, err := parser.Parse(ctx, fileURL)
	if err != nil {
		return nil, fmt.Errorf("%s 解析失败: %w", mdl.Provider.Name, err)
	}

	// 火山/阿里云返回的图片是预签名 URL(3天过期)，转存七牛以长期保存。
	// TextIn 一般内嵌 base64 或无外链图，此步对其无副作用(无匹配即原样返回)。
	result.Markdown = external_api.RehostMarkdownImages(ctx, result.Markdown, "knowledge/doc-parse")

	return &DocParseOutcome{
		Markdown:      result.Markdown,
		NumPages:      result.NumPages,
		BillablePages: result.BillablePages,
		ProviderType:  providerType,
		ModelName:     mdl.Name,
	}, nil
}

// DocParseConfigured 是否已配置可用的默认文档解析服务。
// 供调用方在真正上传前做前置校验，给出更友好的提示。
func (s *DocParseService) DocParseConfigured(ctx context.Context) bool {
	mdl, err := Service.DefaultService.GetDefault(ctx, model.DefaultKeyDocParse)
	if err != nil {
		return false
	}
	return strings.TrimSpace(mdl.Provider.ApiKey) != ""
}
