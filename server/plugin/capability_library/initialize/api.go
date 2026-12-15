package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var capabilityLibraryAPIs = []systemModel.SysApi{
	{Path: "/capabilityLibrary/createCapabilityAsset", Description: "创建能力资产", ApiGroup: "智能体能力库", Method: "POST"},
	{Path: "/capabilityLibrary/updateCapabilityAsset", Description: "更新能力资产", ApiGroup: "智能体能力库", Method: "PUT"},
	{Path: "/capabilityLibrary/deleteCapabilityAsset", Description: "删除能力资产", ApiGroup: "智能体能力库", Method: "DELETE"},
	{Path: "/capabilityLibrary/findCapabilityAsset", Description: "获取能力资产详情", ApiGroup: "智能体能力库", Method: "GET"},
	{Path: "/capabilityLibrary/getCapabilityAssetList", Description: "获取能力资产列表", ApiGroup: "智能体能力库", Method: "GET"},
	{Path: "/capabilityLibrary/getCapabilityFilters", Description: "获取能力筛选项", ApiGroup: "智能体能力库", Method: "GET"},
	// 「能力库货架」独立分组：角色管理按组勾选时不会顺带放出含母版正文/内部备注的管理端接口（红线）
	{Path: "/capabilityLibrary/getCapabilityInstallCatalog", Description: "获取脱敏安装目录", ApiGroup: "能力库货架", Method: "GET"},
	{Path: "/capabilityLibrary/installCapabilityAsset", Description: "安装能力资产到当前组织", ApiGroup: "能力库货架", Method: "POST"},
	{Path: "/capabilityLibrary/getCapabilityInstallModules", Description: "获取安装目录业务模块列表", ApiGroup: "能力库货架", Method: "GET"},
	{Path: "/capabilityLibrary/importCapabilityAssets", Description: "导入能力资产", ApiGroup: "智能体能力库", Method: "POST"},
	{Path: "/capabilityLibrary/createClientPlan", Description: "创建客户方案", ApiGroup: "智能体能力库", Method: "POST"},
	{Path: "/capabilityLibrary/updateClientPlan", Description: "更新客户方案", ApiGroup: "智能体能力库", Method: "PUT"},
	{Path: "/capabilityLibrary/deleteClientPlan", Description: "删除客户方案", ApiGroup: "智能体能力库", Method: "DELETE"},
	{Path: "/capabilityLibrary/findClientPlan", Description: "获取客户方案详情", ApiGroup: "智能体能力库", Method: "GET"},
	{Path: "/capabilityLibrary/getClientPlanList", Description: "获取客户方案列表", ApiGroup: "智能体能力库", Method: "GET"},
}

func Api(_ context.Context) { utils.RegisterApis(capabilityLibraryAPIs...) }
