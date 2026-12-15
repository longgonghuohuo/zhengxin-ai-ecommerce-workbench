package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/service"

var (
	ApiGroupApp    = new(ApiGroup)
	serviceFeishu  = service.ServiceGroupApp.Feishu
)

type ApiGroup struct{ Feishu feishu }