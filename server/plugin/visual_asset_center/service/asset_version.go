package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	mediaModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/model"
	mediaService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/media_library/service"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
	vacResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AssetVersionService struct{}

func (s *AssetVersionService) CreateAssetVersion(ctx context.Context, req vacRequest.CreateAssetVersionRequest, actor Actor) (*vacModel.AssetVersion, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	product, err := Service.Product.findProduct(ctx, req.ProductID, actor)
	if err != nil {
		return nil, err
	}
	if err := s.validateScope(ctx, req, actor); err != nil {
		return nil, err
	}
	if _, err := mediaService.Service.Asset.FindAsset(req.MediaAssetID, actor.CompanyID); err != nil {
		return nil, fmt.Errorf("素材不存在或不属于当前公司: %w", err)
	}
	version := vacModel.AssetVersion{
		OrgID: uintPointer(actor.CompanyID), SourceOrgID: uintPointer(actor.SourceOrgID), ProductID: product.ID,
		SKUID: req.SKUID, SectionID: req.SectionID, MediaAssetID: req.MediaAssetID, OwnerID: actor.UserID,
		AssetType: req.AssetType, Status: vacModel.VersionStatusDraft, ParentVersionID: req.ParentVersionID,
		Source: req.Source, Title: trimText(req.Title, 255), Note: trimText(req.Note, 2000),
	}
	if version.Source == "" {
		version.Source = vacModel.AssetSourceUpload
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", product.ID, actor.CompanyID).First(&vacModel.Product{}).Error; err != nil {
			return fmt.Errorf("锁定商品失败: %w", err)
		}
		if req.ParentVersionID != nil {
			var parent vacModel.AssetVersion
			if err := tx.Where("id = ? AND org_id = ? AND product_id = ?", *req.ParentVersionID, actor.CompanyID, product.ID).First(&parent).Error; err != nil {
				return fmt.Errorf("来源版本不存在或不属于当前商品: %w", err)
			}
		}
		scope := versionScope(tx.Model(&vacModel.AssetVersion{}), actor.CompanyID, product.ID, req.SKUID, req.SectionID, req.AssetType)
		var maxVersion int
		if err := scope.Select("COALESCE(MAX(version), 0)").Scan(&maxVersion).Error; err != nil {
			return fmt.Errorf("读取素材最大版本号失败: %w", err)
		}
		version.Version = maxVersion + 1
		if err := tx.Create(&version).Error; err != nil {
			return fmt.Errorf("创建素材版本失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (s *AssetVersionService) GetAssetVersionList(ctx context.Context, req vacRequest.AssetVersionSearch, actor Actor) ([]vacResponse.AssetVersionItem, int64, error) {
	items := make([]vacResponse.AssetVersionItem, 0)
	if err := validateActor(actor); err != nil {
		return items, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&vacModel.AssetVersion{}).
		Where("org_id = ? AND product_id = ?", actor.CompanyID, req.ProductID)
	if req.SKUID != nil {
		db = db.Where("sku_id = ?", *req.SKUID)
	}
	if req.SectionID != nil {
		db = db.Where("section_id = ?", *req.SectionID)
	}
	if req.AssetType != "" {
		db = db.Where("asset_type = ?", req.AssetType)
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return items, 0, fmt.Errorf("统计素材版本失败: %w", err)
	}
	versions := make([]vacModel.AssetVersion, 0)
	if err := db.Scopes(req.Paginate()).Order("asset_type ASC, version DESC, created_at DESC").Find(&versions).Error; err != nil {
		return items, 0, fmt.Errorf("查询素材版本失败: %w", err)
	}
	assetIDs := make([]uint, 0, len(versions))
	for _, version := range versions {
		assetIDs = append(assetIDs, version.MediaAssetID)
	}
	assets := make([]mediaModel.MediaAsset, 0)
	if len(assetIDs) > 0 {
		if err := global.GVA_DB.WithContext(ctx).Where("id IN ? AND org_id = ?", assetIDs, actor.CompanyID).Find(&assets).Error; err != nil {
			return items, 0, fmt.Errorf("查询版本媒体素材失败: %w", err)
		}
	}
	assetMap := make(map[uint]mediaModel.MediaAsset, len(assets))
	for _, asset := range assets {
		assetMap[asset.ID] = asset
	}
	for _, version := range versions {
		items = append(items, vacResponse.AssetVersionItem{AssetVersion: version, Asset: assetMap[version.MediaAssetID]})
	}
	return items, total, nil
}

func (s *AssetVersionService) SetAssetVersionStatus(ctx context.Context, id uint, status string, actor Actor) (*vacModel.AssetVersion, error) {
	if status != vacModel.VersionStatusActive && status != vacModel.VersionStatusArchived {
		return nil, fmt.Errorf("不支持的素材版本状态: %s", status)
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var version vacModel.AssetVersion
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&version).Error; err != nil {
			return fmt.Errorf("素材版本不存在或无权更新: %w", err)
		}
		if !actor.CanEdit(version.OwnerID) {
			return fmt.Errorf("只有创建者或公司管理员可以切换素材版本")
		}
		updates := map[string]any{"status": status}
		if status == vacModel.VersionStatusActive {
			scope := versionScope(tx.Model(&vacModel.AssetVersion{}), actor.CompanyID, version.ProductID, version.SKUID, version.SectionID, version.AssetType)
			if err := scope.Where("id != ? AND status = ?", version.ID, vacModel.VersionStatusActive).
				Updates(map[string]any{"status": vacModel.VersionStatusArchived}).Error; err != nil {
				return fmt.Errorf("归档旧启用版本失败: %w", err)
			}
			now := time.Now()
			updates["activated_at"] = &now
		} else {
			updates["activated_at"] = nil
		}
		result := tx.Model(&version).Where("org_id = ?", actor.CompanyID).Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("更新素材版本状态失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("素材版本不存在或无权更新: id=%d", id)
		}
		return tx.Where("id = ?", version.ID).First(&version).Error
	})
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (s *AssetVersionService) DeleteAssetVersion(ctx context.Context, id uint, actor Actor) error {
	if err := validateActor(actor); err != nil {
		return err
	}
	if !actor.CanDelete() {
		return fmt.Errorf("只有公司管理员可以删除素材版本")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var version vacModel.AssetVersion
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&version).Error; err != nil {
			return fmt.Errorf("素材版本不存在或无权删除: %w", err)
		}
		if version.Status == vacModel.VersionStatusActive {
			return fmt.Errorf("启用中的素材版本不能删除，请先归档")
		}
		var references int64
		if err := tx.Model(&vacModel.AssetPublication{}).Where("asset_version_id = ? AND org_id = ?", id, actor.CompanyID).Count(&references).Error; err != nil {
			return fmt.Errorf("检查投放引用失败: %w", err)
		}
		if references == 0 {
			if err := tx.Model(&vacModel.MetricSnapshot{}).Where("asset_version_id = ? AND org_id = ?", id, actor.CompanyID).Count(&references).Error; err != nil {
				return fmt.Errorf("检查指标引用失败: %w", err)
			}
		}
		if references > 0 {
			return fmt.Errorf("素材版本已有投放或经营指标，只能归档")
		}
		result := tx.Where("id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.AssetVersion{})
		if result.Error != nil {
			return fmt.Errorf("删除素材版本失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("素材版本不存在或无权删除: id=%d", id)
		}
		return nil
	})
}

func (s *AssetVersionService) validateScope(ctx context.Context, req vacRequest.CreateAssetVersionRequest, actor Actor) error {
	if !containsAssetType(req.AssetType) {
		return fmt.Errorf("素材类型无效: %s", req.AssetType)
	}
	if req.AssetType == vacModel.AssetTypeDetail && req.SectionID == nil {
		return fmt.Errorf("详情图必须选择详情页区块")
	}
	if req.AssetType == vacModel.AssetTypeMain && req.SectionID != nil {
		return fmt.Errorf("主图不能关联详情页区块")
	}
	if req.SKUID != nil {
		var sku vacModel.SKU
		if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND product_id = ? AND org_id = ?", *req.SKUID, req.ProductID, actor.CompanyID).First(&sku).Error; err != nil {
			return fmt.Errorf("SKU不存在或不属于当前商品: %w", err)
		}
	}
	if req.SectionID != nil {
		var section vacModel.DetailSection
		if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND product_id = ? AND org_id = ?", *req.SectionID, req.ProductID, actor.CompanyID).First(&section).Error; err != nil {
			return fmt.Errorf("详情页区块不存在或不属于当前商品: %w", err)
		}
	}
	return nil
}

func versionScope(db *gorm.DB, orgID, productID uint, skuID, sectionID *uint, assetType string) *gorm.DB {
	skuValue := uint(0)
	if skuID != nil {
		skuValue = *skuID
	}
	sectionValue := uint(0)
	if sectionID != nil {
		sectionValue = *sectionID
	}
	return db.Where("org_id = ? AND product_id = ? AND COALESCE(sku_id, 0) = ? AND COALESCE(section_id, 0) = ? AND asset_type = ?",
		orgID, productID, skuValue, sectionValue, assetType)
}

func containsAssetType(value string) bool {
	for _, candidate := range []string{vacModel.AssetTypeMain, vacModel.AssetTypeDetail, vacModel.AssetTypeSource} {
		if strings.TrimSpace(value) == candidate {
			return true
		}
	}
	return false
}

func isNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
