package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// ProductFacts 产品事实表：这张表的作用是明确「什么可以改、什么绝对不能改」。
// 改图时 ForbiddenClaims 会进入禁止清单，VerifiedSellingPoints 之外的卖点一律不许出现。
type ProductFacts struct {
	Colors                string   `json:"colors"`                // 颜色
	Material              string   `json:"material"`              // 材质
	Spec                  string   `json:"spec"`                  // 规格
	Quantity              string   `json:"quantity"`              // 数量
	Accessories           string   `json:"accessories"`           // 配件
	Packaging             string   `json:"packaging"`             // 包装
	VerifiedSellingPoints []string `json:"verifiedSellingPoints"` // 已核验卖点
	ForbiddenClaims       []string `json:"forbiddenClaims"`       // 禁用表达
}

// Product 一个 SKU 的产品事实，按组织 + 平台 + SKU 唯一，长期复用。
type Product struct {
	global.GVA_MODEL
	OrgID        *uint          `json:"orgId" gorm:"column:org_id;not null;index;uniqueIndex:idx_pie_product_sku,where:deleted_at IS NULL;comment:所属组织ID"`
	OwnerID      uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建人用户ID"`
	Platform     string         `json:"platform" gorm:"column:platform;size:32;not null;uniqueIndex:idx_pie_product_sku,where:deleted_at IS NULL;comment:平台，本期固定jd"`
	SKU          string         `json:"sku" gorm:"column:sku;size:64;not null;uniqueIndex:idx_pie_product_sku,where:deleted_at IS NULL;comment:商品SKU"`
	Name         string         `json:"name" gorm:"column:name;size:255;not null;comment:商品简称"`
	Category     string         `json:"category" gorm:"column:category;size:128;comment:类目"`
	Facts        datatypes.JSON `json:"facts" swaggertype:"object" gorm:"column:facts;type:jsonb;not null;default:'{}';comment:产品事实与禁用表达"`
	BaselineUctr float64        `json:"baselineUctr" gorm:"column:baseline_uctr;not null;default:0;comment:最近一轮对照组UCTR，功效预检默认值"`
}

func (Product) TableName() string { return "promo_image_products" }
