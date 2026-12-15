package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	TaskStatusAnalysisQueued = "analysis_queued"
	TaskStatusAnalyzing      = "analyzing"
	TaskStatusAnalysisReady  = "analysis_ready"
	TaskStatusPlanning       = "planning"
	TaskStatusPlansReady     = "plans_ready"
	TaskStatusGenerating     = "generating"
	TaskStatusCompleted      = "completed"
	TaskStatusFailed         = "failed"

	PlanStatusDraft      = "draft"
	PlanStatusBlocked    = "blocked"
	PlanStatusQueued     = "queued"
	PlanStatusProcessing = "processing"
	PlanStatusSucceeded  = "succeeded"
	PlanStatusFailed     = "failed"

	MaxInFlightTasks           = 3
	MaxActiveGenerationsPerOrg = 5
	PromptVersion              = "main-image-fission@direct-v2.1.1"
)

// Task 爆款主图裂变持久化任务。
type Task struct {
	global.GVA_MODEL
	OrgID                        *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:公司租户ID"`
	SourceOrgID                  *uint          `json:"sourceOrgId" gorm:"column:source_org_id;not null;index;comment:发起组织节点ID"`
	OwnerID                      uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	ProductAssetID               uint           `json:"productAssetId" gorm:"column:product_asset_id;not null;index;comment:产品白底图素材ID"`
	ReferenceAssetID             uint           `json:"referenceAssetId" gorm:"column:reference_asset_id;not null;index;comment:参考爆款图素材ID"`
	SpokespersonAssetID          *uint          `json:"spokespersonAssetId,omitempty" gorm:"column:spokesperson_asset_id;index;comment:可选代言人素材ID"`
	SpokespersonSignatureAssetID *uint          `json:"spokespersonSignatureAssetId,omitempty" gorm:"column:spokesperson_signature_asset_id;index;comment:代言人签名素材ID"`
	RulePack                     string         `json:"rulePack" gorm:"column:rule_pack;size:64;not null;index;comment:规则包ID"`
	Status                       string         `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	Direction                    string         `json:"direction" gorm:"column:direction;size:64;comment:裂变方向"`
	PlanCount                    int            `json:"planCount" gorm:"column:plan_count;not null;default:0;comment:方案数量"`
	CopyOptions                  datatypes.JSON `json:"copyOptions" gorm:"column:copy_options;type:jsonb;not null;default:'{}';comment:文案选项快照"`
	Analysis                     datatypes.JSON `json:"analysis" gorm:"column:analysis;type:jsonb;not null;default:'{}';comment:参考图结构化分析"`
	VisionModelID                *uint          `json:"visionModelId" gorm:"column:vision_model_id;comment:视觉模型ID"`
	VisionModelName              string         `json:"visionModelName" gorm:"column:vision_model_name;size:255;comment:视觉模型名称"`
	ImageModelID                 *uint          `json:"imageModelId" gorm:"column:image_model_id;comment:图片模型ID"`
	ImageModelName               string         `json:"imageModelName" gorm:"column:image_model_name;size:255;comment:图片模型名称"`
	PromptVersion                string         `json:"promptVersion" gorm:"column:prompt_version;size:128;not null;comment:提示词版本"`
	QueueVersion                 int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:分析与扩展队列幂等版本"`
	ErrorMessage                 string         `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	StartedAt                    *time.Time     `json:"startedAt" gorm:"column:started_at;comment:当前阶段开始时间"`
	FinishedAt                   *time.Time     `json:"finishedAt" gorm:"column:finished_at;comment:完成时间"`
}

func (Task) TableName() string { return "main_image_fission_tasks" }

// Plan 裂变方案及其生成状态。
type Plan struct {
	global.GVA_MODEL
	OrgID             *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:公司租户ID"`
	TaskID            uint           `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_mif_task_position;comment:所属任务ID"`
	Position          int            `json:"position" gorm:"column:position;not null;uniqueIndex:idx_mif_task_position;comment:方案顺序"`
	NewFormula        string         `json:"newFormula" gorm:"column:new_formula;size:500;not null;comment:新爆款公式"`
	Title             string         `json:"title" gorm:"column:title;size:500;not null;comment:方案标题"`
	Inherited         string         `json:"inherited" gorm:"column:inherited;type:text;comment:从参考图继承内容"`
	Changed           string         `json:"changed" gorm:"column:changed;type:text;comment:本方案变化内容"`
	TargetsWeakness   string         `json:"targetsWeakness" gorm:"column:targets_weakness;type:text;comment:针对的5A断裂点"`
	SceneDesc         string         `json:"sceneDesc" gorm:"column:scene_desc;type:text;comment:场景描述"`
	SubjectDesc       string         `json:"subjectDesc" gorm:"column:subject_desc;type:text;comment:主体描述"`
	Atmosphere        string         `json:"atmosphere" gorm:"column:atmosphere;type:text;comment:氛围"`
	Composition       string         `json:"composition" gorm:"column:composition;type:text;comment:构图"`
	TextOverlay       string         `json:"textOverlay" gorm:"column:text_overlay;type:text;comment:叠字"`
	TextBlocks        datatypes.JSON `json:"textBlocks" gorm:"column:text_blocks;type:jsonb;not null;default:'[]';comment:结构化文字块"`
	ImagePrompt       string         `json:"imagePrompt" gorm:"column:image_prompt;type:text;not null;comment:程序拼装的只读图片提示词"`
	Validation        datatypes.JSON `json:"validation" gorm:"column:validation;type:jsonb;not null;default:'[]';comment:服务端校验结果"`
	PromptEditVersion int            `json:"promptEditVersion" gorm:"column:prompt_edit_version;not null;default:1;comment:简报编辑版本"`
	PromptDirty       bool           `json:"promptDirty" gorm:"column:prompt_dirty;not null;default:false;comment:结果后简报是否修改"`
	Status            string         `json:"status" gorm:"column:status;size:32;not null;index;comment:生成状态"`
	LayoutReview      datatypes.JSON `json:"layoutReview" gorm:"column:layout_review;type:jsonb;not null;default:'{}';comment:成图构图检查与实际原图位置"`
	AssetLockVersion  string         `json:"assetLockVersion" gorm:"column:asset_lock_version;size:64;comment:实际成图原始素材合成版本，历史结果为空"`
	GeneratedAssetID  *uint          `json:"generatedAssetId" gorm:"column:generated_asset_id;index;comment:生成素材ID"`
	ModelID           *uint          `json:"modelId" gorm:"column:model_id;comment:实际图片模型ID"`
	ModelName         string         `json:"modelName" gorm:"column:model_name;size:255;comment:实际图片模型名称"`
	QueueVersion      int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:出图队列幂等版本"`
	ErrorMessage      string         `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近错误"`
	StartedAt         *time.Time     `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt        *time.Time     `json:"finishedAt" gorm:"column:finished_at;comment:完成时间"`
}

func (Plan) TableName() string { return "main_image_fission_plans" }
