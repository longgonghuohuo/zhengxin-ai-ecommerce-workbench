package service

var Service = new(service)

type service struct {
	ProviderService ProviderService
	ModelService    ModelService
	DefaultService  DefaultService
	AsrService      AsrService
	RerankService   RerankService
	DocParseService DocParseService
	OcrService      OcrService
}
