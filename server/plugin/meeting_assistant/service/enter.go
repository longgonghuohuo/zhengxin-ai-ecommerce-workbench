package service

// Service meeting_assistant 插件的服务聚合入口。
var Service = &serviceGroup{
	MeetingMinutes: &MeetingMinutesService{},
	MeetingAgent:   &MeetingAgentService{},
}

type serviceGroup struct {
	MeetingMinutes *MeetingMinutesService
	MeetingAgent   *MeetingAgentService
}
