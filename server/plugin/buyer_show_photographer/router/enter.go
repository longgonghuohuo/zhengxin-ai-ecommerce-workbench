package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/api"

var (
	Router                   = new(routerGroup)
	buyerShowPhotographerAPI = api.Api.BuyerShowPhotographer
)

type routerGroup struct {
	BuyerShowPhotographer BuyerShowPhotographerRouter
}
