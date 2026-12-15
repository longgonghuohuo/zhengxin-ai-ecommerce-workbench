package router

import api "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/api"

var (
	Router = new(routerGroup)

	promoImageExperimentAPI = &api.Api.PromoImageExperiment
)

type routerGroup struct {
	PromoImageExperiment PromoImageExperimentRouter
}
