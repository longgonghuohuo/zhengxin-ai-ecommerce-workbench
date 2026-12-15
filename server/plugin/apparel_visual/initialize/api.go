package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var apparelVisualAPIs = []systemModel.SysApi{
	{Path: "/apparelVisual/getApparelOperationList", Description: "获取服饰原子操作清单", ApiGroup: "服饰饰品", Method: "GET"},
	{Path: "/apparelVisual/getApparelTaskList", Description: "获取服饰生图任务列表", ApiGroup: "服饰饰品", Method: "GET"},
	{Path: "/apparelVisual/findApparelTask", Description: "获取服饰生图任务详情", ApiGroup: "服饰饰品", Method: "GET"},
	{Path: "/apparelVisual/createApparelTask", Description: "创建服饰生图任务", ApiGroup: "服饰饰品", Method: "POST"},
	{Path: "/apparelVisual/retryApparelResult", Description: "重试服饰生图结果", ApiGroup: "服饰饰品", Method: "POST"},
	{Path: "/apparelVisual/cancelApparelTask", Description: "取消服饰生图任务", ApiGroup: "服饰饰品", Method: "POST"},
}

// Api 只把接口登记进 sys_apis，不发放权限；权限由 Casbin 单独发。
func Api(_ context.Context) { utils.RegisterApis(apparelVisualAPIs...) }
