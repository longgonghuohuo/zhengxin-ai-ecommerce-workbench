package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/api"

var (
	Router               = new(routerGroup)
	apiCapabilityAsset   = api.Api.CapabilityAsset
	apiClientPlan        = api.Api.ClientPlan
	apiCapabilityInstall = api.Api.CapabilityInstall
)

type routerGroup struct {
	CapabilityLibrary CapabilityLibraryRouter
}
