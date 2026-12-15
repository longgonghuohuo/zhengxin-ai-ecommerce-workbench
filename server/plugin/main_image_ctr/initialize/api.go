package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var mainImageCTRAPIs = []systemModel.SysApi{
	{Path: "/mainImageCTR/getConfig", Description: "获取主图CTR诊断配置", ApiGroup: "主图CTR诊断", Method: "GET"},
	{Path: "/mainImageCTR/createTask", Description: "创建主图CTR诊断任务", ApiGroup: "主图CTR诊断", Method: "POST"},
	{Path: "/mainImageCTR/getTaskList", Description: "获取主图CTR诊断历史", ApiGroup: "主图CTR诊断", Method: "GET"},
	{Path: "/mainImageCTR/getTaskDetail", Description: "获取主图CTR诊断详情", ApiGroup: "主图CTR诊断", Method: "GET"},
	{Path: "/mainImageCTR/retryTask", Description: "重试主图CTR诊断任务", ApiGroup: "主图CTR诊断", Method: "POST"},
	{Path: "/mainImageCTR/deleteTask", Description: "删除主图CTR诊断任务", ApiGroup: "主图CTR诊断", Method: "DELETE"},
	{Path: "/mainImageCTR/createGeneration", Description: "创建主图优化生图任务", ApiGroup: "主图CTR诊断", Method: "POST"},
	{Path: "/mainImageCTR/retryGeneration", Description: "重试主图优化生图任务", ApiGroup: "主图CTR诊断", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(mainImageCTRAPIs...) }
