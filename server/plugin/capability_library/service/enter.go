package service

// Service is the capability_library service group.
var Service = &serviceGroup{
	CapabilityAsset:   &CapabilityAssetService{},
	ClientPlan:        &ClientPlanService{},
	CapabilityInstall: &CapabilityInstallService{},
}

type serviceGroup struct {
	CapabilityAsset   *CapabilityAssetService
	ClientPlan        *ClientPlanService
	CapabilityInstall *CapabilityInstallService
}
