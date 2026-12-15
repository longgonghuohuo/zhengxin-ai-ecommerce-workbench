package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		{Path: "/SSEMsg/createSSEMessage", Description: "新增消息体", ApiGroup: "消息推送", Method: "POST"},
		{Path: "/SSEMsg/deleteSSEMessage", Description: "删除消息体", ApiGroup: "消息推送", Method: "DELETE"},
		{Path: "/SSEMsg/deleteSSEMessageByIds", Description: "批量删除消息体", ApiGroup: "消息推送", Method: "DELETE"},
		{Path: "/SSEMsg/updateSSEMessage", Description: "更新消息体", ApiGroup: "消息推送", Method: "PUT"},
		{Path: "/SSEMsg/findSSEMessage", Description: "根据ID获取消息体", ApiGroup: "消息推送", Method: "GET"},
		{Path: "/SSEMsg/getSSEMessageList", Description: "获取消息体列表", ApiGroup: "消息推送", Method: "GET"},
		{Path: "/SSEMsg/getSSEMessageListAll", Description: "获取所有推送消息", ApiGroup: "消息推送", Method: "GET"},
		{Path: "/SSEMsg/markAsRead", Description: "标记消息已读", ApiGroup: "消息推送", Method: "PUT"},
		{Path: "/sse/connect", Description: "sse连接", ApiGroup: "消息推送", Method: "GET"},
		{Path: "/sse/status", Description: "sse连接状态", ApiGroup: "消息推送", Method: "GET"},
		{Path: "/sse/notification", Description: "通知消息", ApiGroup: "消息推送", Method: "POST"},
		{Path: "/sse/task-progress", Description: "进度消息", ApiGroup: "消息推送", Method: "POST"},
		{Path: "/SSEMsg/deleteSSEMessageAsAdmin", Description: "以管理员身份物理删除", ApiGroup: "消息推送", Method: "DELETE"},
		{Path: "/SSEMsg/deleteSSEMessageByIdsAsAdmin", Description: "以管理员身份批量删除", ApiGroup: "消息推送", Method: "DELETE"},
	}
	utils.RegisterApis(entities...)
}
