package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/api"

var (
	Router                 = new(routerGroup)
	detailPageGeneratorAPI = api.Api.DetailPageGenerator
)

type routerGroup struct {
	DetailPageGenerator DetailPageGeneratorRouter
}
