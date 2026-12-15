package service

import (
	"sort"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"go.uber.org/zap"
)

type AiModelService struct {
	generatorFactory      *external_api.ImageGeneratorFactory
	videoGeneratorFactory *external_api.VideoGeneratorFactory
}

// 获取模型
func (s *AiModelService) GetSupportedModels() []response.SupportedModel {
	if s.generatorFactory == nil {
		global.GVA_LOG.Error("generatorFactory 为 nil!")
		return []response.SupportedModel{}
	}
	if global.GVA_DB != nil {
		var registered []mmModel.Model
		err := global.GVA_DB.Preload("Provider").
			Where("model_type = ? AND status = ?", mmModel.DefaultKeyImage, true).
			Order("id ASC").Find(&registered).Error
		if err == nil && len(registered) > 0 {
			var defaultModel mmModel.ModelDefault
			if defaultErr := global.GVA_DB.Where("key = ?", mmModel.DefaultKeyImage).First(&defaultModel).Error; defaultErr != nil {
				global.GVA_LOG.Debug("加载默认图片模型用于排序失败", zap.Error(defaultErr))
			}
			sort.SliceStable(registered, func(i, j int) bool {
				return registered[i].ID == defaultModel.ModelId && registered[j].ID != defaultModel.ModelId
			})
			models := make([]response.SupportedModel, 0, len(registered))
			for i := range registered {
				m := &registered[i]
				if _, ok := s.generatorFactory.GetGeneratorFor(m.ID, m.Name); !ok {
					continue
				}
				displayName := m.DisplayName
				if displayName == "" {
					displayName = s.getDisplayName(m.Name)
				}
				providerName := m.Provider.Name
				if providerName == "" {
					providerName = s.getProvider(m.Name)
				}
				models = append(models, response.SupportedModel{
					ID:          m.ID,
					ProviderID:  m.ProviderId,
					Name:        m.Name,
					DisplayName: displayName,
					Provider:    providerName,
					Enabled:     true,
					Actions:     []string{model.ActionGenerate, model.ActionEdit},
				})
			}
			return models
		}
		if err != nil {
			global.GVA_LOG.Warn("加载 model_manager 图片模型列表失败，将使用兼容配置", zap.Error(err))
		}
	}

	// 兼容尚未迁移到 model_manager 的旧配置。
	generators := s.generatorFactory.GetAllGenerators()

	// 必须用非 nil 切片：nil slice 经 json.Marshal 会序列化成 null，
	// 前端列表接口拿到 null 后 .map 直接崩(Cannot read properties of null)。
	models := make([]response.SupportedModel, 0, len(generators))
	names := make([]string, 0, len(generators))
	for name := range generators {
		names = append(names, name)
	}
	sort.Strings(names)

	meta := s.mmModelMetaMap()
	for _, name := range names {
		models = append(models, response.SupportedModel{
			Name:        name,
			DisplayName: s.resolveDisplayName(name, meta),
			Provider:    s.resolveProvider(name, meta),
			Enabled:     true,
			Actions:     []string{model.ActionGenerate, model.ActionEdit},
		})
	}

	return models
}

func (s *AiModelService) GetSupportedVideoModels() []response.SupportedModel {
	if s.videoGeneratorFactory == nil {
		global.GVA_LOG.Warn("videoGeneratorFactory 为 nil!")
		return []response.SupportedModel{}
	}
	generators := s.videoGeneratorFactory.GetAllGenerators()
	// 同上:非 nil 切片,避免空列表被序列化成 null 导致前端 .map 崩溃。
	models := make([]response.SupportedModel, 0, len(generators))
	names := make([]string, 0, len(generators))
	for name := range generators {
		names = append(names, name)
	}
	sort.Strings(names)

	meta := s.mmModelMetaMap()
	for _, name := range names {
		models = append(models, response.SupportedModel{
			Name:        name,
			DisplayName: s.resolveDisplayName(name, meta),
			Provider:    s.resolveProvider(name, meta),
			Enabled:     true,
			Actions:     []string{model.ActionGenerate},
		})
	}
	return models
}

// resolveDisplayName / resolveProvider：model_manager 登记值优先，缺失时才回落硬编码表。
func (s *AiModelService) resolveDisplayName(name string, meta map[string]mmModelMeta) string {
	if m, ok := meta[name]; ok && m.display != "" {
		return m.display
	}
	return s.getDisplayName(name)
}

func (s *AiModelService) resolveProvider(name string, meta map[string]mmModelMeta) string {
	if m, ok := meta[name]; ok && m.provider != "" {
		return m.provider
	}
	return s.getProvider(name)
}

// mmModelMeta model_manager 里登记的展示名/厂商名。
// 模型注册表早已搬到 model_manager，展示名却还留在下面的硬编码表里，
// 于是新登记的模型在前端下拉里只能显示裸模型名 + provider "Unknown"。
// 这里一次查库建 map，让 model_manager 成为展示名的第一来源，硬编码表退化为兜底。
type mmModelMeta struct{ display, provider string }

func (s *AiModelService) mmModelMetaMap() map[string]mmModelMeta {
	out := map[string]mmModelMeta{}
	if global.GVA_DB == nil {
		return out
	}
	var rows []struct {
		Name         string
		DisplayName  string
		ProviderName string
	}
	if err := global.GVA_DB.Table("mm_model m").
		Select("m.name AS name, m.display_name AS display_name, p.name AS provider_name").
		Joins("LEFT JOIN mm_provider p ON p.id = m.provider_id AND p.deleted_at IS NULL").
		Where("m.deleted_at IS NULL").
		Scan(&rows).Error; err != nil {
		return out
	}
	for _, r := range rows {
		out[r.Name] = mmModelMeta{display: r.DisplayName, provider: r.ProviderName}
	}
	return out
}

func (s *AiModelService) getDisplayName(name string) string {
	displayNames := map[string]string{
		"seedream4":                  "Seedream 4",
		"gemini-3-pro-image-preview": "Gemini 3 Pro Image",
		"gpt-image-2":                "GPT Image 2",
		"sora-2":                     "Sora 2 Storyboard",
		"veo3_fast":                  "Veo 3 Fast",
		"veo3":                       "Veo 3",
	}

	if display, ok := displayNames[name]; ok {
		return display
	}
	return name
}

func (s *AiModelService) getProvider(name string) string {
	providers := map[string]string{
		"seedream4":                  "NewAPI",
		"gemini-3-pro-image-preview": "Google",
		"gpt-image-2":                "OpenAI",
		"sora-2":                     "KIE",
		"veo3_fast":                  "KIE",
		"veo3":                       "KIE",
	}

	if provider, ok := providers[name]; ok {
		return provider
	}
	return "Unknown"
}
