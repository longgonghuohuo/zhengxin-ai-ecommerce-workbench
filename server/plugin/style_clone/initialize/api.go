package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

const apiGroupName = "风格复制批量出图"

var styleCloneAPIs = []systemModel.SysApi{
	{Path: "/styleClone/getStylePresetList", Description: "获取官方风格预设", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/styleClone/analyzeReference", Description: "拆解参考图为风格维度表格", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/styleClone/analyzeProduct", Description: "识别产品品类与展示策略", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/styleClone/createStyleTable", Description: "保存风格表格到表格库", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/styleClone/getStyleTableList", Description: "获取风格表格库列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/styleClone/getStyleTable", Description: "获取单个风格表格", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/styleClone/deleteStyleTable", Description: "删除风格表格", ApiGroup: apiGroupName, Method: "DELETE"},
	{Path: "/styleClone/batchGenerate", Description: "按风格批量生成产品图", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/styleClone/getTaskStatus", Description: "查询出图任务进度", ApiGroup: apiGroupName, Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(styleCloneAPIs...) }
