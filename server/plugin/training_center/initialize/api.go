package initialize

import (
	"context"

	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func trainingCenterAPIs() []systemmodel.SysApi {
	return []systemmodel.SysApi{
		{Path: "/trainingCenter/getCourseList", Description: "获取培训课程目录", ApiGroup: "培训中心", Method: "GET"},
		{Path: "/trainingCenter/getCourse", Description: "获取培训课程文字稿", ApiGroup: "培训中心", Method: "GET"},
		{Path: "/trainingCenter/exportAllTranscripts", Description: "导出全部培训课程文稿", ApiGroup: "培训中心", Method: "GET"},
	}
}

func Api(_ context.Context) {
	utils.RegisterApis(trainingCenterAPIs()...)
}
