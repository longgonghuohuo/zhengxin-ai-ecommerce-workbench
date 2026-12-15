package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	llmMaxCompletionTokens = 8000
	llmCallTimeout         = 6 * time.Minute
	// maxTranscriptChars 会议记录送入 LLM 的最大字符数（超出截断，防止超上下文窗口）。
	maxTranscriptChars = 120000
)

// minutesTitlePrefix 纪要首行标题前缀（与 DefaultMeetingSystemPrompt 约定的骨架一致），用于回填空标题。
const minutesTitlePrefix = "# 会议纪要："

const minutesUserPromptTemplate = `以下是会议文字记录：

<会议记录>
%s
</会议记录>

请严格按系统提示词要求的结构输出会议纪要 Markdown。`

// GenerateMeetingMinutesMD 会议文字记录 → 结构化纪要 Markdown。
// 提示词与模型每次实时读会议助理 agent 行：SystemPrompt 空则用默认常量兜底；
// LlmID 查不到/未配置则回退 model_manager 默认对话模型。
func GenerateMeetingMinutesMD(ctx context.Context, transcript string) (string, error) {
	transcript = truncateTranscript(transcript)
	systemPrompt, llm, err := resolveMeetingGeneration(ctx)
	if err != nil {
		return "", err
	}

	maxTokens := llmMaxCompletionTokens
	chatModel, err := agent_builder.BuildChatModel(ctx, llm,
		agentModel.AgentModelConfig{MaxCompletionTokens: &maxTokens}, agent_builder.ReasoningModeOff)
	if err != nil {
		return "", fmt.Errorf("构建对话模型失败: %w", err)
	}

	modelCtx, cancel := context.WithTimeout(ctx, llmCallTimeout)
	defer cancel()
	result, err := chatModel.Generate(modelCtx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf(minutesUserPromptTemplate, transcript)),
	})
	if err != nil {
		return "", fmt.Errorf("调用对话模型生成纪要失败: %w", err)
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		return "", fmt.Errorf("对话模型返回空结果")
	}
	minutes := stripMarkdownFence(result.Content)
	if minutes == "" {
		return "", fmt.Errorf("对话模型输出剥离围栏后为空")
	}
	return minutes, nil
}

// resolveMeetingGeneration 实时解析本次生成用的系统提示词与模型。
func resolveMeetingGeneration(ctx context.Context) (string, mmModel.Model, error) {
	systemPrompt := DefaultMeetingSystemPrompt

	var agentRow agentModel.Agent
	err := global.GVA_DB.WithContext(ctx).Where("uuid::text = ?", MeetingAgentUUID).First(&agentRow).Error
	switch {
	case err == nil:
		if agentRow.SystemPrompt != nil && strings.TrimSpace(*agentRow.SystemPrompt) != "" {
			systemPrompt = *agentRow.SystemPrompt
		}
		if agentRow.LlmID != nil {
			llm, lerr := loadChatModelByID(ctx, *agentRow.LlmID)
			if lerr == nil {
				return systemPrompt, llm, nil
			}
			global.GVA_LOG.Warn("会议助理配置的模型不可用，回退默认对话模型",
				zap.Error(lerr), zap.Uint("llmID", *agentRow.LlmID))
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		// agent 尚未播种（用户还没打开过会议助理页面也可能直接触发生成）：用默认提示词 + 默认模型。
	default:
		return "", mmModel.Model{}, fmt.Errorf("查询会议助理智能体失败: %w", err)
	}

	llm, derr := mmService.Service.DefaultService.GetDefaultLLM(ctx)
	if derr != nil {
		return "", llm, fmt.Errorf("请先在「模型管理」设置默认对话模型: %w", derr)
	}
	if verr := validateChatModel(llm); verr != nil {
		return "", llm, verr
	}
	return systemPrompt, llm, nil
}

// loadChatModelByID 按 ID 加载对话模型（含 Provider），并做启用状态与配置可用性校验。
// 任一校验失败都由调用方走 Warn + 回退默认模型路径。
func loadChatModelByID(ctx context.Context, id uint) (mmModel.Model, error) {
	var chatModel mmModel.Model
	if err := global.GVA_DB.WithContext(ctx).Preload("Provider").First(&chatModel, id).Error; err != nil {
		return chatModel, fmt.Errorf("查询会议助理配置的对话模型失败: id=%d: %w", id, err)
	}
	if chatModel.Status != nil && !*chatModel.Status {
		return chatModel, fmt.Errorf("会议助理配置的对话模型已停用: id=%d", id)
	}
	if chatModel.Provider.Status != nil && !*chatModel.Provider.Status {
		return chatModel, fmt.Errorf("会议助理配置的对话模型所属服务商已停用: id=%d", id)
	}
	if err := validateChatModel(chatModel); err != nil {
		return chatModel, err
	}
	return chatModel, nil
}

func validateChatModel(chatModel mmModel.Model) error {
	if strings.TrimSpace(chatModel.Name) == "" || strings.ToLower(strings.TrimSpace(chatModel.ModelType)) != "llm" {
		return fmt.Errorf("对话模型配置无效")
	}
	if err := mmModel.RequireModel(&chatModel, mmModel.DefaultKeyLLM); err != nil {
		return err
	}
	if strings.TrimSpace(chatModel.Provider.BaseUrl) == "" {
		return fmt.Errorf("对话模型 BaseURL 未配置")
	}
	providerType := strings.ToLower(strings.TrimSpace(chatModel.Provider.Type))
	if providerType != "ollama" && strings.TrimSpace(chatModel.Provider.ApiKey) == "" {
		return fmt.Errorf("对话模型 API Key 未配置")
	}
	return nil
}

// parseMinutesTitle 从纪要 Markdown 首个非空行解析「# 会议纪要：X」中的 X，用于回填空标题。
func parseMinutesTitle(minutesMD string) string {
	for _, line := range strings.Split(minutesMD, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for _, prefix := range []string{minutesTitlePrefix, "# 会议纪要:"} {
			if strings.HasPrefix(line, prefix) {
				return trimText(strings.TrimPrefix(line, prefix), 255)
			}
		}
		return "" // 首个非空行不是约定标题骨架，不猜
	}
	return ""
}

// stripMarkdownFence 剥掉模型输出外层可能包裹的 ```markdown / ``` 围栏。
func stripMarkdownFence(content string) string {
	trimmed := strings.TrimSpace(content)
	if !strings.HasPrefix(trimmed, "```") {
		return trimmed
	}
	if idx := strings.IndexByte(trimmed, '\n'); idx >= 0 {
		trimmed = trimmed[idx+1:] // 去掉首行围栏（``` 或 ```markdown）
	} else {
		return strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
	}
	trimmed = strings.TrimSpace(trimmed)
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

func truncateTranscript(transcript string) string {
	runes := []rune(transcript)
	if len(runes) <= maxTranscriptChars {
		return transcript
	}
	return string(runes[:maxTranscriptChars]) + "\n\n（会议记录过长，已截断）"
}

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}
