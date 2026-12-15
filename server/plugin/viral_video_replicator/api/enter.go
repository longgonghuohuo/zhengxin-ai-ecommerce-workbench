package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/service"

var (
	Api         = new(apiGroup)
	taskService = service.Service.Task
)

type apiGroup struct {
	ViralVideoReplicator ViralVideoReplicatorAPI
}
