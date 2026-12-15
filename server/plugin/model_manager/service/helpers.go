package service

import (
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	"gorm.io/gorm"
)

func BuildProviderResponse(provider mmModel.ModelProvider, includeModels bool) mmResponse.ProviderResponse {
	threshold := provider.BalanceAlertThreshold
	if threshold <= 0 {
		threshold = mmModel.DefaultBalanceAlertThreshold
	}
	multiplier := provider.BillingMultiplier
	if multiplier <= 0 {
		multiplier = mmModel.DefaultBillingMultiplier
	}
	resp := mmResponse.ProviderResponse{
		ID:                    provider.ID,
		Name:                  provider.Name,
		Type:                  provider.Type,
		BaseUrl:               provider.BaseUrl,
		Status:                boolValue(provider.Status),
		IsSystem:              provider.IsSystem,
		HasApiKey:             provider.ApiKey != "",
		HasApiSecret:          provider.ApiSecret != "",
		NeedsApiSecret:        NeedsApiSecret(provider.Type),
		SupportsBalance:       SupportsBalance(provider.Type),
		BalanceAlertEnabled:   boolValue(provider.BalanceAlertEnabled),
		BalanceAlertThreshold: threshold,
		BillingMultiplier:     multiplier,
		CreatedAt:             provider.CreatedAt,
		UpdatedAt:             provider.UpdatedAt,
	}

	if includeModels && len(provider.Models) > 0 {
		resp.Models = BuildModelResponses(provider.Models, false)
	}

	return resp
}

func BuildProviderResponses(providers []mmModel.ModelProvider, includeModels bool) []mmResponse.ProviderResponse {
	resp := make([]mmResponse.ProviderResponse, 0, len(providers))
	for _, provider := range providers {
		resp = append(resp, BuildProviderResponse(provider, includeModels))
	}
	return resp
}

func BuildModelResponse(item mmModel.Model, includeProvider bool) mmResponse.ModelResponse {
	reasoningEffortSupported := mmModel.SupportsReasoningEffort(item.Name, item.Reasoning)
	thinkingTypeSupported := mmModel.SupportsThinkingType(item.Name, item.Reasoning)
	claudeEffortSupported := mmModel.SupportsClaudeEffort(item.Name, item.Reasoning)

	resp := mmResponse.ModelResponse{
		ID:                       item.ID,
		ProviderId:               item.ProviderId,
		Name:                     item.Name,
		DisplayName:              item.DisplayName,
		ModelType:                item.ModelType,
		Status:                   boolValue(item.Status),
		GroupName:                item.GroupName,
		Vision:                   item.Vision,
		WebSearch:                item.WebSearch,
		FunctionCall:             item.FunctionCall,
		Reasoning:                item.Reasoning,
		ReasoningEffortSupported: &reasoningEffortSupported,
		ThinkingTypeSupported:    &thinkingTypeSupported,
		ClaudeEffortSupported:    &claudeEffortSupported,
		InputPrice:               item.InputPrice,
		OutputPrice:              item.OutputPrice,
		HourPrice:                item.HourPrice,
		ImagePrice:               item.ImagePrice,
		SecondPrice:              item.SecondPrice,
		PagePrice:                item.PagePrice,
		CreatedAt:                item.CreatedAt,
		UpdatedAt:                item.UpdatedAt,
	}

	if includeProvider {
		providerResp := BuildProviderResponse(item.Provider, false)
		resp.Provider = &providerResp
	}

	return resp
}

func BuildModelResponses(models []mmModel.Model, includeProvider bool) []mmResponse.ModelResponse {
	resp := make([]mmResponse.ModelResponse, 0, len(models))
	for _, item := range models {
		resp = append(resp, BuildModelResponse(item, includeProvider))
	}
	return resp
}

func getModelIDsByProviderIDs(tx *gorm.DB, providerIDs []uint) (modelIDs []uint, err error) {
	if len(providerIDs) == 0 {
		return modelIDs, nil
	}
	err = tx.Model(&mmModel.Model{}).Where("provider_id IN ?", providerIDs).Pluck("id", &modelIDs).Error
	return
}

func boolValue(value *bool) bool {
	return value != nil && *value
}
