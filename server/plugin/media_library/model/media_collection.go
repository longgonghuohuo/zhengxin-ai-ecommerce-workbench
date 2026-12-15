package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// MediaCollection 素材集(按组织隔离,名称不做唯一约束,创建方自行加锁防并发重复)。
type MediaCollection struct {
	global.GVA_MODEL
	OrgID       *uint  `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	OwnerID     uint   `json:"ownerId" gorm:"column:owner_id;not null;comment:创建用户ID"`
	Name        string `json:"name" gorm:"column:name;size:255;not null;index;comment:素材集名称"`
	Description string `json:"description" gorm:"column:description;size:1000;comment:描述"`
	SortOrder   int    `json:"sortOrder" gorm:"column:sort_order;default:0;comment:排序权重"`
}

func (MediaCollection) TableName() string { return "media_collections" }

// MediaCollectionAsset 素材集与素材的关联行。
type MediaCollectionAsset struct {
	global.GVA_MODEL
	CollectionID uint `json:"collectionId" gorm:"column:collection_id;not null;index;uniqueIndex:idx_media_collection_asset;comment:素材集ID"`
	AssetID      uint `json:"assetId" gorm:"column:asset_id;not null;index;uniqueIndex:idx_media_collection_asset;comment:素材ID"`
}

func (MediaCollectionAsset) TableName() string { return "media_collection_assets" }
