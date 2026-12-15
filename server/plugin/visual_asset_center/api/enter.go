package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/service"

var (
	Api                 = new(apiGroup)
	productService      = service.Service.Product
	assetVersionService = service.Service.AssetVersion
	publicationService  = service.Service.Publication
	metricService       = service.Service.Metric
	generationService   = service.Service.Generation
)

type apiGroup struct {
	VisualAsset VisualAssetAPI
}
