package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var visualShowcaseAPIs = []systemModel.SysApi{
	{Path: "/visualShowcase/getShowcaseList", Description: "读取效果案例", ApiGroup: "效果案例库", Method: "GET"},
	{Path: "/visualShowcase/getShowcaseAsset", Description: "读取案例图片", ApiGroup: "效果案例库", Method: "GET"},
	{Path: "/visualShowcase/createShowcase", Description: "登记效果案例", ApiGroup: "效果案例库", Method: "POST"},
	{Path: "/visualShowcase/updateShowcase", Description: "更新效果案例", ApiGroup: "效果案例库", Method: "POST"},
	{Path: "/visualShowcase/deleteShowcase", Description: "删除效果案例", ApiGroup: "效果案例库", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(visualShowcaseAPIs...) }
