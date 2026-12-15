package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model/request"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ProductService struct{}

// CreateProduct 建立一个 SKU 的产品事实。
// 这张表回答的是「什么可以改、什么绝对不能改」，是后面所有改图的红线来源。
func (s *ProductService) CreateProduct(ctx context.Context, req modelRequest.CreateProductRequest, ownerID, orgID uint) (*model.Product, error) {
	if ownerID == 0 || orgID == 0 {
		return nil, errors.New("缺少用户或组织信息")
	}
	facts, err := marshalJSON(req.Facts)
	if err != nil {
		return nil, fmt.Errorf("序列化产品事实失败: %w", err)
	}

	orgIDCopy := orgID
	product := model.Product{
		OrgID: &orgIDCopy, OwnerID: ownerID,
		Platform: req.Platform, SKU: strings.TrimSpace(req.SKU),
		Name: strings.TrimSpace(req.Name), Category: strings.TrimSpace(req.Category),
		Facts: facts,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(&product).Error; err != nil {
		return nil, fmt.Errorf("创建产品事实失败: %w", err)
	}
	return &product, nil
}

// UpdateProduct 覆盖更新产品事实。平台与 SKU 允许修改，但唯一性由数据库约束兜底。
func (s *ProductService) UpdateProduct(ctx context.Context, req modelRequest.UpdateProductRequest, orgID uint) (*model.Product, error) {
	facts, err := marshalJSON(req.Facts)
	if err != nil {
		return nil, fmt.Errorf("序列化产品事实失败: %w", err)
	}

	result := global.GVA_DB.WithContext(ctx).Model(&model.Product{}).
		Where("id = ? AND org_id = ?", req.ID, orgID).
		Updates(map[string]any{
			"platform": req.Platform, "sku": strings.TrimSpace(req.SKU),
			"name": strings.TrimSpace(req.Name), "category": strings.TrimSpace(req.Category),
			"facts": facts,
		})
	if result.Error != nil {
		return nil, fmt.Errorf("更新产品事实失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("产品事实不存在或无权修改: id=%d", req.ID)
	}
	return s.FindProduct(ctx, req.ID, orgID)
}

func (s *ProductService) FindProduct(ctx context.Context, id, orgID uint) (*model.Product, error) {
	var product model.Product
	if err := global.GVA_DB.WithContext(ctx).
		Where("id = ? AND org_id = ?", id, orgID).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("产品事实不存在: id=%d", id)
		}
		return nil, fmt.Errorf("查询产品事实失败: %w", err)
	}
	return &product, nil
}

func (s *ProductService) GetProductList(ctx context.Context, req modelRequest.ProductListSearch, orgID uint) ([]model.Product, int64, error) {
	products := make([]model.Product, 0)
	var total int64

	query := global.GVA_DB.WithContext(ctx).Model(&model.Product{}).Where("org_id = ?", orgID)
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name ILIKE ? OR sku ILIKE ?", like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		return products, 0, fmt.Errorf("统计产品事实失败: %w", err)
	}
	if err := query.Scopes(req.Paginate()).Order("updated_at DESC").Find(&products).Error; err != nil {
		return products, 0, fmt.Errorf("查询产品事实列表失败: %w", err)
	}
	return products, total, nil
}

// refreshBaseline 用最近一次结单实验的对照组 UCTR 更新基线，供功效预检做默认值。
// 失败不阻断结单，但必须留痕。
func refreshBaseline(ctx context.Context, productID *uint, orgID uint, controlUctr float64) {
	if productID == nil || controlUctr <= 0 {
		return
	}
	result := global.GVA_DB.WithContext(ctx).Model(&model.Product{}).
		Where("id = ? AND org_id = ?", *productID, orgID).
		Update("baseline_uctr", controlUctr)
	if result.Error != nil {
		logWarn("更新产品基线点击率失败，功效预检将继续使用旧基线",
			zap.Uint("productId", *productID), zap.String("error", result.Error.Error()))
	}
}

func marshalJSON(value any) (datatypes.JSON, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(raw), nil
}

func unmarshalJSON[T any](raw datatypes.JSON, fallback T) T {
	if len(raw) == 0 {
		return fallback
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		logWarn("解析 JSON 字段失败，使用默认值", zap.String("error", err.Error()))
		return fallback
	}
	return value
}
