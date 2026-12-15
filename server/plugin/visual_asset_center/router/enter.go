package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/api"

var (
	Router         = new(routerGroup)
	visualAssetAPI = api.Api.VisualAsset
)

type routerGroup struct {
	VisualAsset VisualAssetRouter
}
