package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/service"

var (
	Api         = new(apiGroup)
	taskService = service.Service.Task
)

type apiGroup struct {
	MainImageReplicator MainImageReplicatorAPI
}
