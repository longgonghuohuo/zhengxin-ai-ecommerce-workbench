package agent_builder

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/cloudwego/eino-ext/components/model/claude"
	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino-ext/components/model/gemini"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

const (
	ReasoningModeOff      = "off"
	ReasoningModeStandard = "standard"
	ReasoningModeDeep     = "deep"
)

func NormalizeReasoningMode(mode string) string {
	normalized := strings.ToLower(strings.TrimSpace(mode))
	switch normalized {
	case ReasoningModeStandard:
		return ReasoningModeStandard
	case ReasoningModeDeep:
		return ReasoningModeDeep
	default:
		// Claude 思考力度档位(low/medium/high/xhigh/max)直接透传，交由各协议分支解释
		if mmModel.NormalizeReasoningEffort(normalized) != "" {
			return normalized
		}
		return ReasoningModeOff
	}
}

func resolveReasoningEffort(runtimeConfig agentModel.AgentModelConfig, reasoningMode string, llm mmModel.Model) openai.ReasoningEffortLevel {
	// Astra always reasons: off/minimal map to the supported minimum (low).
	// Preserve its supported xhigh/max levels instead of the legacy OpenAI clamp.
	if mmModel.IsGPT6Astra(llm.Name) {
		effort := NormalizeReasoningMode(reasoningMode)
		switch effort {
		case ReasoningModeDeep:
			effort = mmModel.ReasoningEffortHigh
		case ReasoningModeStandard:
			effort = mmModel.ReasoningEffortMedium
		case ReasoningModeOff:
			effort = mmModel.NormalizeReasoningEffort(runtimeConfig.ReasoningEffort)
		}
		if effort == "" || effort == mmModel.ReasoningEffortMinimal {
			effort = mmModel.ReasoningEffortLow
		}
		return openai.ReasoningEffortLevel(effort)
	}
	if !mmModel.SupportsReasoningEffort(llm.Name, llm.Reasoning) {
		return ""
	}

	normalizedReasoningMode := NormalizeReasoningMode(reasoningMode)
	switch normalizedReasoningMode {
	case ReasoningModeDeep:
		return openai.ReasoningEffortLevelHigh
	case ReasoningModeStandard:
		return openai.ReasoningEffortLevelMedium
	}
	// 会话选择器直接传了力度档位(如切换过 Claude 模型后残留)：OpenAI 侧不认 xhigh/max，钳制到 high
	if effort := mmModel.NormalizeReasoningEffort(normalizedReasoningMode); effort != "" {
		return clampOpenAIEffort(effort)
	}

	if effort := mmModel.NormalizeReasoningEffort(runtimeConfig.ReasoningEffort); effort != "" {
		return clampOpenAIEffort(effort)
	}
	return ""
}

func clampOpenAIEffort(effort string) openai.ReasoningEffortLevel {
	switch effort {
	case mmModel.ReasoningEffortMinimal:
		return openai.ReasoningEffortLevel("minimal")
	case mmModel.ReasoningEffortLow:
		return openai.ReasoningEffortLevelLow
	case mmModel.ReasoningEffortMedium:
		return openai.ReasoningEffortLevelMedium
	case mmModel.ReasoningEffortHigh, mmModel.ReasoningEffortXHigh, mmModel.ReasoningEffortMax:
		return openai.ReasoningEffortLevelHigh
	default:
		return ""
	}
}

// resolveClaudeEffort 计算 Claude(Anthropic 原生协议)的思考力度(output_config.effort)。
// 优先级：会话选择器(reasoningMode 直传 low~max，兼容旧 standard/deep) > 助手模型配置(reasoningEffort)。
// 返回空串表示不下发 effort，也不开启 adaptive thinking(保持普通对话)。
func resolveClaudeEffort(runtimeConfig agentModel.AgentModelConfig, reasoningMode string, llm mmModel.Model) string {
	if !mmModel.SupportsClaudeEffort(llm.Name, llm.Reasoning) {
		return ""
	}

	switch normalized := NormalizeReasoningMode(reasoningMode); normalized {
	case ReasoningModeStandard:
		return mmModel.ReasoningEffortMedium
	case ReasoningModeDeep:
		return mmModel.ReasoningEffortHigh
	case ReasoningModeOff:
		// 落到助手级配置
	default:
		if effort := mmModel.NormalizeReasoningEffort(normalized); effort != "" {
			if effort == mmModel.ReasoningEffortMinimal {
				return mmModel.ReasoningEffortLow // Claude 无 minimal 档
			}
			return effort
		}
	}

	if effort := mmModel.NormalizeReasoningEffort(runtimeConfig.ReasoningEffort); effort != "" {
		if effort == mmModel.ReasoningEffortMinimal {
			return mmModel.ReasoningEffortLow
		}
		return effort
	}
	return ""
}

func buildOpenAIExtraFields(llm mmModel.Model, runtimeConfig agentModel.AgentModelConfig) map[string]any {
	return mmModel.BuildThinkingExtraFields(llm.Name, llm.Reasoning, runtimeConfig.ThinkingType)
}

// normalizeAnthropicBaseURL returns the API root expected by anthropic-sdk-go.
// The SDK appends /v1/messages itself, while many compatible gateways publish a
// base URL ending in /v1.
func normalizeAnthropicBaseURL(raw string) string {
	baseURL := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(strings.ToLower(baseURL), "/v1") {
		baseURL = baseURL[:len(baseURL)-len("/v1")]
	}
	return baseURL
}

func NewChatModel(ctx context.Context, llmID uint, reasoningMode string) model.ToolCallingChatModel {
	return NewChatModelWithConfig(ctx, llmID, agentModel.AgentModelConfig{}, reasoningMode)
}

func NewChatModelWithConfig(ctx context.Context, llmID uint, runtimeConfig agentModel.AgentModelConfig, reasoningMode string) model.ToolCallingChatModel {
	// 从数据库中获取LLM配置，需要预加载Provider以获取apiKey和baseUrl
	var llm mmModel.Model
	if err := global.GVA_DB.Preload("Provider").Where("id = ?", llmID).First(&llm).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			panic(err)
		}
		// 绑定的模型已被删除(会话固定了旧模型/助手绑定的模型被删)：回退默认对话模型，
		// 让对话降级可用而不是整轮崩溃(2026-08-05 生产事故：删模型后所有默认对话 panic)。
		// 新删除守卫已阻止删被引用模型，这里兜底覆盖历史脏数据与守卫外的弱引用(历史会话)。
		def, derr := mmService.Service.DefaultService.GetDefaultLLM(ctx)
		if derr != nil {
			panic(fmt.Errorf("LLM模型(id=%d)不存在或已被删除，且默认对话模型不可用(%v)——请在「模型管理」中设置默认对话模型，并在助手设置里重新选择可用模型", llmID, derr))
		}
		global.GVA_LOG.Warn("绑定的LLM模型已被删除，回退默认对话模型",
			zap.Uint("missingLLMID", llmID),
			zap.Uint("fallbackLLMID", def.ID),
			zap.String("fallbackModel", def.Name))
		llm = def
	}
	cm, err := BuildChatModel(ctx, llm, runtimeConfig, reasoningMode)
	if err != nil {
		panic(err)
	}
	// 套上限流退避重试：覆盖内部/对外/子agent/OpenAI兼容所有对话路径，
	// 让 DeepSeek 等服务商的瞬时 429 自动恢复而非把错误抛给用户。
	return WrapRetry(cm)
}

// BuildChatModel 按服务商协议类型(provider.type)选择对应的 eino 适配器，返回 error 而非 panic。
// 支持：anthropic(原生 Claude)、google/gemini(原生 Gemini)、其余按 OpenAI 兼容处理
// (deepseek-reasoner/r1 用 deepseek 适配器)。供主聊天路径与提示词优化器/生成器共用。
func BuildChatModel(ctx context.Context, llm mmModel.Model, runtimeConfig agentModel.AgentModelConfig, reasoningMode string) (model.ToolCallingChatModel, error) {
	if llm.Name == "" {
		return nil, errors.New("LLM模型名称为空")
	}
	if err := mmModel.RequireModel(&llm, mmModel.DefaultKeyLLM); err != nil {
		return nil, err
	}
	if llm.Provider.ApiKey == "" {
		return nil, errors.New("LLM API密钥为空")
	}

	temperature := float32(0.6)
	if runtimeConfig.Temperature != nil {
		temperature = *runtimeConfig.Temperature
	}

	switch strings.ToLower(strings.TrimSpace(llm.Provider.Type)) {
	case "anthropic":
		// 原生 Claude 协议
		claudeEffort := resolveClaudeEffort(runtimeConfig, reasoningMode, llm)
		// max_tokens 是「思考 + 正文」的总预算(硬上限)。开思考时(尤其 high/xhigh/max)思考本身就吃几千 token，
		// 4096 的旧默认会被思考占光 → 正文为空(表现为"思考完不出答案")。开思考时抬高默认底线，给正文留足空间。
		maxTokens := 4096
		if claudeEffort != "" {
			maxTokens = 32000
		}
		if runtimeConfig.MaxCompletionTokens != nil && *runtimeConfig.MaxCompletionTokens > 0 {
			maxTokens = *runtimeConfig.MaxCompletionTokens
			// 用户/agent 显式配了小上限但又开了思考：强制不低于能容纳思考+正文的底线，否则必空答
			if claudeEffort != "" && maxTokens < 16000 {
				maxTokens = 16000
			}
		}
		cfg := &claude.Config{
			APIKey:    llm.Provider.ApiKey,
			Model:     llm.Name,
			MaxTokens: maxTokens,
		}
		if llm.Provider.BaseUrl != "" {
			baseURL := normalizeAnthropicBaseURL(llm.Provider.BaseUrl)
			cfg.BaseURL = &baseURL
		}
		if claudeEffort != "" {
			// Claude 4.6+/Fable 思考走 adaptive(旧式 budget_tokens 会 400)，深度由 output_config.effort 控制。
			// display=summarized 让思考摘要随流返回，喂给前端思考时间线。
			cfg.ThinkingConfig = &anthropic.ThinkingConfigParamUnion{
				OfAdaptive: &anthropic.ThinkingConfigAdaptiveParam{
					Display: anthropic.ThinkingConfigAdaptiveDisplaySummarized,
				},
			}
			// 适配器未直挂 effort 字段，经 AdditionalRequestFields 注入请求体 output_config.effort
			cfg.AdditionalRequestFields = map[string]any{
				"output_config.effort": claudeEffort,
			}
			// 开思考后 Opus 4.7+/Fable 拒绝自定义采样参数(temperature/top_p 固定)，一律省略
			global.GVA_LOG.Info("使用原生 Claude 协议(adaptive thinking)",
				zap.String("modelName", llm.Name), zap.String("effort", claudeEffort))
		} else {
			cfg.Temperature = &temperature
			if runtimeConfig.TopP != nil {
				topP := *runtimeConfig.TopP
				cfg.TopP = &topP
			}
			global.GVA_LOG.Info("使用原生 Claude 协议", zap.String("modelName", llm.Name))
		}
		cm, err := claude.NewChatModel(ctx, cfg)
		if err != nil {
			return cm, err
		}
		return WrapInlineImages(cm), nil

	case "google", "gemini":
		// base_url 指向非 Google 官方端点（如 MuskLove AI 等 OpenAI 兼容网关）时，按 chat/completions 走；
		// 仅官方 generativelanguage.googleapis.com 才用原生 Gemini 协议。
		if llm.Provider.BaseUrl != "" && !strings.Contains(strings.ToLower(llm.Provider.BaseUrl), "googleapis.com") {
			// Provider 地址属于服务端配置；不要把内部网关拓扑写入运行日志。
			global.GVA_LOG.Info("Gemini 经 OpenAI 兼容网关接入", zap.String("modelName", llm.Name))
			return buildOpenAICompatChatModel(ctx, llm, runtimeConfig, reasoningMode, temperature)
		}
		// 原生 Gemini 协议（需先构造 genai 客户端）
		clientCfg := &genai.ClientConfig{APIKey: llm.Provider.ApiKey, Backend: genai.BackendGeminiAPI}
		if llm.Provider.BaseUrl != "" {
			clientCfg.HTTPOptions = genai.HTTPOptions{BaseURL: llm.Provider.BaseUrl}
		}
		client, err := genai.NewClient(ctx, clientCfg)
		if err != nil {
			return nil, err
		}
		cfg := &gemini.Config{Client: client, Model: llm.Name, Temperature: &temperature}
		if runtimeConfig.TopP != nil {
			topP := *runtimeConfig.TopP
			cfg.TopP = &topP
		}
		if runtimeConfig.MaxCompletionTokens != nil {
			mt := *runtimeConfig.MaxCompletionTokens
			cfg.MaxTokens = &mt
		}
		global.GVA_LOG.Info("使用原生 Gemini 协议", zap.String("modelName", llm.Name))
		return gemini.NewChatModel(ctx, cfg)

	default:
		// OpenAI 兼容协议（openai/deepseek/minimax/moonshot/groq/zhipu/volcengine/doubao…）
		return buildOpenAICompatChatModel(ctx, llm, runtimeConfig, reasoningMode, temperature)
	}
}

// isFixedSamplingModel 判断是否为「固定采样参数」的模型(gpt-5*/o1/o3/o4、kimi-k3)。
// 这类模型 temperature/top_p 固定为 1，请求里带自定义值会被拒。判定收口在 model_manager。
func isFixedSamplingModel(name string) bool {
	return mmModel.IsFixedSamplingModel(name)
}

// buildOpenAICompatChatModel 构造 OpenAI 兼容协议(chat/completions)的 ChatModel。
// deepseek-reasoner/r1 用 deepseek 适配器；其余走 openai 客户端。base_url 必填。
func buildOpenAICompatChatModel(ctx context.Context, llm mmModel.Model, runtimeConfig agentModel.AgentModelConfig, reasoningMode string, temperature float32) (model.ToolCallingChatModel, error) {
	if llm.Provider.BaseUrl == "" {
		return nil, errors.New("LLM基础URL为空")
	}
	// 图片统一内联，避免任意 Provider 回源素材 URL 超时；详见 inline_image_model.go。
	if strings.Contains(strings.ToLower(llm.Name), "deepseek-reasoner") ||
		strings.Contains(strings.ToLower(llm.Name), "deepseek-r1") {
		global.GVA_LOG.Info("使用DeepSeek推理模型", zap.String("modelName", llm.Name))
		cm, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
			Model:       llm.Name,
			APIKey:      llm.Provider.ApiKey,
			BaseURL:     llm.Provider.BaseUrl,
			Temperature: temperature,
		})
		if err != nil {
			return cm, err
		}
		return WrapInlineImages(cm), nil
	}
	chatConfig := &openai.ChatModelConfig{
		Model:       llm.Name,
		APIKey:      llm.Provider.ApiKey,
		BaseURL:     llm.Provider.BaseUrl,
		ExtraFields: buildOpenAIExtraFields(llm, runtimeConfig),
	}
	// GPT-5 / o 系列推理模型固定 temperature/top_p=1，发自定义采样参数会被网关拒(beta-limitations)，故省略
	if !isFixedSamplingModel(llm.Name) {
		chatConfig.Temperature = &temperature
		if runtimeConfig.TopP != nil {
			topP := *runtimeConfig.TopP
			chatConfig.TopP = &topP
		}
	}
	chatConfig.ReasoningEffort = resolveReasoningEffort(runtimeConfig, reasoningMode, llm)
	if runtimeConfig.MaxCompletionTokens != nil {
		maxCompletionTokens := *runtimeConfig.MaxCompletionTokens
		// 推理模型(kimi-k3/gpt-5/o系列/reasoning=true)：max_completion_tokens 含思考 token，
		// 配得太小会被思考吃光导致正文为空。开了推理又显式配了小上限时，强制抬到底线。
		reasoningOn := chatConfig.ReasoningEffort != "" || (llm.Reasoning != nil && *llm.Reasoning)
		if reasoningOn && maxCompletionTokens > 0 && maxCompletionTokens < 16000 {
			maxCompletionTokens = 16000
		}
		chatConfig.MaxCompletionTokens = &maxCompletionTokens
	}
	// MaxCompletionTokens 为 nil 时不塞(eino omitempty)，走各家默认——Moonshot/OpenAI 默认预算足够思考+正文。
	cm, err := openai.NewChatModel(ctx, chatConfig)
	if err != nil {
		return cm, err
	}
	var compatible model.ToolCallingChatModel = cm
	if needsToolCallIDCompatibility(llm.Provider.BaseUrl) {
		compatible = &toolCallIDModel{inner: cm, modelID: llm.ID}
	}
	return WrapInlineImages(compatible), nil
}
