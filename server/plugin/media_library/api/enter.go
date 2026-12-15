package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"

var (
	Api          = new(apiGroup)
	assetService = service.Service.Asset
)

type apiGroup struct {
	MediaLibrary MediaLibraryAPI
}
