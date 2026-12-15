package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var amazonMainImageAPIs = []systemModel.SysApi{
	{Path: "/amazonMainImage/getConfig", Description: "获取亚马逊主图配置", ApiGroup: "亚马逊主图生成器", Method: "GET"},
	{Path: "/amazonMainImage/createTask", Description: "创建亚马逊7图任务", ApiGroup: "亚马逊主图生成器", Method: "POST"},
	{Path: "/amazonMainImage/getTaskDetail", Description: "获取亚马逊主图任务详情", ApiGroup: "亚马逊主图生成器", Method: "GET"},
	{Path: "/amazonMainImage/getTaskList", Description: "获取亚马逊主图历史", ApiGroup: "亚马逊主图生成器", Method: "GET"},
	{Path: "/amazonMainImage/retryTask", Description: "重试亚马逊主图任务", ApiGroup: "亚马逊主图生成器", Method: "POST"},
	{Path: "/amazonMainImage/retryResult", Description: "重做单张亚马逊图片", ApiGroup: "亚马逊主图生成器", Method: "POST"},
	{Path: "/amazonMainImage/deleteTask", Description: "删除亚马逊主图任务", ApiGroup: "亚马逊主图生成器", Method: "DELETE"},
}

func Api(_ context.Context) { utils.RegisterApis(amazonMainImageAPIs...) }
