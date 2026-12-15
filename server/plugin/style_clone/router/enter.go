package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/api"

var (
	Router        = new(routerGroup)
	styleCloneAPI = api.Api.StyleClone
)

type routerGroup struct {
	StyleClone StyleCloneRouter
}
