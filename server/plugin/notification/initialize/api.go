package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	_ = ctx
	entities := []model.SysApi{
		// 通知渠道相关 API
		{Path: "/notification/listChannels", Description: "获取通知渠道列表", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notification/createChannel", Description: "创建通知渠道", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notification/updateChannel", Description: "更新通知渠道", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notification/deleteChannel", Description: "删除通知渠道", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notification/toggleChannel", Description: "启停通知渠道", ApiGroup: "通知中心", Method: "POST"},

		// 通知发送相关 API
		{Path: "/notification/testSend", Description: "发送测试消息", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notification/sendNotification", Description: "手动发送通知", ApiGroup: "通知中心", Method: "POST"},

		// 通知记录相关 API
		{Path: "/notification/listLogs", Description: "分页获取通知记录", ApiGroup: "通知中心", Method: "GET"},
	}

	utils.RegisterApis(entities...)
}
