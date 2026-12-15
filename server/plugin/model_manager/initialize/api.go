package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var apiEntities = []model.SysApi{
	// ==================== 服务商相关API ====================
	{Path: "/MM/provider/create", Description: "创建服务商", ApiGroup: "模型管理-服务商", Method: "POST"},
	{Path: "/MM/provider/update", Description: "更新服务商", ApiGroup: "模型管理-服务商", Method: "PUT"},
	{Path: "/MM/provider/delete", Description: "删除服务商", ApiGroup: "模型管理-服务商", Method: "DELETE"},
	{Path: "/MM/provider/check", Description: "检测服务商连接", ApiGroup: "模型管理-服务商", Method: "POST"},
	{Path: "/MM/provider/find", Description: "获取服务商详情", ApiGroup: "模型管理-服务商", Method: "GET"},
	{Path: "/MM/provider/list", Description: "获取服务商列表", ApiGroup: "模型管理-服务商", Method: "GET"},
	{Path: "/MM/provider/balance", Description: "查询服务商账户余额", ApiGroup: "模型管理-服务商", Method: "GET"},

	// ==================== 模型相关API ====================
	{Path: "/MM/model/create", Description: "创建模型", ApiGroup: "模型管理-模型", Method: "POST"},
	{Path: "/MM/model/update", Description: "更新模型", ApiGroup: "模型管理-模型", Method: "PUT"},
	{Path: "/MM/model/setTypeStatus", Description: "按模型类型批量启停", ApiGroup: "模型管理-模型", Method: "PUT"},
	{Path: "/MM/model/delete", Description: "删除模型", ApiGroup: "模型管理-模型", Method: "DELETE"},
	{Path: "/MM/model/list", Description: "获取模型列表", ApiGroup: "模型管理-模型", Method: "GET"},
	{Path: "/MM/model/test", Description: "测试模型可用性", ApiGroup: "模型管理-模型", Method: "GET"},
	{Path: "/MM/model/all", Description: "获取所有启用模型", ApiGroup: "模型管理-模型", Method: "GET"},

	// ==================== 默认配置相关API ====================
	{Path: "/MM/default/set", Description: "设置默认模型", ApiGroup: "模型管理-默认配置", Method: "POST"},
	{Path: "/MM/default/list", Description: "获取默认配置", ApiGroup: "模型管理-默认配置", Method: "GET"},

	// ==================== 图片识别(OCR)相关API ====================
	{Path: "/MM/ocr/recognizeImage", Description: "图片识别(OCR)", ApiGroup: "模型管理-图片识别", Method: "POST"},
}

func Api(ctx context.Context) {
	utils.RegisterApis(apiEntities...)
}
