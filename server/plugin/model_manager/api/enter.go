package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"

var (
	Api = new(api)

	serviceProvider = service.Service.ProviderService
	serviceModel    = service.Service.ModelService
	serviceDefault  = service.Service.DefaultService
)

type api struct {
	ProviderApi ProviderApi
	ModelApi    ModelApi
	DefaultApi  DefaultApi
	OcrApi      OcrApi
}
