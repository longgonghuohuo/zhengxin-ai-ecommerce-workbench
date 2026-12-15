package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/task_monitor/service"

var (
	Api                = new(api)
	monitorService     = &service.Service.Monitor
	scheduleService    = service.Service.Schedule
	alertConfigService = service.Service.AlertConfig
)

type api struct {
	Monitor     MonitorApi
	Schedule    ScheduleApi
	AlertConfig AlertConfigApi
}
