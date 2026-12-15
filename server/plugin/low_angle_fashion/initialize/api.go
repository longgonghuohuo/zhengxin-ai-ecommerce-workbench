package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var lowAngleFashionAPIs = []systemModel.SysApi{
	{Path: "/lowAngleFashion/getConfig", Description: "获取配置", ApiGroup: "低角度时尚广告照片", Method: "GET"},
	{Path: "/lowAngleFashion/createTask", Description: "生成低角度广告图", ApiGroup: "低角度时尚广告照片", Method: "POST"},
	{Path: "/lowAngleFashion/getTaskDetail", Description: "读取任务", ApiGroup: "低角度时尚广告照片", Method: "GET"},
	{Path: "/lowAngleFashion/getTaskList", Description: "读取历史", ApiGroup: "低角度时尚广告照片", Method: "GET"},
	{Path: "/lowAngleFashion/uploadProducts", Description: "上传商品图", ApiGroup: "低角度时尚广告照片", Method: "POST"},
	{Path: "/lowAngleFashion/getAsset", Description: "读取图片", ApiGroup: "低角度时尚广告照片", Method: "GET"},
	{Path: "/lowAngleFashion/publishShowcase", Description: "设为效果案例", ApiGroup: "低角度时尚广告照片", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(lowAngleFashionAPIs...) }
