package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/api"

var (
	Router             = new(routerGroup)
	amazonMainImageAPI = api.Api.AmazonMainImage
)

type routerGroup struct {
	AmazonMainImage AmazonMainImageRouter
}
