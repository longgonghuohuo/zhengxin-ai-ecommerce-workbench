package service

import (
	"errors"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model/request"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CollectionService struct{}

// AddAssetsToCollection 把素材加入素材集,素材集与素材都必须属于当前组织;已在集内的静默跳过。
func (s *CollectionService) AddAssetsToCollection(req modelRequest.AssetCollectionRequest, orgID uint) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("数据库未初始化")
	}
	if orgID == 0 || req.CollectionID == 0 || len(req.AssetIDs) == 0 {
		return fmt.Errorf("素材集或素材参数无效")
	}
	var collection model.MediaCollection
	scopeIDs := companyScopeIDs(orgID)
	if err := global.GVA_DB.Where("id = ? AND org_id IN ?", req.CollectionID, scopeIDs).First(&collection).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("素材集不存在或无权访问: id=%d", req.CollectionID)
		}
		return fmt.Errorf("查询素材集失败: %w", err)
	}
	var assetCount int64
	if err := global.GVA_DB.Model(&model.MediaAsset{}).
		Where("id IN ? AND org_id IN ?", req.AssetIDs, scopeIDs).Count(&assetCount).Error; err != nil {
		return fmt.Errorf("校验素材归属失败: %w", err)
	}
	if assetCount != int64(len(req.AssetIDs)) {
		return fmt.Errorf("存在不属于当前组织的素材,拒绝入集")
	}
	rows := make([]model.MediaCollectionAsset, 0, len(req.AssetIDs))
	for _, assetID := range req.AssetIDs {
		rows = append(rows, model.MediaCollectionAsset{CollectionID: req.CollectionID, AssetID: assetID})
	}
	if err := global.GVA_DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error; err != nil {
		return fmt.Errorf("素材入集失败: %w", err)
	}
	return nil
}
