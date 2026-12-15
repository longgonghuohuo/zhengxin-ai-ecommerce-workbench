package service

var Service = &serviceGroup{
	Task:       &TaskService{},
	Analyzer:   &AnalyzerService{},
	Generation: &GenerationService{},
}

type serviceGroup struct {
	Task       *TaskService
	Analyzer   *AnalyzerService
	Generation *GenerationService
}
