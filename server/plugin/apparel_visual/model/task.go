package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 三个服饰原子操作共用一套表，用 Operation 区分。
// 三者形状完全一致（多图输入 → N 张槽位输出 → 单槽重试 → 留痕），
// 拆成三套表等于三倍 CRUD 与三个历史页；新增操作只需加一个枚举值与一条契约。
const (
	OperationGarmentExtract = "garment_extract" // 服装提取：从买家秀/街拍抠出平铺图
	OperationGarmentSwap    = "garment_swap"    // 智能换装：把服装穿到模特身上
	OperationPoseChange     = "pose_change"     // 模特换姿势：同一模特同一服装出多姿势

	TaskStatusQueued           = "queued"
	TaskStatusGenerating       = "generating"
	TaskStatusPartialSucceeded = "partial_succeeded"
	TaskStatusSucceeded        = "succeeded"
	TaskStatusFailed           = "failed"
	TaskStatusCanceled         = "canceled"

	ResultStatusQueued     = "queued"
	ResultStatusProcessing = "processing"
	ResultStatusSucceeded  = "succeeded"
	ResultStatusFailed     = "failed"
	ResultStatusCanceled   = "canceled"

	AssetRoleSource    = "source"    // 源图（服装提取的买家秀 / 换姿势的原图）
	AssetRoleModel     = "model"     // 模特图
	AssetRoleGarment   = "garment"   // 服装平铺图
	AssetRoleReference = "reference" // 姿势参考图

	// ConstraintVersion 是硬约束预设的版本号，随预设文案一起改，用于结果回溯。
	ConstraintVersion = "apparel-constraint-v1"

	// MaxInFlightTasks 单个企业同时在途的任务上限，防止一次点爆图片模型额度。
	MaxInFlightTasks = 5

	MaxUserInstructionRunes = 500
	MaxConstraintRunes      = 4000
	MaxErrorMessageRunes    = 900
)

// Task 是一次服饰原子操作的任务。
type Task struct {
	global.GVA_MODEL
	OrgID             *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属公司租户ID"`
	SourceOrgID       *uint      `json:"sourceOrgId" gorm:"column:source_org_id;not null;index;comment:发起时的登录组织ID"`
	OwnerID           uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	Operation         string     `json:"operation" gorm:"column:operation;size:32;not null;index;comment:原子操作类型"`
	Status            string     `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	OutputCount       int        `json:"outputCount" gorm:"column:output_count;not null;comment:计划输出数量"`
	ResultCount       int        `json:"resultCount" gorm:"column:result_count;not null;default:0;comment:成功结果数量"`
	OutputWidth       int        `json:"outputWidth" gorm:"column:output_width;not null;comment:输出宽度"`
	OutputHeight      int        `json:"outputHeight" gorm:"column:output_height;not null;comment:输出高度"`
	UserInstruction   string     `json:"userInstruction" gorm:"column:user_instruction;type:text;comment:用户补充说明"`
	ConstraintText    string     `json:"constraintText" gorm:"column:constraint_text;type:text;comment:实际下发的硬约束全文"`
	ConstraintVersion string     `json:"constraintVersion" gorm:"column:constraint_version;size:64;comment:硬约束预设版本"`
	ImageModelID      *uint      `json:"imageModelId" gorm:"column:image_model_id;comment:图片模型ID"`
	ImageModelName    string     `json:"imageModelName" gorm:"column:image_model_name;size:255;comment:图片模型名称快照"`
	ErrorMessage      string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion      int        `json:"-" gorm:"column:queue_version;not null;default:1;comment:队列幂等版本"`
	StartedAt         *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt        *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Task) TableName() string { return "apparel_visual_tasks" }

// TaskAsset 是任务的输入素材，Role 决定它在提示词里扮演什么角色，Position 决定顺序。
type TaskAsset struct {
	global.GVA_MODEL
	TaskID   uint   `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_av_task_role_position;uniqueIndex:idx_av_task_asset;comment:任务ID"`
	AssetID  uint   `json:"assetId" gorm:"column:asset_id;not null;index;uniqueIndex:idx_av_task_asset;comment:素材ID"`
	Role     string `json:"role" gorm:"column:role;size:32;not null;index;uniqueIndex:idx_av_task_role_position;comment:素材角色"`
	Position int    `json:"position" gorm:"column:position;not null;uniqueIndex:idx_av_task_role_position;comment:角色内顺序"`
}

func (TaskAsset) TableName() string { return "apparel_visual_task_assets" }

// Result 是一个输出槽位，失败可以单独重试而不重跑整个任务。
type Result struct {
	global.GVA_MODEL
	TaskID           uint       `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_av_task_slot;comment:任务ID"`
	Slot             int        `json:"slot" gorm:"column:slot;not null;uniqueIndex:idx_av_task_slot;comment:结果槽位序号"`
	GeneratedAssetID *uint      `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成素材ID"`
	Prompt           string     `json:"prompt" gorm:"column:prompt;type:text;comment:实际生图提示词"`
	Status           string     `json:"status" gorm:"column:status;size:32;not null;index;comment:结果状态"`
	ModelID          *uint      `json:"modelId" gorm:"column:model_id;comment:图片模型ID"`
	ModelName        string     `json:"modelName" gorm:"column:model_name;size:255;comment:图片模型名称"`
	ErrorMessage     string     `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	QueueVersion     int        `json:"-" gorm:"column:queue_version;not null;default:1;comment:队列幂等版本"`
	StartedAt        *time.Time `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt       *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Result) TableName() string { return "apparel_visual_results" }
