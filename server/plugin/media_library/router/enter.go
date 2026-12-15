package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/api"

var (
	Router          = new(routerGroup)
	mediaLibraryAPI = api.Api.MediaLibrary
)

type routerGroup struct {
	MediaLibrary MediaLibraryRouter
}
