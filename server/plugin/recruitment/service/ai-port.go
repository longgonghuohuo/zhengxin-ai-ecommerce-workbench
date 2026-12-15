package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
	agentmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	modelmanager "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	modelmanagerservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
)

type recruitmentAI interface {
	GenerateJSON(ctx context.Context, modelID uint, systemPrompt, userPrompt string) (content string, modelName string, err error)
}

type resumeDocumentParser interface {
	Parse(ctx context.Context, fileURL string) (resumeParseResult, error)
}

type resumeParseResult struct {
	Markdown     string
	ProviderType string
	ModelName    string
}

type nuwaRecruitmentAI struct{}

func newNuwaRecruitmentAI() *nuwaRecruitmentAI { return &nuwaRecruitmentAI{} }

func (*nuwaRecruitmentAI) GenerateJSON(ctx context.Context, modelID uint, systemPrompt, userPrompt string) (string, string, error) {
	var llm modelmanager.Model
	var err error
	if modelID == 0 {
		llm, err = modelmanagerservice.Service.DefaultService.GetDefaultLLM(ctx)
	} else {
		llm, err = modelmanagerservice.Service.ModelService.GetModel(ctx, modelID)
	}
	if err != nil {
		return "", "", fmt.Errorf("选择的对话模型不存在或不可用: %w", err)
	}
	if err := validateRecruitmentLLM(llm); err != nil {
		return "", llm.Name, err
	}
	// Qwen 3.8 defaults to its longest xhigh reasoning mode. Recruitment JSON
	// still benefits from reasoning, but a bounded low effort keeps the user flow
	// responsive while the prompt and server-side schema checks protect quality.
	maxCompletionTokens := 16000
	chatModel, err := agent_builder.BuildChatModel(ctx, llm, agentmodel.AgentModelConfig{
		MaxCompletionTokens: &maxCompletionTokens,
		ReasoningEffort:     modelmanager.ReasoningEffortLow,
	}, "off")
	if err != nil {
		return "", llm.Name, fmt.Errorf("初始化招聘 AI 模型失败: %w", err)
	}
	result, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(strings.TrimSpace(systemPrompt)),
		schema.UserMessage(strings.TrimSpace(userPrompt)),
	})
	if err != nil {
		return "", llm.Name, fmt.Errorf("招聘 AI 生成失败: %w", err)
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return "", llm.Name, fmt.Errorf("招聘 AI 返回空结果")
	}
	return strings.TrimSpace(result.Content), llm.Name, nil
}

func validateRecruitmentLLM(llm modelmanager.Model) error {
	if llm.ModelType != "llm" {
		return fmt.Errorf("选择的模型不是对话模型")
	}
	if llm.Status == nil || !*llm.Status || llm.Provider.Status == nil || !*llm.Provider.Status {
		return fmt.Errorf("选择的模型或服务商未启用")
	}
	if strings.TrimSpace(llm.Provider.BaseUrl) == "" || strings.TrimSpace(llm.Provider.ApiKey) == "" {
		return fmt.Errorf("选择的模型尚未配置可用的服务地址和密钥")
	}
	return nil
}

type modelManagerResumeParser struct{}

func (modelManagerResumeParser) Parse(ctx context.Context, fileURL string) (resumeParseResult, error) {
	result, err := modelmanagerservice.Service.DocParseService.Parse(ctx, fileURL)
	if err == nil && result != nil && strings.TrimSpace(result.Markdown) != "" {
		return resumeParseResult{
			Markdown: strings.TrimSpace(result.Markdown), ProviderType: result.ProviderType, ModelName: result.ModelName,
		}, nil
	}
	if err == nil {
		err = fmt.Errorf("文档解析返回空内容")
	}
	local, localErr := parseResumeLocally(ctx, fileURL)
	if localErr == nil {
		zap.L().Warn("招聘文档解析插件不可用，已使用本地解析兜底", zap.Error(err), zap.String("fallback", local.ModelName))
		return local, nil
	}
	qwenParser, qwenConfigErr := newDefaultDashscopeFileResumeParser(ctx)
	if qwenConfigErr != nil {
		return resumeParseResult{}, fmt.Errorf("配置的文档解析不可用（%v）；本地解析失败（%v）；千问扫描件识别不可用: %w", err, localErr, qwenConfigErr)
	}
	qwenResult, qwenErr := qwenParser.Parse(ctx, fileURL)
	if qwenErr != nil {
		return resumeParseResult{}, fmt.Errorf("配置的文档解析不可用（%v）；本地解析失败（%v）；千问扫描件识别也失败: %w", err, localErr, qwenErr)
	}
	zap.L().Info("招聘扫描简历已使用千问文档识别兜底", zap.String("model", qwenResult.ModelName))
	return qwenResult, nil
}

func extractJSONObject(content string) ([]byte, error) {
	text := strings.TrimSpace(content)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("AI 结果不是 JSON 对象")
	}
	return []byte(text[start : end+1]), nil
}
