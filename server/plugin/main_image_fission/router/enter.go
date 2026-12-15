package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/api"

var (
	Router              = new(routerGroup)
	mainImageFissionAPI = api.Api.MainImageFission
)

type routerGroup struct {
	MainImageFission MainImageFissionRouter
}
