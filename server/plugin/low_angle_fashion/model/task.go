package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	PromptVersion = "low-angle-v1.0.0"
	PluginKey     = "low_angle_fashion"
)

// Input 是单张广告任务快照；1–4张参考图始终对应同一商品。
type Input struct {
	AssetIDs     []uint `json:"assetIds"`
	Category     string `json:"category"`
	AspectRatio  string `json:"aspectRatio"`
	ModelStyle   string `json:"modelStyle"`
	Outfit       string `json:"outfit"`
	Pose         string `json:"pose"`
	Requirements string `json:"requirements"`
}

// Analysis 是视觉模型对原图的识别结果，用来把品类模板变成针对这件商品的提示词。
type Analysis struct {
	Category string   `json:"category"`
	Product  string   `json:"product"`
	Angle    string   `json:"angle"`
	MustKeep []string `json:"mustKeep"`
	Defects  []string `json:"defects"`
	Unknown  []string `json:"unknown"`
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
	OrgID           *uint          `json:"orgId" gorm:"not null;uniqueIndex:idx_low_angle_request;index:idx_low_angle_owner;comment:组织"`
	OwnerID         *uint          `json:"ownerId" gorm:"not null;uniqueIndex:idx_low_angle_request;index:idx_low_angle_owner;comment:用户"`
	RequestKey      string         `json:"requestKey" gorm:"size:80;not null;uniqueIndex:idx_low_angle_request;comment:提交幂等键"`
	Status          string         `json:"status" gorm:"size:24;index;comment:任务状态"`
	Input           datatypes.JSON `json:"input" gorm:"type:jsonb;not null;comment:请求快照"`
	Analysis        datatypes.JSON `json:"analysis" gorm:"type:jsonb;comment:产品识别"`
	Check           datatypes.JSON `json:"check" gorm:"type:jsonb;comment:自动核对"`
	Prompt          string         `json:"prompt" gorm:"type:text;comment:生图提示词"`
	PromptVersion   string         `json:"promptVersion" gorm:"size:40;comment:提示词版本"`
	VisionModelID   *uint          `json:"visionModelId" gorm:"comment:视觉模型ID"`
	VisionModelName string         `json:"visionModelName" gorm:"size:160;comment:视觉模型"`
	ImageModelID    *uint          `json:"imageModelId" gorm:"comment:生图模型ID"`
	ImageModelName  string         `json:"imageModelName" gorm:"size:160;comment:生图模型"`
	ResultAssetID   *uint          `json:"resultAssetId" gorm:"comment:结果素材ID"`
	ShowcaseID      *uint          `json:"showcaseId" gorm:"comment:已发布的效果案例ID"`
	ErrorMessage    string         `json:"errorMessage" gorm:"type:text;comment:失败原因"`
	StartedAt       *time.Time     `json:"startedAt" gorm:"comment:开始时间"`
	FinishedAt      *time.Time     `json:"finishedAt" gorm:"comment:结束时间"`
}

func (Task) TableName() string { return "low_angle_fashion_tasks" }

// AssetGrant 让只授权本插件的角色能读自己的素材，而不用开放整个素材库。
type AssetGrant struct {
	global.GVA_MODEL
	OrgID   *uint `json:"orgId" gorm:"not null;uniqueIndex:idx_low_angle_asset_grant;comment:组织"`
	OwnerID *uint `json:"ownerId" gorm:"not null;uniqueIndex:idx_low_angle_asset_grant;comment:用户"`
	AssetID *uint `json:"assetId" gorm:"not null;uniqueIndex:idx_low_angle_asset_grant;comment:素材"`
}

func (AssetGrant) TableName() string { return "low_angle_fashion_asset_grants" }
