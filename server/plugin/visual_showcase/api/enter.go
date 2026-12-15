package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_showcase/service"

var Api = new(apiGroup)
var showcaseService = &service.Service.Showcase

type apiGroup struct{ Showcase ShowcaseAPI }
