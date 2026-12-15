package request

import commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type AssetListSearch struct {
	commonRequest.PageInfo
	ProcessingStatus string `json:"processingStatus" form:"processingStatus" binding:"omitempty,oneof=ready failed"`
}

type AssetCollectionRequest struct {
	CollectionID uint   `json:"collectionId" binding:"required,gt=0"`
	AssetIDs     []uint `json:"assetIds" binding:"required,min=1,dive,gt=0"`
}
