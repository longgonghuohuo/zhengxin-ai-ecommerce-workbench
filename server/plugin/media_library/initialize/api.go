package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var mediaLibraryAPIs = []systemModel.SysApi{
	{Path: "/mediaLibrary/uploadAssets", Description: "上传素材库图片", ApiGroup: "素材库", Method: "POST"},
	{Path: "/mediaLibrary/getAssetList", Description: "获取素材库列表", ApiGroup: "素材库", Method: "GET"},
	{Path: "/mediaLibrary/previewAsset", Description: "预览素材库图片", ApiGroup: "素材库", Method: "GET"},
}

func Api(_ context.Context) { utils.RegisterApis(mediaLibraryAPIs...) }
