package service

var Service = &serviceGroup{
	Analyze: &AnalyzeService{},
	Preset:  &StylePresetService{},
	Product: &ProductAnalyzeService{},
	Table:   &StyleTableService{},
	Batch:   &BatchService{},
	Task:    &TaskStatusService{},
}

type serviceGroup struct {
	Preset  *StylePresetService
	Analyze *AnalyzeService
	Product *ProductAnalyzeService
	Table   *StyleTableService
	Batch   *BatchService
	Task    *TaskStatusService
}
