package initialize

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const defaultZhengxinProviderName = "MuskLove AI"

type zhengxinModelSeed struct {
	name         string
	displayName  string
	modelType    string
	vision       bool
	functionCall bool
	reasoning    bool
	modalities   string
	defaultKey   string
}

// bootstrapZhengxinFromEnv makes a fresh database reproducible without putting a
// deployment credential in source control. It is deliberately inactive unless
// NUWA_ZHENGXIN_API_KEY is present. Provider credentials and model metadata are
// refreshed idempotently, while defaults are only created when absent so later
// administrator choices survive restarts.
func bootstrapZhengxinFromEnv(ctx context.Context) error {
	apiKey := strings.TrimSpace(os.Getenv("NUWA_ZHENGXIN_API_KEY"))
	if apiKey == "" {
		return nil
	}

	providerName := zhengxinEnvOrDefault("NUWA_ZHENGXIN_PROVIDER_NAME", defaultZhengxinProviderName)
	baseURL := strings.TrimRight(zhengxinEnvOrDefault("NUWA_ZHENGXIN_BASE_URL", systemProviderBaseURL(model.ProviderTypeMuskLoveAI.String())), "/")
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("NUWA_ZHENGXIN_BASE_URL 需要填写不含凭证和查询参数的 HTTP(S) 接口地址")
	}
	if err := model.ValidateRelayBaseURL(baseURL); err != nil {
		return err
	}
	seeds := []zhengxinModelSeed{
		{
			name:         zhengxinEnvOrDefault("NUWA_ZHENGXIN_LLM_MODEL", "gpt-5.4-mini"),
			displayName:  "GPT-5.4 Mini",
			modelType:    "llm",
			vision:       true,
			functionCall: true,
			reasoning:    true,
			defaultKey:   model.DefaultKeyLLM,
		},
		{
			name:        zhengxinEnvOrDefault("NUWA_ZHENGXIN_FAST_MODEL", "gpt-4o-mini"),
			displayName: "GPT-4o Mini",
			modelType:   "llm",
			defaultKey:  model.DefaultKeyFast,
		},
		{
			name:        zhengxinEnvOrDefault("NUWA_ZHENGXIN_VISION_MODEL", "gpt-4o"),
			displayName: "GPT-4o Vision",
			modelType:   "llm",
			vision:      true,
			defaultKey:  model.DefaultKeyVision,
		},
		{
			name:        zhengxinEnvOrDefault("NUWA_ZHENGXIN_EMBEDDING_MODEL", "text-embedding-3-small"),
			displayName: "Text Embedding 3 Small",
			modelType:   "embedding",
			modalities:  "text",
			defaultKey:  model.DefaultKeyEmbedding,
		},
	}

	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		provider, err := upsertZhengxinProvider(tx, providerName, baseURL, apiKey)
		if err != nil {
			return err
		}
		for _, seed := range seeds {
			seededModel, err := upsertZhengxinModel(tx, provider.ID, seed)
			if err != nil {
				return err
			}
			if err := upsertZhengxinDefault(tx, seed.defaultKey, seededModel.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// 只操作预置服务商。名称可以重复或变更，不能据此将密钥写入自定义服务商。
func upsertZhengxinProvider(tx *gorm.DB, name, baseURL, apiKey string) (model.ModelProvider, error) {
	var provider model.ModelProvider
	kind := model.ProviderTypeMuskLoveAI.String()
	err := tx.Where("type = ? AND is_system = ?", kind, true).First(&provider).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return provider, err
	}
	if provider.ID == 0 {
		// 已有数据库不会自动添加此预置项，管理员显式设置了新密钥时才创建。
		provider = model.ModelProvider{
			Name: name, Type: kind, ApiKey: apiKey, BaseUrl: baseURL,
			Status: boolPtr(true), IsSystem: true,
		}
		err = tx.Create(&provider).Error
		return provider, err
	}
	// 密钥和目标地址始终一起写入，不沿用数据库中其他地址或其他服务商的密钥。
	err = tx.Model(&provider).Updates(map[string]any{
		"name": name, "base_url": baseURL, "api_key": apiKey, "status": true,
	}).Error
	return provider, err
}

func upsertZhengxinModel(tx *gorm.DB, providerID uint, seed zhengxinModelSeed) (model.Model, error) {
	var selected model.Model
	err := tx.Unscoped().
		Where("provider_id = ? AND name = ?", providerID, seed.name).
		First(&selected).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return selected, err
	}
	status := true
	vision := seed.vision
	functionCall := seed.functionCall
	reasoning := seed.reasoning
	if err == gorm.ErrRecordNotFound {
		selected = model.Model{
			ProviderId:   providerID,
			Name:         seed.name,
			DisplayName:  seed.displayName,
			ModelType:    seed.modelType,
			Status:       &status,
			Vision:       &vision,
			WebSearch:    boolPtr(false),
			FunctionCall: &functionCall,
			Reasoning:    &reasoning,
			Modalities:   seed.modalities,
		}
		err = tx.Create(&selected).Error
		return selected, err
	}
	err = tx.Unscoped().Model(&model.Model{}).
		Where("id = ?", selected.ID).
		Updates(map[string]any{
			"display_name":  seed.displayName,
			"model_type":    seed.modelType,
			"status":        true,
			"vision":        seed.vision,
			"function_call": seed.functionCall,
			"reasoning":     seed.reasoning,
			"modalities":    seed.modalities,
			"deleted_at":    nil,
		}).Error
	return selected, err
}

func upsertZhengxinDefault(tx *gorm.DB, key string, modelID uint) error {
	return tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "key"}}, DoNothing: true,
	}).Create(&model.ModelDefault{Key: key, ModelId: modelID}).Error
}

func zhengxinEnvOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
