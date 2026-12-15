package service

// ServiceGroup 是本插件所有 Service 的出口，避免调用方逐个引用具体类型。
type ServiceGroup struct {
	ProductService
	IntakeService
	ExperimentService
	VariantService
}

var Service = new(ServiceGroup)
