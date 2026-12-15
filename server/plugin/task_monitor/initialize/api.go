package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	_ = ctx
	entities := []model.SysApi{
		// 队列/任务监控 - 读操作
		{Path: "/taskMonitor/getQueueOverview", Description: "获取队列总览", ApiGroup: "任务监控", Method: "GET"},
		{Path: "/taskMonitor/listTasks", Description: "按队列+状态分页查询任务", ApiGroup: "任务监控", Method: "GET"},
		{Path: "/taskMonitor/getTaskDetail", Description: "获取任务详情", ApiGroup: "任务监控", Method: "GET"},
		{Path: "/taskMonitor/listTaskTypes", Description: "获取task type注册元数据", ApiGroup: "任务监控", Method: "GET"},
		{Path: "/taskMonitor/listServers", Description: "获取worker服务存活列表", ApiGroup: "任务监控", Method: "GET"},

		// 任务操作 - 写操作
		{Path: "/taskMonitor/runTask", Description: "重跑任务", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/deleteTask", Description: "删除任务", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/archiveTask", Description: "归档任务", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/cancelTask", Description: "取消运行中任务", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/batchTaskAction", Description: "批量任务操作", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/pauseQueue", Description: "暂停队列", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/unpauseQueue", Description: "恢复队列", ApiGroup: "任务监控", Method: "POST"},
		{Path: "/taskMonitor/enqueueNow", Description: "立即入队一次任务", ApiGroup: "任务监控", Method: "POST"},

		// 定时任务管理 - 读操作
		{Path: "/taskMonitor/listScheduledTasks", Description: "获取定时任务列表", ApiGroup: "任务监控-定时任务", Method: "GET"},
		{Path: "/taskMonitor/listSchedulerEntries", Description: "获取运行中的全部定时任务", ApiGroup: "任务监控-定时任务", Method: "GET"},

		// 定时任务管理 - 写操作
		{Path: "/taskMonitor/createScheduledTask", Description: "创建定时任务", ApiGroup: "任务监控-定时任务", Method: "POST"},
		{Path: "/taskMonitor/updateScheduledTask", Description: "更新定时任务", ApiGroup: "任务监控-定时任务", Method: "POST"},
		{Path: "/taskMonitor/deleteScheduledTask", Description: "删除定时任务", ApiGroup: "任务监控-定时任务", Method: "POST"},
		{Path: "/taskMonitor/toggleScheduledTask", Description: "启停定时任务", ApiGroup: "任务监控-定时任务", Method: "POST"},
		{Path: "/taskMonitor/clearTaskError", Description: "清除任务报错记录", ApiGroup: "任务监控-定时任务", Method: "POST"},

		// 告警设置相关API
		{Path: "/taskMonitor/getAlertConfig", Description: "获取告警配置", ApiGroup: "任务监控-告警设置", Method: "GET"},
		{Path: "/taskMonitor/listNotificationChannels", Description: "获取告警渠道列表", ApiGroup: "任务监控-告警设置", Method: "GET"},
		{Path: "/taskMonitor/updateAlertConfig", Description: "更新告警配置", ApiGroup: "任务监控-告警设置", Method: "POST"},
	}

	utils.RegisterApis(entities...)
}
