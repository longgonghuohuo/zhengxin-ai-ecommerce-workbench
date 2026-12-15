package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/api"

var (
	RouterGroupApp = new(RouterGroup)
	apiFeishu      = api.ApiGroupApp.Feishu
)

type RouterGroup struct{ Feishu feishu }