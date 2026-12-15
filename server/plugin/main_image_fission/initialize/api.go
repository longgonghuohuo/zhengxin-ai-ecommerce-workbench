package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var mainImageFissionAPIs = []systemModel.SysApi{
	{Path: "/mainImageFission/getConfig", Description: "获取爆款主图裂变配置", ApiGroup: "爆款主图裂变", Method: "GET"},
	{Path: "/mainImageFission/createTask", Description: "创建爆款主图分析任务", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/getTaskList", Description: "获取爆款主图裂变历史", ApiGroup: "爆款主图裂变", Method: "GET"},
	{Path: "/mainImageFission/getTaskDetail", Description: "获取爆款主图裂变详情", ApiGroup: "爆款主图裂变", Method: "GET"},
	{Path: "/mainImageFission/createPlans", Description: "创建主图裂变方案", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/updatePlanBrief", Description: "更新主图方案简报", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/generatePlan", Description: "生成单个主图方案", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/generateAllPlans", Description: "批量生成主图方案", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/retryTask", Description: "重试失败主图任务", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/retryPlan", Description: "重试失败主图方案", ApiGroup: "爆款主图裂变", Method: "POST"},
	{Path: "/mainImageFission/deleteTask", Description: "删除爆款主图裂变任务", ApiGroup: "爆款主图裂变", Method: "DELETE"},
}

func Api(_ context.Context) { utils.RegisterApis(mainImageFissionAPIs...) }
