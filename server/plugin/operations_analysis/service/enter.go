package service

var Service = new(serviceGroup)

type serviceGroup struct {
	Team  TeamService
	Share ShareService
}
