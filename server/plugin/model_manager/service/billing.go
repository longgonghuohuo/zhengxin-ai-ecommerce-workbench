package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

// centsPerYuan 1 元 = 100 分（人民币结算，全仓统一）。
const centsPerYuan = 100.0

// providerMultiplier 服务商计费倍率（<=0 兜底 1.0）。
func providerMultiplier(p model.ModelProvider) float64 {
	if p.BillingMultiplier <= 0 {
		return model.DefaultBillingMultiplier
	}
	return p.BillingMultiplier
}

// yuanToPoints 元 → 分（人民币）：截断取整；成本>0 时最少 1 分；成本<=0 返回 0（免费/未配价）。
// 保留函数名以减少调用点破坏；返回值语义为「分」。
func yuanToPoints(yuan float64) int {
	if yuan <= 0 {
		return 0
	}
	cents := int(yuan * centsPerYuan)
	if cents < 1 {
		cents = 1
	}
	return cents
}

// cachedInputRatio 缓存命中输入价倍率（<=0 兜底 1.0 = 不打折，防误配 0 变免费）。
func cachedInputRatio(mdl model.Model) float64 {
	if mdl.CachedInputRatio <= 0 {
		return 1.0
	}
	return mdl.CachedInputRatio
}

// LLMCostForModel 按**指定模型**算一次 LLM 调用的应扣金额（分）+ 拿到该模型名，
// 用于对话计费（agent 绑定的模型，不是默认模型）。输入/输出 token 分别按 InputPrice/OutputPrice × 倍率；
// cachedTokens 为 promptTokens 中缓存命中的部分，按 InputPrice × CachedInputRatio 打折计价。
// 未配价(0)则返回 0 不扣。
func LLMCostForModel(mdl model.Model, promptTokens, completionTokens, cachedTokens int) (cents int, modelName string) {
	// 缓存命中数不可信时夹回 [0, promptTokens]（上游 usage 口径异常不至于算出负价）
	if cachedTokens < 0 {
		cachedTokens = 0
	}
	if cachedTokens > promptTokens {
		cachedTokens = promptTokens
	}
	inputYuan := (float64(promptTokens-cachedTokens) + float64(cachedTokens)*cachedInputRatio(mdl)) * mdl.InputPrice
	yuan := (inputYuan + float64(completionTokens)*mdl.OutputPrice) /
		1_000_000 * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), mdl.Name
}

// LLMPoints 按真实 token 计 LLM 调用应扣积分（输入/输出分开 × 服务商倍率）。
// 取默认 LLM 模型的单价；未配价(0)则返回 0 不扣。
func LLMPoints(ctx context.Context, promptTokens, completionTokens int) (int, error) {
	mdl, err := Service.DefaultService.GetDefaultLLM(ctx)
	if err != nil {
		return 0, err
	}
	yuan := (float64(promptTokens)*mdl.InputPrice + float64(completionTokens)*mdl.OutputPrice) /
		1_000_000 * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), nil
}

// EmbeddingPoints 按 token(可估算) 计嵌入应扣积分（用输入价 × 倍率）。
func EmbeddingPoints(ctx context.Context, tokens int) (int, error) {
	mdl, err := Service.DefaultService.GetDefaultEmbedding(ctx)
	if err != nil {
		return 0, err
	}
	yuan := float64(tokens) * mdl.InputPrice / 1_000_000 * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), nil
}

// ASRPoints 按音频时长(秒)计 ASR 应扣积分（元/小时 × 倍率）。
func ASRPoints(ctx context.Context, durationSec int) (int, error) {
	return ASRPointsForModel(ctx, 0, durationSec)
}

// ASRPointsForModel 按实际使用的 ASR 模型计费。modelID=0 时仅为兼容历史调用，回退默认 ASR；
// 招聘录音等允许用户选模型的路径必须传入 modelID，避免“调用 A、按默认 B 扣费”。
func ASRPointsForModel(ctx context.Context, modelID uint, durationSec int) (int, error) {
	var (
		mdl model.Model
		err error
	)
	if modelID > 0 {
		mdl, err = Service.ModelService.GetModel(ctx, modelID)
	} else {
		mdl, err = Service.DefaultService.GetDefault(ctx, model.DefaultKeyASR)
	}
	if err != nil {
		return 0, err
	}
	if mdl.ModelType != model.DefaultKeyModelType[model.DefaultKeyASR] {
		return 0, fmt.Errorf("模型 %d 不是语音识别模型", mdl.ID)
	}
	yuan := float64(durationSec) / 3600.0 * mdl.HourPrice * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), nil
}

// mediaModel 按模型名解析媒体模型(含 Provider 倍率)；查不到则回退到该类型默认模型(defaultKey)。
// 媒体生成由 ai_image_gen 自有 driver 跑，模型名可能与 mm_model catalog 不完全一致，故需回退兜底。
func mediaModel(ctx context.Context, modelName, defaultKey string) (model.Model, error) {
	var m model.Model
	if modelName != "" {
		err := global.GVA_DB.WithContext(ctx).Where("name = ?", modelName).First(&m).Error
		if err == nil {
			var p model.ModelProvider
			if global.GVA_DB.WithContext(ctx).Where("id = ?", m.ProviderId).First(&p).Error == nil {
				m.Provider = p
			}
			return m, nil
		}
	}
	// 名称未命中 catalog：回退到该类型默认模型的价
	return Service.DefaultService.GetDefault(ctx, defaultKey)
}

// ImagePoints 按生成张数计图片应扣积分（元/张 × 倍率）。modelName 查不到则按默认图片模型价。
func ImagePoints(ctx context.Context, modelName string, count int) (int, error) {
	return ImagePointsForModel(ctx, 0, modelName, count)
}

// ImagePointsForModel 优先按实际模型 ID 计费，备用 Provider 路由后不会误用同名主模型的倍率。
func ImagePointsForModel(ctx context.Context, modelID uint, modelName string, count int) (int, error) {
	if count <= 0 {
		count = 1
	}
	var (
		mdl model.Model
		err error
	)
	if modelID > 0 {
		mdl, err = Service.ModelService.GetModel(ctx, modelID)
	} else {
		mdl, err = mediaModel(ctx, modelName, model.DefaultKeyImage)
	}
	if err != nil {
		return 0, err
	}
	yuan := float64(count) * mdl.ImagePrice * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), nil
}

var videoResolutionMultiplier = map[string]float64{
	"480p":  0.45,
	"720p":  1,
	"1080p": 2.25,
	"4K":    9,
}

// videoResolutionFactor 将分辨率折算为相对 720p 的倍率；空值和历史未知值按 720p 兼容。
func videoResolutionFactor(resolution string) float64 {
	r := strings.TrimSpace(resolution)
	if r == "" {
		return 1
	}
	if strings.EqualFold(r, "4k") {
		r = "4K"
	} else {
		r = strings.ToLower(r)
	}
	if factor, ok := videoResolutionMultiplier[r]; ok {
		return factor
	}
	// 未知非空档位按 720p 计费兜底，但必须留痕：归一化侧加档而这里漏改就是无声错账。
	zap.L().Warn("未知视频分辨率档位，按 720p 基准计费", zap.String("resolution", resolution))
	return 1
}

// videoModelResolutionFactor 允许按模型覆盖清晰度倍率。MiniMax H3 以
// 768P 为基准秒价，2K 使用 2 倍算力倍率。
func videoModelResolutionFactor(modelName, resolution string) float64 {
	if strings.EqualFold(strings.TrimSpace(modelName), "MiniMax-H3") {
		if strings.EqualFold(strings.TrimSpace(resolution), "2K") {
			return 2
		}
		return 1
	}
	return videoResolutionFactor(resolution)
}

func videoPointsForModel(mdl model.Model, durationSec int, resolution string) int {
	if durationSec <= 0 {
		durationSec = 1
	}
	multiplier := providerMultiplier(mdl.Provider)
	if strings.EqualFold(strings.TrimSpace(mdl.Name), "MiniMax-H3") {
		// 企业官网对 H3 采用确认后的固定用户售价，不叠加服务商渠道倍率。
		multiplier = 1
	}
	yuan := float64(durationSec) * mdl.SecondPrice * videoModelResolutionFactor(mdl.Name, resolution) * multiplier
	return yuanToPoints(yuan)
}

// VideoPoints 按时长计应扣积分（模型元/秒 × 模型对应的分辨率倍率 × 服务商倍率）。
// MiniMax H3 的 768P/2K 分别按 1/2 倍计费且不叠加服务商倍率；其他视频模型维持相对 720p 的倍率。
// modelName 查不到则按默认视频模型价。
func VideoPoints(ctx context.Context, modelName string, durationSec int, resolution string) (int, error) {
	mdl, err := mediaModel(ctx, modelName, model.DefaultKeyVideo)
	if err != nil {
		return 0, err
	}
	return videoPointsForModel(mdl, durationSec, resolution), nil
}

// DocParsePoints 按解析页数计文档解析应扣积分（元/页 × 倍率）。
//
// 单价随「默认文档解析服务」走：换服务商(火山 0.02 / 阿里云 0.02 / TextIn 0.045)时
// 用户侧单价自动跟着成本变，倍率在服务商上配（默认 2 倍）。
// 未配置默认文档解析服务时返回 0，由调用方决定是否放行。
func DocParsePoints(ctx context.Context, pages int) (int, error) {
	if pages <= 0 {
		return 0, nil
	}
	mdl, err := Service.DefaultService.GetDefaultDocParse(ctx)
	if err != nil {
		return 0, err
	}
	yuan := float64(pages) * mdl.PagePrice * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), nil
}

// DigitalHumanCost 按数字人时长(秒)算应扣金额（分）+ 模型名。
// 取「默认数字人模型」(DefaultKeyDigitalHuman) 的每秒价 × 服务商倍率；未配则返回 0 不扣。
func DigitalHumanCost(ctx context.Context, durationSec int) (cents int, modelName string) {
	if durationSec <= 0 {
		return 0, ""
	}
	mdl, err := Service.DefaultService.GetDefault(ctx, model.DefaultKeyDigitalHuman)
	if err != nil {
		return 0, ""
	}
	yuan := float64(durationSec) * mdl.SecondPrice * providerMultiplier(mdl.Provider)
	return yuanToPoints(yuan), mdl.Name
}
