package request

import (
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// InstallCatalogSearch 安装目录查询（脱敏目录：只出白名单字段）。
type InstallCatalogSearch struct {
	common.PageInfo
	Keyword        string `json:"keyword" form:"keyword"`               // 名称/问题/场景 模糊
	AssetType      string `json:"assetType" form:"assetType"`           // agent / skill，空=全部
	BusinessModule string `json:"businessModule" form:"businessModule"` // 业务模块，空=全部
}

// InstallCapabilityAsset 安装一项能力资产到当前登录组织。
type InstallCapabilityAsset struct {
	AssetUUID string `json:"assetUUID" form:"assetUUID" binding:"required"`
}
