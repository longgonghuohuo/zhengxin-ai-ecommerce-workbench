package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

const apiGroupName = "推广图裂变实验"

var promoImageExperimentAPIs = []systemModel.SysApi{
	{Path: "/promoImageExperiment/createProduct", Description: "创建产品事实", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/updateProduct", Description: "更新产品事实", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/findProduct", Description: "获取产品事实详情", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/getProductList", Description: "获取产品事实列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/createIntake", Description: "提交进料", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/findIntake", Description: "获取进料详情", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/getIntakeList", Description: "获取进料列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/confirmIntake", Description: "确认进料并入库", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/createExperiment", Description: "创建实验", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/updateExperiment", Description: "更新实验", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/findExperiment", Description: "获取实验详情", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/getExperimentList", Description: "获取实验列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/deleteExperiment", Description: "删除实验草稿", ApiGroup: apiGroupName, Method: "DELETE"},
	{Path: "/promoImageExperiment/checkExperimentPower", Description: "实验功效预检", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/settleExperiment", Description: "实验结单判定", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/createVariant", Description: "登记实验版本", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/deleteVariant", Description: "删除实验版本", ApiGroup: apiGroupName, Method: "DELETE"},
	{Path: "/promoImageExperiment/getVariantList", Description: "获取实验版本列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/fillVariantMetrics", Description: "回填真实数据", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/promoImageExperiment/getFissionTaskOptions", Description: "获取可导入的裂变任务", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/getFissionPlanOptions", Description: "获取可导入的裂变方案", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/promoImageExperiment/importFissionPlans", Description: "从裂变方案导入实验版本", ApiGroup: apiGroupName, Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(promoImageExperimentAPIs...) }
