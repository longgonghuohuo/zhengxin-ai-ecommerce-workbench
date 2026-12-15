package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/announcement/api"

var (
	Router  = new(router)
	apiInfo = api.Api.Info
)

type router struct{ Info info }
