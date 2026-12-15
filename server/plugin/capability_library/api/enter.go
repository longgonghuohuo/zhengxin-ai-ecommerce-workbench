package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/service"

var (
	Api                      = new(apiGroup)
	capabilityAssetService   = service.Service.CapabilityAsset
	clientPlanService        = service.Service.ClientPlan
	capabilityInstallService = service.Service.CapabilityInstall
)

type apiGroup struct {
	CapabilityAsset   CapabilityAssetApi
	ClientPlan        ClientPlanApi
	CapabilityInstall CapabilityInstallApi
}
