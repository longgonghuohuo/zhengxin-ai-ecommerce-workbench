package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

type Generation struct {
	global.GVA_MODEL
	TaskImageID      uint       `json:"taskImageId" gorm:"column:task_image_id;not null;index"`
	OrgID            *uint      `json:"orgId" gorm:"column:org_id;not null;index"`
	OwnerID          uint       `json:"ownerId" gorm:"column:owner_id;not null;index"`
	SourceAssetID    uint       `json:"sourceAssetId" gorm:"column:source_asset_id;not null;index"`
	GeneratedAssetID *uint      `json:"generatedAssetId" gorm:"column:generated_asset_id;index"`
	Status           string     `json:"status" gorm:"column:status;size:32;not null;index"`
	Prompt           string     `json:"prompt" gorm:"column:prompt;type:text;not null"`
	ModelID          *uint      `json:"modelId" gorm:"column:model_id"`
	ModelName        string     `json:"modelName" gorm:"column:model_name;size:255"`
	Points           int        `json:"points" gorm:"column:points;not null"`
	BillingStatus    string     `json:"billingStatus" gorm:"column:billing_status;size:32;not null;index"`
	QueueVersion     int        `json:"-" gorm:"column:queue_version;not null;default:1"`
	ErrorMessage     string     `json:"errorMessage" gorm:"column:error_message;size:1000"`
	StartedAt        *time.Time `json:"startedAt" gorm:"column:started_at"`
	FinishedAt       *time.Time `json:"finishedAt" gorm:"column:finished_at"`
}

func (Generation) TableName() string { return "main_image_ctr_generations" }
