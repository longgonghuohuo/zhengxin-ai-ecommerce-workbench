package service

// Service 是 task_monitor 插件的服务聚合入口。
var Service = new(service)

type service struct {
	Monitor     MonitorService
	Schedule    *ScheduleService
	AlertConfig *AlertConfigService
}

func init() {
	Service.Schedule = GetScheduleService()
	Service.AlertConfig = GetAlertConfigService()
}
