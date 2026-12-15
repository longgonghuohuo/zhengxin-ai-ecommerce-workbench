package service

var Service = &serviceGroup{
	Product:      &ProductService{},
	AssetVersion: &AssetVersionService{},
	Publication:  &PublicationService{},
	Metric:       &MetricService{},
	Generation:   &DetailGenerationService{},
}

type serviceGroup struct {
	Product      *ProductService
	AssetVersion *AssetVersionService
	Publication  *PublicationService
	Metric       *MetricService
	Generation   *DetailGenerationService
}
