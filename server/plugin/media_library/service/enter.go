package service

var Service = &serviceGroup{
	Asset:      &AssetService{},
	Collection: &CollectionService{},
}

type serviceGroup struct {
	Asset      *AssetService
	Collection *CollectionService
}
