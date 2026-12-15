package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/white_bg_retouch/service"

var Api = new(apiGroup)
var taskService = &service.Service.Task

type apiGroup struct{ WhiteBg WhiteBgAPI }
