package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var detailPageGeneratorAPIs = []systemModel.SysApi{
	{Path: "/detailPageGenerator/getConfig", Description: "获取详情页生成器配置", ApiGroup: "详情页生成器", Method: "GET"},
	{Path: "/detailPageGenerator/createTask", Description: "创建详情页生成任务", ApiGroup: "详情页生成器", Method: "POST"},
	{Path: "/detailPageGenerator/getTaskDetail", Description: "获取详情页生成任务详情", ApiGroup: "详情页生成器", Method: "GET"},
	{Path: "/detailPageGenerator/getTaskList", Description: "获取详情页生成任务列表", ApiGroup: "详情页生成器", Method: "GET"},
	{Path: "/detailPageGenerator/retryTask", Description: "重试详情页生成任务", ApiGroup: "详情页生成器", Method: "POST"},
	{Path: "/detailPageGenerator/retryResult", Description: "重试单张详情图", ApiGroup: "详情页生成器", Method: "POST"},
	{Path: "/detailPageGenerator/generateSellingPoints", Description: "AI帮写商品卖点", ApiGroup: "详情页生成器", Method: "POST"},
	{Path: "/detailPageGenerator/deleteTask", Description: "删除详情页生成任务", ApiGroup: "详情页生成器", Method: "DELETE"},
}

func Api(_ context.Context) { utils.RegisterApis(detailPageGeneratorAPIs...) }
