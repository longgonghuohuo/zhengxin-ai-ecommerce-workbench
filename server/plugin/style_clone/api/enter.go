package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/service"

var (
	Api            = new(apiGroup)
	analyzeService = service.Service.Analyze
	productService = service.Service.Product
	tableService   = service.Service.Table
	batchService   = service.Service.Batch
	taskService    = service.Service.Task
	presetService  = service.Service.Preset
)

type apiGroup struct {
	StyleClone StyleCloneAPI
}
