package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const sellingPointsMaxOutputTokens = 1200

type sellingPointsUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

// Vision token usage depends on image content. Reserve the configured context
// ceiling instead of inventing an image-token estimate; settle actual usage and
// refund the difference before returning the draft. Missing paid-model limits
// fail closed, while manual copy and image generation remain available.
func sellingPointsBudget(m mmModel.Model) (int, error) {
	if m.InputPrice < 0 || m.OutputPrice < 0 {
		return 0, fmt.Errorf("视觉模型价格不能为负数")
	}
	if m.InputPrice == 0 && m.OutputPrice == 0 {
		return 0, nil
	}
	if m.ContextWindow <= 0 {
		return 0, fmt.Errorf("请在模型管理中配置视觉模型的上下文窗口，以便预留 AI 帮写费用；也可手动填写卖点")
	}
	points, _ := mmService.LLMCostForModel(m, m.ContextWindow, sellingPointsMaxOutputTokens, 0)
	// Configured cache pricing may include a surcharge; reserve the larger bound.
	cachedPoints, _ := mmService.LLMCostForModel(m, m.ContextWindow, sellingPointsMaxOutputTokens, m.ContextWindow)
	if cachedPoints > points {
		points = cachedPoints
	}
	return points, nil
}

func sellingPointsActualCost(m mmModel.Model, usage *sellingPointsUsage) (int, error) {
	if m.InputPrice == 0 && m.OutputPrice == 0 {
		return 0, nil
	}
	if usage == nil || usage.PromptTokens <= 0 || usage.CompletionTokens <= 0 || usage.PromptTokens > m.ContextWindow || usage.CompletionTokens > sellingPointsMaxOutputTokens || usage.PromptTokensDetails.CachedTokens < 0 || usage.PromptTokensDetails.CachedTokens > usage.PromptTokens {
		return 0, fmt.Errorf("视觉模型未返回有效用量或超过配置上限，本次未交付文案；请管理员核对模型计费配置")
	}
	points, _ := mmService.LLMCostForModel(m, usage.PromptTokens, usage.CompletionTokens, usage.PromptTokensDetails.CachedTokens)
	return points, nil
}

func reserveSellingPoints(ctx context.Context, actor Actor, m mmModel.Model) (string, error) {
	points, err := sellingPointsBudget(m)
	if err != nil {
		return "", err
	}
	key := "selling_points:" + uuid.NewString()
	if err := orgService.ReserveAITextPoints(ctx, actor.CompanyID, actor.UserID, key, key, m.Name, points); err != nil {
		return "", err
	}
	return key, nil
}

func settleSellingPoints(ctx context.Context, actor Actor, key string, m mmModel.Model, usage *sellingPointsUsage) error {
	points, err := sellingPointsActualCost(m, usage)
	if err != nil {
		notifyTaskFailure("AI帮写计费用量异常", fmt.Sprintf("orgID=%d attempt=%s modelID=%d error=%s", actor.CompanyID, key, m.ID, err), "selling-points-usage:"+key)
		return err
	}
	input, output := 0, 0
	if usage != nil {
		input, output = usage.PromptTokens, usage.CompletionTokens
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return orgService.SettleAIPointsAmount(tx, actor.CompanyID, key, points, input, output)
	})
}

func releaseSellingPoints(actor Actor, key string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := orgService.RefundAIPoints(ctx, actor.CompanyID, key); err != nil {
		global.GVA_LOG.Error("AI帮写费用退回失败，需要对账", zap.String("attemptKey", key), zap.Uint("orgID", actor.CompanyID), zap.Error(err))
		go func() {
			if _, sendErr := notify.Send(notify.SendInput{Title: "AI帮写费用需要对账", Content: fmt.Sprintf("orgID=%d attempt=%s error=%s", actor.CompanyID, key, err), Level: notify.LevelError, DedupKey: "selling-points-billing:" + key, DedupWindowSec: 600}); sendErr != nil {
				global.GVA_LOG.Error("AI帮写对账告警发送失败", zap.String("attemptKey", key), zap.Error(sendErr))
			}
		}()
	}
}
