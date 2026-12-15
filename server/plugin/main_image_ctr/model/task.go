package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	StatusQueued        = "queued"
	StatusProcessing    = "processing"
	StatusSucceeded     = "succeeded"
	StatusFailed        = "failed"
	StatusBillingFailed = "billing_failed"

	BillingPending = "pending"
	BillingCharged = "charged"
	BillingFailed  = "failed"

	GoalClickThroughRate = "click_through_rate"
)

type Task struct {
	global.GVA_MODEL
	OrgID               *uint      `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	SourceOrgID         *uint      `json:"sourceOrgId" gorm:"column:source_org_id;index;comment:发起时所在组织节点ID"`
	OwnerID             uint       `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	ProductID           *uint      `json:"productId" gorm:"column:product_id;index;comment:企业视觉资产商品ID"`
	Status              string     `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	ProductName         string     `json:"productName" gorm:"column:product_name;size:255;not null"`
	ProductCategory     string     `json:"productCategory" gorm:"column:product_category;size:128;not null"`
	Platform            string     `json:"platform" gorm:"column:platform;size:32;not null"`
	ProductPrice        string     `json:"productPrice" gorm:"column:product_price;size:64"`
	TargetAudience      string     `json:"targetAudience" gorm:"column:target_audience;size:1000"`
	SellingPoints       string     `json:"sellingPoints" gorm:"column:selling_points;size:2000;not null"`
	UsageScene          string     `json:"usageScene" gorm:"column:usage_scene;size:1000"`
	Placement           string     `json:"placement" gorm:"column:placement;size:32;not null"`
	Goal                string     `json:"goal" gorm:"column:goal;size:64;not null"`
	ImageCount          int        `json:"imageCount" gorm:"column:image_count;not null"`
	Confidence          string     `json:"confidence" gorm:"column:confidence;size:16"`
	HighestScore        int        `json:"highestScore" gorm:"column:highest_score;default:0"`
	RecommendedPosition int        `json:"recommendedPosition" gorm:"column:recommended_position;default:0"`
	AnalysisPoints      int        `json:"analysisPoints" gorm:"column:analysis_points;not null"`
	BillingStatus       string     `json:"billingStatus" gorm:"column:billing_status;size:32;not null;index"`
	QueueVersion        int        `json:"-" gorm:"column:queue_version;not null;default:1"`
	ModelID             *uint      `json:"modelId" gorm:"column:model_id"`
	ModelName           string     `json:"modelName" gorm:"column:model_name;size:255"`
	PromptVersion       string     `json:"promptVersion" gorm:"column:prompt_version;size:64"`
	ErrorMessage        string     `json:"errorMessage" gorm:"column:error_message;size:1000"`
	StartedAt           *time.Time `json:"startedAt" gorm:"column:started_at"`
	FinishedAt          *time.Time `json:"finishedAt" gorm:"column:finished_at"`
}

func (Task) TableName() string { return "main_image_ctr_tasks" }

type TaskImage struct {
	global.GVA_MODEL
	TaskID               uint           `json:"taskId" gorm:"column:task_id;not null;index;uniqueIndex:idx_main_image_ctr_task_position"`
	AssetID              uint           `json:"assetId" gorm:"column:asset_id;not null;index"`
	AssetVersionID       *uint          `json:"assetVersionId" gorm:"column:asset_version_id;index;comment:企业视觉资产版本ID"`
	Position             int            `json:"position" gorm:"column:position;not null;uniqueIndex:idx_main_image_ctr_task_position"`
	Role                 string         `json:"role" gorm:"column:role;size:16"`
	Confidence           string         `json:"confidence" gorm:"column:confidence;size:16"`
	Score                int            `json:"score" gorm:"column:score;default:0"`
	Grade                string         `json:"grade" gorm:"column:grade;size:4"`
	PrimaryAdvice        string         `json:"primaryAdvice" gorm:"column:primary_advice;size:1000"`
	RecognitionScore     int            `json:"recognitionScore" gorm:"column:recognition_score;default:0"`
	SellingPointScore    int            `json:"sellingPointScore" gorm:"column:selling_point_score;default:0"`
	PlatformFitScore     int            `json:"platformFitScore" gorm:"column:platform_fit_score;default:0"`
	ProfessionalScore    int            `json:"professionalScore" gorm:"column:professional_score;default:0"`
	ClickMotivationScore int            `json:"clickMotivationScore" gorm:"column:click_motivation_score;default:0"`
	VisualAppealScore    int            `json:"visualAppealScore" gorm:"column:visual_appeal_score;default:0"`
	Strengths            datatypes.JSON `json:"strengths" gorm:"column:strengths;type:jsonb;not null;default:'[]'"`
	Suggestions          datatypes.JSON `json:"suggestions" gorm:"column:suggestions;type:jsonb;not null;default:'[]'"`
	GenerationPrompt     string         `json:"generationPrompt" gorm:"column:generation_prompt;type:text"`
	RawResult            datatypes.JSON `json:"-" gorm:"column:raw_result;type:jsonb;not null;default:'{}'"`
}

func (TaskImage) TableName() string { return "main_image_ctr_task_images" }
