package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/service"

var (
	Api                   = new(apiGroup)
	meetingMinutesService = service.Service.MeetingMinutes
	meetingAgentService   = service.Service.MeetingAgent
)

type apiGroup struct {
	MeetingMinutes MeetingMinutesApi
}
