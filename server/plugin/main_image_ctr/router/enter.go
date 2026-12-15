package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/api"

var (
	Router          = new(routerGroup)
	mainImageCTRAPI = api.Api.MainImageCTR
)

type routerGroup struct {
	MainImageCTR MainImageCTRRouter
}
