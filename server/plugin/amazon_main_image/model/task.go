package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	TaskStatusQueued           = "queued"
	TaskStatusPlanning         = "planning"
	TaskStatusGenerating       = "generating"
	TaskStatusPartialSucceeded = "partial_succeeded"
	TaskStatusSucceeded        = "succeeded"
	TaskStatusFailed           = "failed"

	ResultStatusQueued     = "queued"
	ResultStatusProcessing = "processing"
	ResultStatusSucceeded  = "succeeded"
	ResultStatusFailed     = "failed"

	AssetRoleProduct   = "product"
	AssetRoleReference = "reference"

	MaxProductImages   = 5
	MaxReferenceImages = 5
	MaxInFlightTasks   = 3
	OutputCount        = 7
	OutputWidth        = 1024
	OutputHeight       = 1024
	PlanVersion        = "amazon-main-image-plan-v1"
	SkillVersion       = "cross-border-amazon-batch-image-v4"
	Marketplace        = "amazon-us"
	OutputLocale       = "en-US"
)

type Task struct {
	global.GVA_MODEL
	OrgID            *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	SourceOrgID      *uint          `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:任务发起组织节点ID"`
	OwnerID          uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	Status           string         `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	ProductCount     int            `json:"productCount" gorm:"column:product_count;not null;comment:产品图数量"`
	ReferenceCount   int            `json:"referenceCount" gorm:"column:reference_count;not null;comment:参考图数量"`
	OutputCount      int            `json:"outputCount" gorm:"column:output_count;not null;comment:固定输出数量"`
	ResultCount      int            `json:"resultCount" gorm:"column:result_count;not null;default:0;comment:成功结果数量"`
	ProductName      string         `json:"productName" gorm:"column:product_name;size:200;not null;comment:产品名称"`
	AmazonCategory   string         `json:"amazonCategory" gorm:"column:amazon_category;size:200;not null;comment:亚马逊类目"`
	ProductFacts     string         `json:"productFacts" gorm:"column:product_facts;type:text;comment:已验证产品事实"`
	TargetAudience   string         `json:"targetAudience" gorm:"column:target_audience;type:text;comment:目标客户"`
	UseScenarios     string         `json:"useScenarios" gorm:"column:use_scenarios;type:text;comment:使用场景"`
	StyleInstruction string         `json:"styleInstruction" gorm:"column:style_instruction;type:text;comment:补充视觉要求"`
	Plan             datatypes.JSON `json:"plan" gorm:"column:plan;type:jsonb;not null;default:'{}';comment:七槽位亚马逊Listing视觉规划"`
	PlanVersion      string         `json:"planVersion" gorm:"column:plan_version;size:64;comment:规划提示词版本"`
	VisionModelID    *uint          `json:"visionModelId" gorm:"column:vision_model_id;comment:视觉模型ID"`
	VisionModelName  string         `json:"visionModelName" gorm:"column:vision_model_name;size:255;comment:视觉模型名称"`
	ImageModelID     *uint          `json:"imageModelId" gorm:"column:image_model_id;comment:图片模型ID"`
	ImageModelName   string         `json:"imageModelName" gorm:"column:image_model_name;size:255;comment:图片模型名称"`
	ErrorMessage     string         `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion     int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:规划队列幂等版本"`
	StartedAt        *time.Time     `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt       *time.Time     `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Task) TableName() string { return "amazon_main_image_tasks" }

type TaskAsset struct {
	global.GVA_MODEL
	TaskID   uint   `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_ami_task_role_position;uniqueIndex:idx_ami_task_asset;comment:生成任务ID"`
	AssetID  uint   `json:"assetId" gorm:"column:asset_id;not null;index;uniqueIndex:idx_ami_task_asset;comment:素材ID"`
	Role     string `json:"role" gorm:"column:role;size:32;not null;index;uniqueIndex:idx_ami_task_role_position;comment:素材角色"`
	Position int    `json:"position" gorm:"column:position;not null;uniqueIndex:idx_ami_task_role_position;comment:角色内顺序"`
}

func (TaskAsset) TableName() string { return "amazon_main_image_task_assets" }

type Result struct {
	global.GVA_MODEL
	TaskID           uint       `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_ami_task_slot;comment:生成任务ID"`
	Slot             int        `json:"slot" gorm:"column:slot;not null;uniqueIndex:idx_ami_task_slot;comment:结果槽位1到7"`
	ReferenceAssetID *uint      `json:"referenceAssetId" gorm:"column:reference_asset_id;index;comment:可选的参考素材ID"`
	GeneratedAssetID *uint      `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成素材ID"`
	VisualRole       string     `json:"visualRole" gorm:"column:visual_role;size:128;comment:视觉角色"`
	Headline         string     `json:"headline" gorm:"column:headline;size:160;comment:图内英文标题"`
	SupportingCopy   string     `json:"supportingCopy" gorm:"column:supporting_copy;size:300;comment:图内英文辅助文案"`
	PlanSummary      string     `json:"planSummary" gorm:"column:plan_summary;size:1000;comment:槽位规划摘要"`
	Prompt           string     `json:"prompt" gorm:"column:prompt;type:text;comment:实际生图提示词"`
	Status           string     `json:"status" gorm:"column:status;size:32;not null;index;comment:结果状态"`
	ModelID          *uint      `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName        string     `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage     string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion     int        `json:"-" gorm:"column:queue_version;not null;default:1;comment:结果队列幂等版本"`
	StartedAt        *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt       *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Result) TableName() string { return "amazon_main_image_results" }

type VisualPlan struct {
	Summary string           `json:"summary"`
	Slots   []VisualPlanSlot `json:"slots"`
}

type VisualPlanSlot struct {
	Slot              int    `json:"slot"`
	ReferencePosition int    `json:"referencePosition"`
	ImageType         string `json:"imageType"`
	VisualRole        string `json:"visualRole"`
	Headline          string `json:"headline"`
	SupportingCopy    string `json:"supportingCopy"`
	Composition       string `json:"composition"`
	Scene             string `json:"scene"`
	Lighting          string `json:"lighting"`
	SellingPoint      string `json:"sellingPoint"`
	TextLayout        string `json:"textLayout"`
	GenerationPrompt  string `json:"generationPrompt"`
}
