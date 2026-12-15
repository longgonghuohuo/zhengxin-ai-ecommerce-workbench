package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var viralVideoReplicatorAPIs = []systemModel.SysApi{
	{Path: "/viralVideoReplicator/getConfig", Description: "获取爆款短视频复刻配置", ApiGroup: "爆款短视频复刻", Method: "GET"},
	{Path: "/viralVideoReplicator/createTask", Description: "创建爆款短视频复刻计划", ApiGroup: "爆款短视频复刻", Method: "POST"},
	{Path: "/viralVideoReplicator/confirmTask", Description: "确认并生成爆款短视频", ApiGroup: "爆款短视频复刻", Method: "POST"},
	{Path: "/viralVideoReplicator/getTaskDetail", Description: "获取爆款短视频任务详情", ApiGroup: "爆款短视频复刻", Method: "GET"},
	{Path: "/viralVideoReplicator/getTaskList", Description: "获取爆款短视频任务历史", ApiGroup: "爆款短视频复刻", Method: "GET"},
	{Path: "/viralVideoReplicator/retryTask", Description: "重置失败的爆款短视频任务", ApiGroup: "爆款短视频复刻", Method: "POST"},
	{Path: "/viralVideoReplicator/deleteTask", Description: "删除爆款短视频任务", ApiGroup: "爆款短视频复刻", Method: "DELETE"},
}

func Api(_ context.Context) { utils.RegisterApis(viralVideoReplicatorAPIs...) }
