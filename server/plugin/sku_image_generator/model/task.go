package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const PromptVersion = "sku-v1.0.0"

type Component struct {
	AssetID     uint   `json:"assetId"`
	Role        string `json:"role"`
	ReferenceTo int    `json:"referenceTo"`
	Quantity    int    `json:"quantity"`
	Name        string `json:"name"`
}

type Input struct {
	Components    []Component `json:"components"`
	Name          string      `json:"name"`
	Specification string      `json:"specification"`
	AspectRatio   string      `json:"aspectRatio"`
	Platform      string      `json:"platform"`
	Theme         string      `json:"theme"`
	Style         string      `json:"style"`
	IncludeText   *bool       `json:"includeText"`
	Requirements  string      `json:"requirements"`
}

type Plan struct {
	Summary      string        `json:"summary"`
	Composition  string        `json:"composition"`
	Background   string        `json:"background"`
	Title        string        `json:"title"`
	Subtitle     string        `json:"subtitle"`
	Observations []Observation `json:"observations"`
}
type Observation struct {
	Position    int      `json:"position"`
	Description string   `json:"description"`
	Unknown     []string `json:"unknown"`
}
type CheckItem struct {
	Key    string `json:"key"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}
type Check struct {
	Status  string      `json:"status"`
	Summary string      `json:"summary"`
	Items   []CheckItem `json:"items"`
}

type Task struct {
	global.GVA_MODEL
	OrgID           *uint          `json:"orgId" gorm:"not null;uniqueIndex:idx_sku_request;index:idx_sku_owner;comment:组织"`
	OwnerID         *uint          `json:"ownerId" gorm:"not null;uniqueIndex:idx_sku_request;index:idx_sku_owner;comment:用户"`
	RequestKey      string         `json:"requestKey" gorm:"size:80;not null;uniqueIndex:idx_sku_request;comment:提交幂等键"`
	Status          string         `json:"status" gorm:"size:24;index;comment:任务状态"`
	Input           datatypes.JSON `json:"input" gorm:"type:jsonb;not null;comment:请求快照"`
	Plan            datatypes.JSON `json:"plan" gorm:"type:jsonb;comment:视觉规划"`
	Check           datatypes.JSON `json:"check" gorm:"type:jsonb;comment:自动核对"`
	Prompt          string         `json:"prompt" gorm:"type:text;comment:生图提示词"`
	PromptVersion   string         `json:"promptVersion" gorm:"size:40;comment:提示词版本"`
	VisionModelID   *uint          `json:"visionModelId" gorm:"comment:视觉模型ID"`
	VisionModelName string         `json:"visionModelName" gorm:"size:160;comment:视觉模型"`
	ImageModelID    *uint          `json:"imageModelId" gorm:"comment:生图模型ID"`
	ImageModelName  string         `json:"imageModelName" gorm:"size:160;comment:生图模型"`
	ResultAssetID   *uint          `json:"resultAssetId" gorm:"comment:结果素材ID"`
	ErrorMessage    string         `json:"errorMessage" gorm:"type:text;comment:失败原因"`
	StartedAt       *time.Time     `json:"startedAt" gorm:"comment:开始时间"`
	FinishedAt      *time.Time     `json:"finishedAt" gorm:"comment:结束时间"`
}

func (Task) TableName() string { return "sku_image_tasks" }

// AssetGrant gives SKU-only roles access without granting the whole media library.
type AssetGrant struct {
	global.GVA_MODEL
	OrgID   *uint `json:"orgId" gorm:"not null;uniqueIndex:idx_sku_asset_grant;comment:组织"`
	OwnerID *uint `json:"ownerId" gorm:"not null;uniqueIndex:idx_sku_asset_grant;comment:用户"`
	AssetID *uint `json:"assetId" gorm:"not null;uniqueIndex:idx_sku_asset_grant;comment:素材"`
}

func (AssetGrant) TableName() string { return "sku_image_asset_grants" }
