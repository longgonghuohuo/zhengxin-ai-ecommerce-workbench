package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var skuImageGeneratorAPIs = []systemModel.SysApi{
	{Path: "/skuImageGenerator/getConfig", Description: "获取配置", ApiGroup: "SKU图生成", Method: "GET"},
	{Path: "/skuImageGenerator/createTask", Description: "生成SKU图", ApiGroup: "SKU图生成", Method: "POST"},
	{Path: "/skuImageGenerator/getTaskDetail", Description: "读取任务", ApiGroup: "SKU图生成", Method: "GET"},
	{Path: "/skuImageGenerator/getTaskList", Description: "读取历史", ApiGroup: "SKU图生成", Method: "GET"},
	{Path: "/skuImageGenerator/uploadProducts", Description: "上传产品图", ApiGroup: "SKU图生成", Method: "POST"},
	{Path: "/skuImageGenerator/getAsset", Description: "读取SKU图片", ApiGroup: "SKU图生成", Method: "GET"},
}

func Api(_ context.Context) { utils.RegisterApis(skuImageGeneratorAPIs...) }
