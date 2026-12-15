package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/announcement/service"

var (
	Api         = new(api)
	serviceInfo = service.Service.Info
)

type api struct{ Info info }
