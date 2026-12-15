package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

// MediaDriverService 媒体模型「消费方」：模型注册表在 model_manager 插件的 mm_model 表，
// 这里只负责读取 model_type=image 且启用的模型行，按「模型名」匹配 driver 并注册进生成器工厂。
type MediaDriverService struct{}

// buildImageGenerator 按模型名分发图片 driver（匹配不同供应商的调用逻辑）。
// provider 提供网关地址与密钥。
func buildImageGenerator(m *mmModel.Model) (external_api.ImageGenerator, error) {
	if m == nil {
		return nil, fmt.Errorf("图片模型为空")
	}
	if err := mmModel.CheckRelayUse(&m.Provider, "image"); err != nil {
		return nil, err
	}
	if m.Provider.Status == nil || !*m.Provider.Status {
		return nil, fmt.Errorf("图片模型服务商未启用: %s", m.Provider.Name)
	}
	if strings.TrimSpace(m.Provider.BaseUrl) == "" {
		return nil, fmt.Errorf("图片模型服务商 base_url 未配置: %s", m.Provider.Name)
	}
	if strings.TrimSpace(m.Provider.ApiKey) == "" {
		return nil, fmt.Errorf("图片模型服务商 api_key 未配置: %s", m.Provider.Name)
	}
	cfg := config.Config{ApiURL: m.Provider.BaseUrl, ApiKey: m.Provider.ApiKey}
	name := strings.ToLower(strings.TrimSpace(m.Name))
	switch {
	case name == "gpt-image-2":
		return external_api.NewGptImage2Generator(cfg, global.GVA_LOG), nil
	case name == "gpt-image-2.5-flare" || name == "gpt-image-2.5-sunburst":
		return external_api.NewGptImageGenerator(cfg, strings.TrimSpace(m.Name), global.GVA_LOG), nil
	case name == "gemini-3-pro-image-preview" || strings.Contains(name, "nano") || strings.Contains(name, "banana"):
		return external_api.NewNanoBananaProGenerator(cfg, global.GVA_LOG), nil
	case strings.Contains(name, "seedream"): // 兼容 model_manager 真实模型名(如 doubao-seedream-4-0-250828)
		return external_api.NewSeedream4Generator(cfg, m.Name, global.GVA_LOG), nil
	case strings.Contains(name, "gemini"):
		return external_api.NewGeminiGenerator(cfg, global.GVA_LOG), nil
	default:
		return nil, fmt.Errorf("未知的图片模型名，无法匹配 driver: %s", m.Name)
	}
}

// buildVideoGenerator 按 provider 协议 + 模型名分发视频 driver。
// provider 提供网关地址与密钥（model_manager 统一管理）。
func buildVideoGenerator(m *mmModel.Model) (external_api.VideoGenerator, error) {
	if err := mmModel.CheckRelayUse(&m.Provider, "video"); err != nil {
		return nil, err
	}
	name := strings.ToLower(strings.TrimSpace(m.Name))
	providerType := strings.ToLower(strings.TrimSpace(m.Provider.Type))
	kieCfg := external_api.KieVideoConfig{
		Host: strings.TrimRight(strings.TrimSpace(m.Provider.BaseUrl), "/"),
		Key:  strings.TrimSpace(m.Provider.ApiKey),
	}
	if providerType == "metaso_h3" {
		if strings.TrimSpace(m.Provider.BaseUrl) == "" {
			return nil, fmt.Errorf("秘塔 H3 provider base_url 未配置: %s", m.Provider.Name)
		}
		if strings.TrimSpace(m.Provider.ApiKey) == "" {
			return nil, fmt.Errorf("秘塔 H3 provider api_key 未配置: %s", m.Provider.Name)
		}
	}
	if providerType == "kie" {
		if kieCfg.Host == "" {
			return nil, fmt.Errorf("KIE provider base_url 未配置: %s", m.Provider.Name)
		}
		if kieCfg.Key == "" {
			return nil, fmt.Errorf("KIE provider api_key 未配置: %s", m.Provider.Name)
		}
	}
	switch {
	case providerType == "kie" && strings.Contains(name, "sora"):
		return external_api.NewKieStoryboardVideoGenerator(kieCfg, m.Name, "sora-2-pro-storyboard", global.GVA_LOG), nil
	case providerType == "kie": // veo3 / veo3_fast 等走 KIE veo 协议，remoteModel 直接用模型名
		return external_api.NewKieVeoVideoGenerator(kieCfg, m.Name, m.Name, global.GVA_LOG), nil
	case providerType == "volcengine" && strings.Contains(name, "seedance"): // 火山 ark Seedance
		arkCfg := config.Config{ApiURL: m.Provider.BaseUrl, ApiKey: m.Provider.ApiKey}
		return external_api.NewSeedanceVideoGenerator(arkCfg, m.Name, global.GVA_LOG), nil
	case providerType == "metaso_h3" && name == "minimax-h3":
		return external_api.NewMetasoH3VideoGenerator(external_api.MetasoH3VideoConfig{
			Host: m.Provider.BaseUrl,
			Key:  m.Provider.ApiKey,
		}, m.Name, global.GVA_LOG), nil
	case providerType == "grok" || strings.Contains(name, "grok-imagine"):
		// xAI 官方视频格式(Grok Imagine)。按模型名也认一次：同一批网关(openlux 等)既转 new-api 协议
		// 又转 xAI 官方协议，只看 provider.type 会把挂在通用网关下的 grok 模型错分给 new-api driver。
		return external_api.NewXaiVideoGenerator(external_api.XaiVideoConfig{
			Host: m.Provider.BaseUrl,
			Key:  m.Provider.ApiKey,
		}, m.Name, m.Name, global.GVA_LOG), nil
	case providerType == mmModel.ProviderTypeMuskLoveAI.String() || providerType == "openai" || providerType == "newapi" || providerType == "openai-compatible":
		// new-api 系聚合网关(maxforai 等)：OpenAI 风格的简化视频接口，
		// image/video 两个顶层参考素材字段 ⇒ 图 + 参考视频直接生视频。
		// 本地登记名直接当网关模型名用(在 model_manager 里按网关的叫法登记，如 seedance2.0pro-480)。
		return external_api.NewNewApiVideoGenerator(external_api.NewApiVideoConfig{
			Host: m.Provider.BaseUrl,
			Key:  m.Provider.ApiKey,
		}, m.Name, m.Name, global.GVA_LOG), nil
	default:
		return nil, fmt.Errorf("暂不支持的视频模型/协议: %s (provider=%s)", m.Name, m.Provider.Type)
	}
}

// RegisterEnabledVideoModels 读取 model_manager(mm_model) 中启用的视频模型，注册进视频生成器工厂。
// 与图片一致：注册表在 model_manager，本插件按 provider 协议匹配 driver 并用其网关凭证。
func (s *MediaDriverService) RegisterEnabledVideoModels() {
	factory := ServiceGroupApp.AiVideoService.videoFactory
	if factory == nil {
		return
	}

	var list []mmModel.Model
	if err := global.GVA_DB.
		Preload("Provider").
		Where("model_type = ? AND status = ?", "video", true).
		Find(&list).Error; err != nil {
		global.GVA_LOG.Warn("加载视频模型失败", zap.Error(err))
		return
	}
	if len(list) == 0 {
		// 无 video 模型：保留 config.yaml 注册的生成器，不清空。
		return
	}
	factory.Reset()
	registered := 0
	for i := range list {
		m := &list[i]
		gen, err := buildVideoGenerator(m)
		if err != nil {
			global.GVA_LOG.Warn("注册视频模型失败", zap.String("name", m.Name), zap.Error(err))
			continue
		}
		factory.Register(gen) // 以模型名为键
		registered++
	}
	global.GVA_LOG.Info("已按 model_manager(mm_model) 注册视频生成器", zap.Int("count", registered))
}

// RegisterEnabledImageModels 读取 model_manager(mm_model) 中启用的图片模型，注册进图片生成器工厂。
// Gorm 迁移之后调用；若无图片模型则不 Reset，保留 config.yaml 注册的生成器。
func (s *MediaDriverService) RegisterEnabledImageModels() {
	factory := ServiceGroupApp.AiImageService.generatorFactory
	if factory == nil {
		return
	}

	var list []mmModel.Model
	if err := global.GVA_DB.
		Preload("Provider").
		Where("model_type = ? AND status = ?", "image", true).
		Find(&list).Error; err != nil {
		global.GVA_LOG.Warn("加载图片模型失败", zap.Error(err))
		return
	}
	if len(list) == 0 {
		// 无 image 模型：保留 config.yaml 注册的生成器，不清空。
		return
	}
	// 默认模型优先注册为旧客户端按名称查询时的兼容别名；新客户端始终按唯一 ID 路由。
	var defaultModel mmModel.ModelDefault
	if err := global.GVA_DB.Where("key = ?", mmModel.DefaultKeyImage).First(&defaultModel).Error; err != nil {
		global.GVA_LOG.Warn("加载默认图片模型失败，将按模型 ID 建立兼容别名", zap.Error(err))
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].ID == defaultModel.ModelId {
			return true
		}
		if list[j].ID == defaultModel.ModelId {
			return false
		}
		return list[i].ID < list[j].ID
	})

	factory.Reset()
	registered := 0
	for i := range list {
		m := &list[i]
		gen, err := buildImageGenerator(m)
		if err != nil {
			global.GVA_LOG.Warn("注册图片模型失败", zap.String("name", m.Name), zap.Error(err))
			continue
		}
		factory.RegisterModel(m.ID, m.Name, gen)
		registered++
	}
	global.GVA_LOG.Info("已按 model_manager(mm_model) 注册图片生成器", zap.Int("count", registered))
}
