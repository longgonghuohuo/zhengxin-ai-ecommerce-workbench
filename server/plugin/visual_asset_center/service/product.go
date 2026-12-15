package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	vacModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model"
	vacRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/request"
	vacResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_asset_center/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductService struct{}

func (s *ProductService) CreateProduct(ctx context.Context, req vacRequest.CreateProductRequest, actor Actor) (*vacModel.Product, error) {
	if global.GVA_DB == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("商品名称不能为空")
	}
	product := vacModel.Product{
		OrgID: uintPointer(actor.CompanyID), SourceOrgID: uintPointer(actor.SourceOrgID), OwnerID: actor.UserID,
		Name: trimText(req.Name, 255), Code: trimText(req.Code, 128), Brand: trimText(req.Brand, 128),
		Category: trimText(req.Category, 128), Platform: trimText(req.Platform, 64), StoreName: trimText(req.StoreName, 128),
		Status: vacModel.ProductStatusActive, Tags: jsonValue(req.Tags, "[]"),
	}
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if product.Code != "" {
			var count int64
			if err := tx.Model(&vacModel.Product{}).Where("org_id = ? AND code = ?", actor.CompanyID, product.Code).Count(&count).Error; err != nil {
				return fmt.Errorf("检查商品编码失败: %w", err)
			}
			if count > 0 {
				return fmt.Errorf("商品编码已存在: %s", product.Code)
			}
		}
		if err := tx.Create(&product).Error; err != nil {
			return fmt.Errorf("创建商品失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (s *ProductService) GetProductList(ctx context.Context, req vacRequest.ProductSearch, actor Actor) ([]vacModel.Product, int64, error) {
	list := make([]vacModel.Product, 0)
	if global.GVA_DB == nil {
		return list, 0, fmt.Errorf("数据库未初始化")
	}
	if err := validateActor(actor); err != nil {
		return list, 0, err
	}
	db := global.GVA_DB.WithContext(ctx).Model(&vacModel.Product{}).Where("org_id = ?", actor.CompanyID)
	if status := strings.TrimSpace(req.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if category := strings.TrimSpace(req.Category); category != "" {
		db = db.Where("category = ?", category)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		pattern := "%" + strings.ToLower(keyword) + "%"
		db = db.Where("LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(brand) LIKE ?", pattern, pattern, pattern)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return list, 0, fmt.Errorf("统计商品失败: %w", err)
	}
	if err := db.Scopes(req.Paginate()).Order("updated_at DESC").Find(&list).Error; err != nil {
		return list, 0, fmt.Errorf("查询商品失败: %w", err)
	}
	return list, total, nil
}

func (s *ProductService) GetProductDetail(ctx context.Context, id uint, actor Actor) (*vacResponse.ProductDetail, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("数据库或商品ID无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var product vacModel.Product
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("商品不存在或无权访问: id=%d", id)
		}
		return nil, fmt.Errorf("查询商品失败: %w", err)
	}
	skus := make([]vacModel.SKU, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("product_id = ? AND org_id = ?", id, actor.CompanyID).
		Order("created_at ASC").Find(&skus).Error; err != nil {
		return nil, fmt.Errorf("查询SKU失败: %w", err)
	}
	sections := make([]vacModel.DetailSection, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("product_id = ? AND org_id = ?", id, actor.CompanyID).
		Order("sort_order ASC, id ASC").Find(&sections).Error; err != nil {
		return nil, fmt.Errorf("查询详情页区块失败: %w", err)
	}
	return &vacResponse.ProductDetail{Product: product, SKUs: skus, Sections: sections}, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, req vacRequest.UpdateProductRequest, actor Actor) (*vacModel.Product, error) {
	if global.GVA_DB == nil || req.ID == 0 {
		return nil, fmt.Errorf("数据库或商品ID无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var product vacModel.Product
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", req.ID, actor.CompanyID).First(&product).Error; err != nil {
			return fmt.Errorf("商品不存在或无权更新: %w", err)
		}
		if !actor.CanEdit(product.OwnerID) {
			return fmt.Errorf("只有创建者或公司管理员可以编辑商品")
		}
		code := trimText(req.Code, 128)
		if code != "" && code != product.Code {
			var count int64
			if err := tx.Model(&vacModel.Product{}).Where("org_id = ? AND code = ? AND id != ?", actor.CompanyID, code, product.ID).Count(&count).Error; err != nil {
				return fmt.Errorf("检查商品编码失败: %w", err)
			}
			if count > 0 {
				return fmt.Errorf("商品编码已存在: %s", code)
			}
		}
		status := req.Status
		if status == "" {
			status = product.Status
		}
		updates := map[string]any{
			"name": trimText(req.Name, 255), "code": code, "brand": trimText(req.Brand, 128),
			"category": trimText(req.Category, 128), "platform": trimText(req.Platform, 64),
			"store_name": trimText(req.StoreName, 128), "tags": jsonValue(req.Tags, "[]"), "status": status,
		}
		if strings.TrimSpace(req.Name) == "" {
			return fmt.Errorf("商品名称不能为空")
		}
		if err := tx.Model(&product).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新商品失败: %w", err)
		}
		return tx.Where("id = ?", product.ID).First(&product).Error
	})
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uint, actor Actor) error {
	if global.GVA_DB == nil || id == 0 {
		return fmt.Errorf("数据库或商品ID无效")
	}
	if err := validateActor(actor); err != nil {
		return err
	}
	if !actor.CanDelete() {
		return fmt.Errorf("只有公司管理员可以删除商品")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product vacModel.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&product).Error; err != nil {
			return fmt.Errorf("商品不存在或无权删除: %w", err)
		}
		var versionCount int64
		if err := tx.Model(&vacModel.AssetVersion{}).Where("product_id = ? AND org_id = ?", id, actor.CompanyID).Count(&versionCount).Error; err != nil {
			return fmt.Errorf("检查商品素材版本失败: %w", err)
		}
		if versionCount > 0 {
			return fmt.Errorf("商品已有素材版本，请先归档商品而不是删除")
		}
		if err := tx.Where("product_id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.SKU{}).Error; err != nil {
			return fmt.Errorf("删除SKU失败: %w", err)
		}
		if err := tx.Where("product_id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.DetailSection{}).Error; err != nil {
			return fmt.Errorf("删除详情页区块失败: %w", err)
		}
		result := tx.Where("id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.Product{})
		if result.Error != nil {
			return fmt.Errorf("删除商品失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("商品不存在或无权删除: id=%d", id)
		}
		return nil
	})
}

func (s *ProductService) CreateSKU(ctx context.Context, req vacRequest.CreateSKURequest, actor Actor) (*vacModel.SKU, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	product, err := s.findEditableProduct(ctx, req.ProductID, actor)
	if err != nil {
		return nil, err
	}
	sku := vacModel.SKU{
		OrgID: uintPointer(actor.CompanyID), ProductID: product.ID, OwnerID: actor.UserID,
		Code: trimText(req.Code, 128), Name: trimText(req.Name, 255), Attributes: jsonValue(req.Attributes, "{}"),
		Status: vacModel.ProductStatusActive,
	}
	if sku.Name == "" {
		return nil, fmt.Errorf("SKU名称不能为空")
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&sku).Error; err != nil {
		return nil, fmt.Errorf("创建SKU失败: %w", err)
	}
	return &sku, nil
}

func (s *ProductService) UpdateSKU(ctx context.Context, req vacRequest.UpdateSKURequest, actor Actor) (*vacModel.SKU, error) {
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var sku vacModel.SKU
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", req.ID, actor.CompanyID).First(&sku).Error; err != nil {
			return fmt.Errorf("SKU不存在或无权更新: %w", err)
		}
		if !actor.CanEdit(sku.OwnerID) {
			return fmt.Errorf("只有创建者或公司管理员可以编辑SKU")
		}
		if req.ProductID != sku.ProductID {
			return fmt.Errorf("不允许把SKU移动到其它商品")
		}
		status := req.Status
		if status == "" {
			status = sku.Status
		}
		if strings.TrimSpace(req.Name) == "" {
			return fmt.Errorf("SKU名称不能为空")
		}
		if err := tx.Model(&sku).Updates(map[string]any{
			"code": trimText(req.Code, 128), "name": trimText(req.Name, 255),
			"attributes": jsonValue(req.Attributes, "{}"), "status": status,
		}).Error; err != nil {
			return fmt.Errorf("更新SKU失败: %w", err)
		}
		return tx.Where("id = ?", sku.ID).First(&sku).Error
	})
	if err != nil {
		return nil, err
	}
	return &sku, nil
}

func (s *ProductService) DeleteSKU(ctx context.Context, id uint, actor Actor) error {
	if !actor.CanDelete() {
		return fmt.Errorf("只有公司管理员可以删除SKU")
	}
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&vacModel.AssetVersion{}).Where("sku_id = ? AND org_id = ?", id, actor.CompanyID).Count(&count).Error; err != nil {
		return fmt.Errorf("检查SKU素材版本失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("SKU已有素材版本，只能归档")
	}
	result := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.SKU{})
	if result.Error != nil {
		return fmt.Errorf("删除SKU失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("SKU不存在或无权删除: id=%d", id)
	}
	return nil
}

func (s *ProductService) CreateSection(ctx context.Context, req vacRequest.CreateSectionRequest, actor Actor) (*vacModel.DetailSection, error) {
	product, err := s.findEditableProduct(ctx, req.ProductID, actor)
	if err != nil {
		return nil, err
	}
	name := trimText(req.Name, 128)
	if name == "" {
		return nil, fmt.Errorf("区块名称不能为空")
	}
	section := vacModel.DetailSection{
		OrgID: uintPointer(actor.CompanyID), ProductID: product.ID, OwnerID: actor.UserID,
		SectionKey: fmt.Sprintf("custom-%d", time.Now().UnixNano()),
		Name:       name, Kind: vacModel.SectionKindCustom, SortOrder: req.SortOrder,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&section).Error; err != nil {
		return nil, fmt.Errorf("创建自定义区块失败: %w", err)
	}
	return &section, nil
}

func (s *ProductService) UpdateSection(ctx context.Context, req vacRequest.UpdateSectionRequest, actor Actor) (*vacModel.DetailSection, error) {
	var section vacModel.DetailSection
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND org_id = ?", req.ID, actor.CompanyID).First(&section).Error; err != nil {
			return fmt.Errorf("区块不存在或无权更新: %w", err)
		}
		if !actor.CanEdit(section.OwnerID) {
			return fmt.Errorf("只有创建者或公司管理员可以编辑区块")
		}
		name := trimText(req.Name, 128)
		if name == "" {
			return fmt.Errorf("区块名称不能为空")
		}
		if err := tx.Model(&section).Updates(map[string]any{"name": name, "sort_order": req.SortOrder}).Error; err != nil {
			return fmt.Errorf("更新区块失败: %w", err)
		}
		return tx.Where("id = ?", section.ID).First(&section).Error
	})
	if err != nil {
		return nil, err
	}
	return &section, nil
}

func (s *ProductService) DeleteSection(ctx context.Context, id uint, actor Actor) error {
	if !actor.CanDelete() {
		return fmt.Errorf("只有公司管理员可以删除区块")
	}
	var section vacModel.DetailSection
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&section).Error; err != nil {
		return fmt.Errorf("区块不存在或无权删除: %w", err)
	}
	if section.Kind == vacModel.SectionKindPreset {
		return fmt.Errorf("预设业务区块不能删除，可以调整名称和排序")
	}
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&vacModel.AssetVersion{}).Where("section_id = ? AND org_id = ?", id, actor.CompanyID).Count(&count).Error; err != nil {
		return fmt.Errorf("检查区块素材版本失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("区块已有素材版本，不能删除")
	}
	result := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).Delete(&vacModel.DetailSection{})
	if result.Error != nil {
		return fmt.Errorf("删除区块失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("区块不存在或无权删除: id=%d", id)
	}
	return nil
}

func (s *ProductService) findEditableProduct(ctx context.Context, id uint, actor Actor) (*vacModel.Product, error) {
	product, err := s.findProduct(ctx, id, actor)
	if err != nil {
		return nil, err
	}
	if !actor.CanEdit(product.OwnerID) {
		return nil, fmt.Errorf("只有创建者或公司管理员可以编辑商品")
	}
	return product, nil
}

func (s *ProductService) findProduct(ctx context.Context, id uint, actor Actor) (*vacModel.Product, error) {
	if global.GVA_DB == nil || id == 0 {
		return nil, fmt.Errorf("数据库或商品ID无效")
	}
	if err := validateActor(actor); err != nil {
		return nil, err
	}
	var product vacModel.Product
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ?", id, actor.CompanyID).First(&product).Error; err != nil {
		return nil, fmt.Errorf("商品不存在或无权访问: %w", err)
	}
	return &product, nil
}
