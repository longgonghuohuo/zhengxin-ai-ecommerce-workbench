package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/api"

var Router = new(routerGroup)
var showcaseAPI = api.Api.Showcase

type routerGroup struct{ Showcase ShowcaseRouter }
