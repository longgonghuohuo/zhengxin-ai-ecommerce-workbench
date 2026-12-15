package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/api"

var Router = new(routerGroup)
var whiteBgAPI = api.Api.WhiteBg

type routerGroup struct{ WhiteBg WhiteBgRouter }
