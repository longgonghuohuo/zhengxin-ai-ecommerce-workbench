package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/api"

var (
	Router                  = new(routerGroup)
	viralVideoReplicatorAPI = api.Api.ViralVideoReplicator
)

type routerGroup struct {
	ViralVideoReplicator ViralVideoReplicatorRouter
}
