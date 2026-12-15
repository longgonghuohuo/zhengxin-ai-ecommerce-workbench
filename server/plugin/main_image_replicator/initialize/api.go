package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var mainImageReplicatorAPIs = []systemModel.SysApi{
	{Path: "/mainImageReplicator/getConfig", Description: "获取主图视觉复刻配置", ApiGroup: "主图视觉复刻", Method: "GET"},
	{Path: "/mainImageReplicator/createTask", Description: "创建主图视觉复刻任务", ApiGroup: "主图视觉复刻", Method: "POST"},
	{Path: "/mainImageReplicator/getTaskDetail", Description: "获取主图视觉复刻任务详情", ApiGroup: "主图视觉复刻", Method: "GET"},
	{Path: "/mainImageReplicator/getTaskList", Description: "获取主图视觉复刻历史", ApiGroup: "主图视觉复刻", Method: "GET"},
	{Path: "/mainImageReplicator/retryTask", Description: "重试主图视觉复刻任务", ApiGroup: "主图视觉复刻", Method: "POST"},
	{Path: "/mainImageReplicator/deleteTask", Description: "删除主图视觉复刻任务", ApiGroup: "主图视觉复刻", Method: "DELETE"},
}

func Api(_ context.Context) { utils.RegisterApis(mainImageReplicatorAPIs...) }
