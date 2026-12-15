package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/api"

var (
	Router            = new(routerGroup)
	apiMeetingMinutes = api.Api.MeetingMinutes
)

type routerGroup struct {
	MeetingMinutes MeetingMinutesRouter
}
