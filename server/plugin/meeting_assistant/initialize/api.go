package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

// meetingAssistantAPIs 接口登记总表：casbin.go 据此一一对应发放 888 授权，两处永远同源。
var meetingAssistantAPIs = []systemModel.SysApi{
	// 读操作
	{Path: "/meetingAssistant/getMeetingMinutesList", Description: "获取会议纪要列表", ApiGroup: "会议助理", Method: "GET"},
	{Path: "/meetingAssistant/getMeetingMinutesDetail", Description: "获取会议纪要详情", ApiGroup: "会议助理", Method: "GET"},
	{Path: "/meetingAssistant/getMeetingAgent", Description: "获取会议助理智能体", ApiGroup: "会议助理", Method: "GET"},

	// 写操作
	{Path: "/meetingAssistant/createMeetingMinutes", Description: "创建会议纪要记录", ApiGroup: "会议助理", Method: "POST"},
	{Path: "/meetingAssistant/updateMeetingMinutes", Description: "更新会议纪要", ApiGroup: "会议助理", Method: "POST"},
	{Path: "/meetingAssistant/deleteMeetingMinutes", Description: "删除会议纪要", ApiGroup: "会议助理", Method: "POST"},
	{Path: "/meetingAssistant/generateMeetingMinutes", Description: "发起纪要生成", ApiGroup: "会议助理", Method: "POST"},
	{Path: "/meetingAssistant/retryTranscribeMeeting", Description: "重试转写", ApiGroup: "会议助理", Method: "POST"},
	{Path: "/meetingAssistant/markMeetingMinutesImported", Description: "标记已导入知识库", ApiGroup: "会议助理", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(meetingAssistantAPIs...) }
