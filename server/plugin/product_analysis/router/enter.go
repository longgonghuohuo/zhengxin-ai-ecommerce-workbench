package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/api"

var (
	Router             = new(routerGroup)
	productAnalysisAPI = api.Api.ProductAnalysis
)

type routerGroup struct {
	ProductAnalysis ProductAnalysisRouter
}
