package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const (
	StatusQueued     = "queued"
	StatusProcessing = "processing"
	StatusSucceeded  = "succeeded"
	StatusFailed     = "failed"

	AssetRoleProduct   = "product"
	AssetRoleReference = "reference"

	// ModeReference replicates the layout of an uploaded reference detail page,
	// one result per reference image. ModeModule composes a detail page from the
	// built-in module library instead, one result per selected module.
	ModeReference  = "reference"
	ModeModule     = "module"
	ModeProductSet = "product_set"

	MaxProductImages   = 6
	MaxReferenceImages = 12
	MaxInFlightTasks   = 3
)

// Task is one reference-detail-page generation batch.
type Task struct {
	global.GVA_MODEL
	OrgID          *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	SourceOrgID    *uint      `json:"sourceOrgId" gorm:"column:source_org_id;not null;index;comment:发起时所在组织节点ID"`
	OwnerID        uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	Status         string     `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	ProductCount   int        `json:"productCount" gorm:"column:product_count;not null;comment:产品图数量"`
	ReferenceCount int        `json:"referenceCount" gorm:"column:reference_count;not null;comment:参考图数量"`
	ResultCount    int        `json:"resultCount" gorm:"column:result_count;not null;default:0;comment:已完成结果数量"`
	Prompt         string     `json:"prompt" gorm:"column:prompt;type:text;comment:用户补充要求"`
	Mode           string     `json:"mode" gorm:"column:mode;size:32;not null;default:reference;index;comment:生成模式 reference/module/product_set"`
	Platform       string     `json:"platform" gorm:"column:platform;size:32;comment:目标平台code(module模式)"`
	Language       string     `json:"language" gorm:"column:language;size:16;comment:输出语言code(module模式)"`
	SellingPoints  string     `json:"sellingPoints" gorm:"column:selling_points;type:text;comment:商品卖点与要求(module模式)"`
	ModuleCount    int        `json:"moduleCount" gorm:"column:module_count;not null;default:0;comment:勾选模块数量"`
	SettingsExtra  string     `json:"settingsExtra" gorm:"column:settings_extra;type:jsonb;default:'{}';comment:预留生成设置(国家/A+类型等)"`
	ModelID        *uint      `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName      string     `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage   string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion   int        `json:"-" gorm:"column:queue_version;not null;default:1;comment:队列幂等版本"`
	StartedAt      *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt     *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:完成时间"`
}

func (Task) TableName() string { return "detail_page_generator_tasks" }

// TaskAsset records an ordered source image assigned to a task role.
type TaskAsset struct {
	global.GVA_MODEL
	TaskID   uint   `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_dpg_task_role_position;uniqueIndex:idx_dpg_task_asset;comment:生成任务ID"`
	AssetID  uint   `json:"assetId" gorm:"column:asset_id;not null;index;uniqueIndex:idx_dpg_task_asset;comment:素材ID"`
	Role     string `json:"role" gorm:"column:role;size:32;not null;index;uniqueIndex:idx_dpg_task_role_position;comment:素材角色"`
	Position int    `json:"position" gorm:"column:position;not null;uniqueIndex:idx_dpg_task_role_position;comment:角色内顺序"`
}

func (TaskAsset) TableName() string { return "detail_page_generator_task_assets" }

// Result is one generated output. In reference mode it maps one-to-one to a
// reference image; in module mode it maps one-to-one to a detail module and
// ReferenceAssetID stays 0.
//
// ReferenceAssetID is deliberately a non-null uint rather than a pointer:
// PostgreSQL unique indexes do not deduplicate NULLs, so a nullable column
// would silently drop the uniqueness guarantee for module-mode rows.
type Result struct {
	global.GVA_MODEL
	TaskID           uint       `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_dpg_task_content_slot;comment:生成任务ID"`
	ReferenceAssetID uint       `json:"referenceAssetId" gorm:"column:reference_asset_id;not null;index;uniqueIndex:idx_dpg_task_content_slot;comment:参考详情页素材ID(无参考模式为0)"`
	ModuleCode       string     `json:"moduleCode" gorm:"column:module_code;size:64;not null;default:'';uniqueIndex:idx_dpg_task_content_slot;comment:详情模块或套图角色code"`
	SlotIndex        int        `json:"slotIndex" gorm:"column:slot_index;not null;default:0;uniqueIndex:idx_dpg_task_content_slot;comment:同内容角色输出序号(旧结果为0)"`
	GeneratedAssetID *uint      `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成素材ID"`
	Status           string     `json:"status" gorm:"column:status;size:32;not null;index;comment:结果状态"`
	Prompt           string     `json:"prompt" gorm:"column:prompt;type:text;not null;comment:实际生图提示词"`
	ModelID          *uint      `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName        string     `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage     string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	StartedAt        *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt       *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:完成时间"`
}

func (Result) TableName() string { return "detail_page_generator_results" }
