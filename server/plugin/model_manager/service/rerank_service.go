package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
	"go.uber.org/zap"
)

// RerankService resolves and calls the configured default rerank model.
type RerankService struct{}

var unsupportedRerankWarnings sync.Map

// RerankIfConfigured returns applied=false when no default rerank model exists.
func (RerankService) RerankIfConfigured(
	ctx context.Context,
	query string,
	documents []external_api.RerankDocument,
) (scores []float64, applied bool, err error) {
	var defaultConfig model.ModelDefault
	result := global.GVA_DB.WithContext(ctx).
		Where("\"key\" = ?", model.DefaultKeyRerank).
		Limit(1).
		Find(&defaultConfig)
	if result.Error != nil {
		return nil, false, fmt.Errorf("查询默认重排模型失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, false, nil
	}

	selected, err := (&DefaultService{}).GetDefault(ctx, model.DefaultKeyRerank)
	if err != nil {
		return nil, true, fmt.Errorf("默认重排模型不可用: %w", err)
	}
	providerType := strings.TrimSpace(selected.Provider.Type)
	if providerType != external_api.ProviderTypeVolcengineRerank {
		// Existing deployments may already point the dormant rerank default at
		// another provider. Preserve the pre-integration retrieval behavior until
		// that provider has a real runtime client instead of breaking searches.
		warningKey := providerType + "/" + selected.Name
		if _, loaded := unsupportedRerankWarnings.LoadOrStore(warningKey, struct{}{}); !loaded {
			zap.L().Warn(
				"默认重排服务商尚未接入运行时，保持原检索顺序",
				zap.String("providerType", providerType),
				zap.String("model", selected.Name),
			)
		}
		return nil, false, nil
	}

	client := external_api.NewVikingDBRerankClient(
		selected.Provider.BaseUrl,
		selected.Provider.ApiKey,
		selected.Provider.ApiSecret,
		selected.Name,
	)
	scores, err = client.Rerank(ctx, query, documents)
	if err != nil {
		return nil, true, fmt.Errorf(
			"默认重排模型 %s/%s 调用失败: %w",
			providerType,
			selected.Name,
			err,
		)
	}
	return scores, true, nil
}
