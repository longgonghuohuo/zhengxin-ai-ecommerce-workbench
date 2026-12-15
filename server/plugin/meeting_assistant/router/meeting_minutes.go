package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

// MeetingMinutesRouter 会议助理路由。
type MeetingMinutesRouter struct{}

// Init 注册会议助理路由：读操作不挂操作记录，写操作挂 middleware.OperationRecord()。
// getMeetingAgent 虽有「不存在则播种」的副作用，但语义是读取，归读组。
func (r *MeetingMinutesRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("meetingAssistant")
	{
		read.GET("getMeetingMinutesList", apiMeetingMinutes.GetMeetingMinutesList)
		read.GET("getMeetingMinutesDetail", apiMeetingMinutes.GetMeetingMinutesDetail)
		read.GET("getMeetingAgent", apiMeetingMinutes.GetMeetingAgent)
	}
	write := private.Group("meetingAssistant").Use(middleware.OperationRecord())
	{
		write.POST("createMeetingMinutes", apiMeetingMinutes.CreateMeetingMinutes)
		write.POST("updateMeetingMinutes", apiMeetingMinutes.UpdateMeetingMinutes)
		write.POST("deleteMeetingMinutes", apiMeetingMinutes.DeleteMeetingMinutes)
		write.POST("generateMeetingMinutes", apiMeetingMinutes.GenerateMeetingMinutes)
		write.POST("retryTranscribeMeeting", apiMeetingMinutes.RetryTranscribeMeeting)
		write.POST("markMeetingMinutesImported", apiMeetingMinutes.MarkMeetingMinutesImported)
	}
}
