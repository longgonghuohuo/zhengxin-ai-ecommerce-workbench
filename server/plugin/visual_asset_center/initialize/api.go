package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var visualAssetAPIs = []systemModel.SysApi{
	{Path: "/visualAssetCenter/createProduct", Description: "创建视觉资产商品", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/updateProduct", Description: "更新视觉资产商品", ApiGroup: "企业视觉资产中心", Method: "PUT"},
	{Path: "/visualAssetCenter/deleteProduct", Description: "删除视觉资产商品", ApiGroup: "企业视觉资产中心", Method: "DELETE"},
	{Path: "/visualAssetCenter/getProductList", Description: "获取视觉资产商品列表", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/getProductDetail", Description: "获取视觉资产商品详情", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/createSKU", Description: "创建商品SKU", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/updateSKU", Description: "更新商品SKU", ApiGroup: "企业视觉资产中心", Method: "PUT"},
	{Path: "/visualAssetCenter/deleteSKU", Description: "删除商品SKU", ApiGroup: "企业视觉资产中心", Method: "DELETE"},
	{Path: "/visualAssetCenter/createSection", Description: "创建详情页区块", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/updateSection", Description: "更新详情页区块", ApiGroup: "企业视觉资产中心", Method: "PUT"},
	{Path: "/visualAssetCenter/deleteSection", Description: "删除详情页区块", ApiGroup: "企业视觉资产中心", Method: "DELETE"},
	{Path: "/visualAssetCenter/createAssetVersion", Description: "创建商品素材版本", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/getAssetVersionList", Description: "获取商品素材版本", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/setAssetVersionStatus", Description: "切换商品素材版本状态", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/deleteAssetVersion", Description: "删除商品素材版本", ApiGroup: "企业视觉资产中心", Method: "DELETE"},
	{Path: "/visualAssetCenter/createPublication", Description: "创建素材投放记录", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/getPublicationList", Description: "获取素材投放记录", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/deletePublication", Description: "删除素材投放记录", ApiGroup: "企业视觉资产中心", Method: "DELETE"},
	{Path: "/visualAssetCenter/importMetrics", Description: "导入素材经营指标", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/downloadMetricTemplate", Description: "下载经营指标模板", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/getClosedLoop", Description: "获取主图经营闭环", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/getDetailGenerationConfig", Description: "获取详情图生成配置", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/createDetailGeneration", Description: "创建详情图生成任务", ApiGroup: "企业视觉资产中心", Method: "POST"},
	{Path: "/visualAssetCenter/getDetailGenerationList", Description: "获取详情图生成任务", ApiGroup: "企业视觉资产中心", Method: "GET"},
	{Path: "/visualAssetCenter/retryDetailGeneration", Description: "重试详情图生成任务", ApiGroup: "企业视觉资产中心", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(visualAssetAPIs...) }
