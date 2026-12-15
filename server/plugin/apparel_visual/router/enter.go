package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/api"

var (
	Router           = new(routerGroup)
	apparelVisualAPI = api.Api.ApparelVisual
)

type routerGroup struct {
	ApparelVisual ApparelVisualRouter
}
