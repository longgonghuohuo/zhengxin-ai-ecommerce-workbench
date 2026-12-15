package service

var Service = &serviceGroup{Task: &TaskService{}, Worker: &WorkerService{}}

type serviceGroup struct {
	Task   *TaskService
	Worker *WorkerService
}
