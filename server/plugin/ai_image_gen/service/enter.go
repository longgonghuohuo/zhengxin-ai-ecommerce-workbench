package service

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
)

type ServiceGroup struct {
	AiImageService
	AiModelService
	AiVideoService
	PromptTemplateService
	PromptDictWordService
	PromptTranslateService
	MediaDriverService
	SubjectService
	SchemeService
}

var ServiceGroupApp = new(ServiceGroup)

// InitializeGeneratorFactory 创建空的图片/视频生成器工厂并装配到各 service。
// 具体模型由 plugin.go 里的 RegisterEnabledImage/VideoModels 从 model_manager(mm_model) 注册，
// 不再依赖本插件 config.yaml（模型/密钥统一在 model_manager）。
func InitializeGeneratorFactory() {
	factory := external_api.NewImageGeneratorFactory()
	vFactory := external_api.NewVideoGeneratorFactory()

	ServiceGroupApp.AiImageService.generatorFactory = factory
	ServiceGroupApp.AiModelService.generatorFactory = factory
	ServiceGroupApp.AiModelService.videoGeneratorFactory = vFactory
	ServiceGroupApp.AiVideoService.videoFactory = vFactory

	global.GVA_LOG.Info("媒体生成器工厂已初始化（空工厂，模型由 model_manager 注册）")
}
