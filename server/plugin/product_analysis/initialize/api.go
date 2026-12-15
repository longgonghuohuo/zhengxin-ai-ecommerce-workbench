package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var productAnalysisAPIs = []systemModel.SysApi{
	{Path: "/productAnalysis/getConfig", Description: "获取产品分析助手配置", ApiGroup: "产品分析助手", Method: "GET"},
	{Path: "/productAnalysis/getKnowledgeBaseOptions", Description: "获取产品分析可选知识库", ApiGroup: "产品分析助手", Method: "GET"},
	{Path: "/productAnalysis/downloadUsageGuide", Description: "下载产品分析助手使用说明", ApiGroup: "产品分析助手", Method: "GET"},
	{Path: "/productAnalysis/analyze", Description: "执行产品资料分析", ApiGroup: "产品分析助手", Method: "POST"},
	{Path: "/productAnalysis/analyzeNeigong", Description: "执行内功问诊分析", ApiGroup: "产品分析助手", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(productAnalysisAPIs...) }
