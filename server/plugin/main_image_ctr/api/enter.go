package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/service"

var (
	Api               = new(apiGroup)
	taskService       = service.Service.Task
	generationService = service.Service.Generation
)

type apiGroup struct {
	MainImageCTR MainImageCTRAPI
}
