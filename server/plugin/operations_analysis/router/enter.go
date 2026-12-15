package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/api"

var Router = new(routerGroup)

type routerGroup struct{ Team TeamRouter }

var teamApi = &api.Api.Team
var shareApi = &api.Api.Share
