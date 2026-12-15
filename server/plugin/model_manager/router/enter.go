package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/api"

var (
	Router = new(router)

	apiProvider = api.Api.ProviderApi
	apiModel    = api.Api.ModelApi
	apiDefault  = api.Api.DefaultApi
	apiOcr      = api.Api.OcrApi
)

type router struct {
	ProviderRouter ProviderRouter
	ModelRouter    ModelRouter
	DefaultRouter  DefaultRouter
	OcrRouter      OcrRouter
}
