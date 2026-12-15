package service

var Service = &serviceGroup{Task: &TaskService{}}

type serviceGroup struct {
	Task *TaskService
}
