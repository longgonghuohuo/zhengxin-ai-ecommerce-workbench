package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/api"

var (
	Router                 = new(routerGroup)
	mainImageReplicatorAPI = api.Api.MainImageReplicator
)

type routerGroup struct {
	MainImageReplicator MainImageReplicatorRouter
}
