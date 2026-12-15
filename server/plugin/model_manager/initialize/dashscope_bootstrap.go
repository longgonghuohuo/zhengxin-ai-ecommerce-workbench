package initialize

import (
	"context"
	"os"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
)

const (
	dashScopeLLMProviderType = "dashscope_qwen"
	dashScopeASRProviderType = "dashscope_asr"
	dashScopeLLMBaseURL      = "https://dashscope.aliyuncs.com/compatible-mode/v1"
	dashScopeASRBaseURL      = "https://dashscope.aliyuncs.com/api/v1"
)

type dashScopeModelSeed struct {
	providerType string
	name         string
	displayName  string
	modelType    string
	inputPrice   float64
	outputPrice  float64
	hourPrice    float64
	defaultKey   string
	reasoning    bool
}

// bootstrapDashScopeFromEnv makes the Qwen runtime portable without committing
// a credential. It only runs when the deployment explicitly provides a secret.
// Existing administrator defaults remain unchanged unless the deployment also
// opts into NUWA_DASHSCOPE_SET_DEFAULTS=true (used by isolated acceptance sites).
func bootstrapDashScopeFromEnv(ctx context.Context) error {
	apiKey := strings.TrimSpace(os.Getenv("NUWA_DASHSCOPE_API_KEY"))
	if apiKey == "" {
		return nil
	}
	forceDefaults := strings.EqualFold(strings.TrimSpace(os.Getenv("NUWA_DASHSCOPE_SET_DEFAULTS")), "true")
	llmBaseURL := normalizeDashScopeLLMBaseURL(dashScopeEnvOrDefault("NUWA_DASHSCOPE_LLM_BASE_URL", dashScopeLLMBaseURL))
	asrBaseURL := dashScopeEnvOrDefault("NUWA_DASHSCOPE_ASR_BASE_URL", dashScopeASRBaseURL)
	seeds := []dashScopeModelSeed{
		{
			providerType: dashScopeLLMProviderType,
			name:         "qwen3.8-max",
			displayName:  "千问 3.8 Max",
			modelType:    "llm",
			inputPrice:   12,
			outputPrice:  36,
			defaultKey:   model.DefaultKeyLLM,
			reasoning:    true,
		},
		{
			providerType: dashScopeLLMProviderType,
			name:         "qwen3.7-plus",
			displayName:  "千问 3.7 Plus",
			modelType:    "llm",
			inputPrice:   2,
			outputPrice:  8,
			defaultKey:   model.DefaultKeyFast,
			reasoning:    true,
		},
		{
			providerType: dashScopeASRProviderType,
			name:         "qwen-audio-3.0-asr-flash-filetrans",
			displayName:  "千问录音转写 3.0",
			modelType:    "asr",
			hourPrice:    0.792,
			defaultKey:   model.DefaultKeyASR,
		},
	}

	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		providers := map[string]model.ModelProvider{}
		for _, providerSeed := range []struct {
			name, providerType, baseURL string
		}{
			{name: "阿里云百炼·千问", providerType: dashScopeLLMProviderType, baseURL: llmBaseURL},
			{name: "阿里云百炼·录音转写", providerType: dashScopeASRProviderType, baseURL: asrBaseURL},
		} {
			provider, err := upsertDashScopeProvider(tx, providerSeed.name, providerSeed.providerType, providerSeed.baseURL, apiKey)
			if err != nil {
				return err
			}
			providers[providerSeed.providerType] = provider
		}

		for _, seed := range seeds {
			seededModel, err := upsertDashScopeModel(tx, providers[seed.providerType].ID, seed)
			if err != nil {
				return err
			}
			if err := upsertDashScopeDefault(tx, seed.defaultKey, seededModel.ID, forceDefaults); err != nil {
				return err
			}
		}
		return nil
	})
}

func dashScopeEnvOrDefault(key, fallback string) string {
	if value := strings.TrimRight(strings.TrimSpace(os.Getenv(key)), "/"); value != "" {
		return value
	}
	return fallback
}

// normalizeDashScopeLLMBaseURL accepts both the API root and the full endpoint.
// The OpenAI-compatible client appends /chat/completions itself, so persisting a
// full endpoint would otherwise produce .../chat/completions/chat/completions.
func normalizeDashScopeLLMBaseURL(raw string) string {
	baseURL := strings.TrimRight(strings.TrimSpace(raw), "/")
	const completionPath = "/chat/completions"
	if strings.HasSuffix(strings.ToLower(baseURL), completionPath) {
		baseURL = baseURL[:len(baseURL)-len(completionPath)]
	}
	return strings.TrimRight(baseURL, "/")
}

func upsertDashScopeProvider(tx *gorm.DB, name, providerType, baseURL, apiKey string) (model.ModelProvider, error) {
	var provider model.ModelProvider
	err := tx.Unscoped().Where("type = ?", providerType).First(&provider).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return provider, err
	}
	status := true
	if err == gorm.ErrRecordNotFound {
		provider = model.ModelProvider{
			Name: name, Type: providerType, ApiKey: apiKey, BaseUrl: baseURL,
			Status: &status, IsSystem: false, BillingMultiplier: model.DefaultBillingMultiplier,
		}
		return provider, tx.Create(&provider).Error
	}
	err = tx.Unscoped().Model(&model.ModelProvider{}).Where("id = ?", provider.ID).Updates(map[string]any{
		"name": name, "api_key": apiKey, "base_url": baseURL, "status": true,
		"billing_multiplier": model.DefaultBillingMultiplier, "deleted_at": nil,
	}).Error
	return provider, err
}

func upsertDashScopeModel(tx *gorm.DB, providerID uint, seed dashScopeModelSeed) (model.Model, error) {
	var selected model.Model
	err := tx.Unscoped().Where("provider_id = ? AND name = ?", providerID, seed.name).First(&selected).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return selected, err
	}
	status, enabled, reasoning := true, false, seed.reasoning
	if err == gorm.ErrRecordNotFound {
		selected = model.Model{
			ProviderId: providerID, Name: seed.name, DisplayName: seed.displayName,
			ModelType: seed.modelType, Status: &status, Vision: &enabled, WebSearch: &enabled,
			FunctionCall: &enabled, Reasoning: &reasoning, InputPrice: seed.inputPrice,
			OutputPrice: seed.outputPrice, HourPrice: seed.hourPrice,
		}
		return selected, tx.Create(&selected).Error
	}
	err = tx.Unscoped().Model(&model.Model{}).Where("id = ?", selected.ID).Updates(map[string]any{
		"display_name": seed.displayName, "model_type": seed.modelType, "status": true,
		"reasoning": seed.reasoning, "input_price": seed.inputPrice, "output_price": seed.outputPrice,
		"hour_price": seed.hourPrice, "deleted_at": nil,
	}).Error
	return selected, err
}

func upsertDashScopeDefault(tx *gorm.DB, key string, modelID uint, force bool) error {
	var configured model.ModelDefault
	err := tx.Unscoped().Where("\"key\" = ?", key).First(&configured).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		return tx.Create(&model.ModelDefault{Key: key, ModelId: modelID}).Error
	}
	if !force {
		return nil
	}
	return tx.Unscoped().Model(&model.ModelDefault{}).Where("id = ?", configured.ID).
		Updates(map[string]any{"model_id": modelID, "deleted_at": nil}).Error
}
