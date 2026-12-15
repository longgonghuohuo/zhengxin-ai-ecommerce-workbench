package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/service"

var (
	Api         = new(apiGroup)
	taskService = service.Service.Task
)

type apiGroup struct {
	DetailPageGenerator DetailPageGeneratorAPI
}
