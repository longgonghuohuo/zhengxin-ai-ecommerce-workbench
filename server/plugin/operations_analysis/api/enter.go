package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/service"

var Api = new(apiGroup)

type apiGroup struct {
	Team  TeamApi
	Share ShareApi
}

var teamService = &service.Service.Team
var shareService = &service.Service.Share
