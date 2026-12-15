package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const (
	TaskStatusQueued           = "queued"
	TaskStatusGenerating       = "generating"
	TaskStatusPartialSucceeded = "partial_succeeded"
	TaskStatusSucceeded        = "succeeded"
	TaskStatusFailed           = "failed"

	ResultStatusQueued     = "queued"
	ResultStatusProcessing = "processing"
	ResultStatusSucceeded  = "succeeded"
	ResultStatusFailed     = "failed"

	AssetRoleProduct = "product"

	// SceneHomeLifestyle 等五个拍摄场景是用户唯一可选的语境维度，
	// 每个场景固定展开 OutputCount 个镜头角色。
	SceneHomeLifestyle    = "home_lifestyle"
	SceneCommute          = "commute"
	SceneUnboxing         = "unboxing"
	SceneHandheldDetail   = "handheld_detail"
	SceneOutdoorLifestyle = "outdoor_lifestyle"

	MaxProductImages = 5
	OutputCount      = 4
	OutputWidth      = 1024
	OutputHeight     = 1536
	PromptVersion    = "buyer-show-photographer-direct-v1"
)

type Task struct {
	global.GVA_MODEL
	OrgID              *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	OwnerID            uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	Status             string     `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	Scene              string     `json:"scene" gorm:"column:scene;size:32;not null;index;comment:拍摄场景"`
	ProductCount       int        `json:"productCount" gorm:"column:product_count;not null;comment:商品图数量"`
	OutputCount        int        `json:"outputCount" gorm:"column:output_count;not null;comment:固定输出数量"`
	ResultCount        int        `json:"resultCount" gorm:"column:result_count;not null;default:0;comment:成功结果数量"`
	ProductDescription string     `json:"productDescription" gorm:"column:product_description;type:text;comment:商品真实信息"`
	StyleInstruction   string     `json:"styleInstruction" gorm:"column:style_instruction;type:text;comment:补充拍摄要求"`
	PromptVersion      string     `json:"promptVersion" gorm:"column:prompt_version;size:64;comment:提示词版本"`
	ImageModelID       *uint      `json:"imageModelId" gorm:"column:image_model_id;comment:图片模型ID"`
	ImageModelName     string     `json:"imageModelName" gorm:"column:image_model_name;size:255;comment:图片模型名称"`
	ErrorMessage       string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	StartedAt          *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt         *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Task) TableName() string { return "buyer_show_photographer_tasks" }

type TaskAsset struct {
	global.GVA_MODEL
	TaskID   uint   `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_bsp_task_role_position;uniqueIndex:idx_bsp_task_asset;comment:生成任务ID"`
	AssetID  uint   `json:"assetId" gorm:"column:asset_id;not null;index;uniqueIndex:idx_bsp_task_asset;comment:素材ID"`
	Role     string `json:"role" gorm:"column:role;size:32;not null;index;uniqueIndex:idx_bsp_task_role_position;comment:素材角色"`
	Position int    `json:"position" gorm:"column:position;not null;uniqueIndex:idx_bsp_task_role_position;comment:角色内顺序"`
}

func (TaskAsset) TableName() string { return "buyer_show_photographer_task_assets" }

type Result struct {
	global.GVA_MODEL
	TaskID           uint       `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_bsp_task_slot;comment:生成任务ID"`
	Slot             int        `json:"slot" gorm:"column:slot;not null;uniqueIndex:idx_bsp_task_slot;comment:结果槽位1到4"`
	GeneratedAssetID *uint      `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成素材ID"`
	VisualRole       string     `json:"visualRole" gorm:"column:visual_role;size:128;comment:镜头角色"`
	Prompt           string     `json:"prompt" gorm:"column:prompt;type:text;comment:实际生图提示词"`
	Status           string     `json:"status" gorm:"column:status;size:32;not null;index;comment:结果状态"`
	ModelID          *uint      `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName        string     `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage     string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion     int        `json:"-" gorm:"column:queue_version;not null;default:1;comment:结果队列幂等版本"`
	StartedAt        *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt       *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Result) TableName() string { return "buyer_show_photographer_results" }
