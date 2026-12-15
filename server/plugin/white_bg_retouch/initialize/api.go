package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var whiteBgRetouchAPIs = []systemModel.SysApi{
	{Path: "/whiteBgRetouch/getConfig", Description: "获取配置", ApiGroup: "精修白底图", Method: "GET"},
	{Path: "/whiteBgRetouch/createTask", Description: "生成白底精修图", ApiGroup: "精修白底图", Method: "POST"},
	{Path: "/whiteBgRetouch/getTaskDetail", Description: "读取任务", ApiGroup: "精修白底图", Method: "GET"},
	{Path: "/whiteBgRetouch/getTaskList", Description: "读取历史", ApiGroup: "精修白底图", Method: "GET"},
	{Path: "/whiteBgRetouch/uploadProducts", Description: "上传商品图", ApiGroup: "精修白底图", Method: "POST"},
	{Path: "/whiteBgRetouch/getAsset", Description: "读取图片", ApiGroup: "精修白底图", Method: "GET"},
	{Path: "/whiteBgRetouch/publishShowcase", Description: "设为效果案例", ApiGroup: "精修白底图", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(whiteBgRetouchAPIs...) }
