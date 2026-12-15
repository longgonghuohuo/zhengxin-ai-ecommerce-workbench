package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/service"

var (
	Api = new(apiGroup)

	productService    = &service.Service.ProductService
	intakeService     = &service.Service.IntakeService
	experimentService = &service.Service.ExperimentService
	variantService    = &service.Service.VariantService
)

type apiGroup struct {
	PromoImageExperiment PromoImageExperimentAPI
}
