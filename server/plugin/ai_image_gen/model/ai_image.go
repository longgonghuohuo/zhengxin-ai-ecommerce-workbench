package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AiImage AI图片生成任务
type AiImage struct {
	global.GVA_MODEL
	ModelID      *uint  `json:"modelId" gorm:"column:model_id;comment:model_manager图片模型ID;index"`
	Model        string `json:"model" gorm:"column:model;comment:模型名称;not null"`
	TaskID       string `json:"taskId" gorm:"column:task_id;comment:任务ID;index"`
	Action       string `json:"action" gorm:"column:action;comment:操作类型(generate/edit);not null"`
	Prompt       string `json:"prompt" gorm:"column:prompt;type:text;comment:提示词"`
	AspectRatio  string `json:"aspectRatio" gorm:"column:aspect_ratio;comment:宽高比"`
	SourceImages string `json:"sourceImages" gorm:"column:source_images;type:text;comment:原始图片URL列表(JSON)"`
	ResultImages string `json:"resultImages" gorm:"column:result_images;type:text;comment:生成图片URL列表(JSON)"`
	Status       string `json:"status" gorm:"column:status;comment:状态(pending/processing/completed/failed/unknown);not null;default:pending;index"`
	ErrorMessage string `json:"errorMessage" gorm:"column:error_message;type:text;comment:错误信息"`
	// PrivateContent 标记服务端可信调用方提交的私密任务；不向 API 响应暴露。
	PrivateContent bool `json:"-" gorm:"column:private_content;not null;default:false;comment:私密内容任务不持久化提示词或原始错误"`
	// BizRef 业务来源标识（如 xhs 草稿某配图槽位）。用于「只看这张图的生成历史」按来源过滤；空=通用生成。
	BizRef    string `json:"bizRef" gorm:"column:biz_ref;index;comment:业务来源标识(按来源过滤生成历史)"`
	CreatedBy *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
	// OrgID 创建者所属组织（建任务时从 JWT 捕获），生成成功后据此扣组织积分；异步完成时 gin 上下文已失效故须落库。
	OrgID       *uint      `json:"orgId" gorm:"column:org_id;comment:创建者组织ID(用于AI积分扣费)"`
	CompletedAt *time.Time `json:"completedAt" gorm:"column:completed_at;comment:完成时间"`
	// ProviderBoundaryTracked distinguishes new tasks with an explicit paid-call boundary
	// from legacy processing rows created before the boundary existed.
	ProviderBoundaryTracked bool       `json:"-" gorm:"column:provider_boundary_tracked;not null;default:false;comment:是否启用供应商调用边界跟踪"`
	ProviderAttemptedAt     *time.Time `json:"-" gorm:"column:provider_attempted_at;index;comment:供应商付费请求开始时间"`
	// Billing state is separate from generation state: a delivered image can have a failed or
	// unknown charge. Stable codes only are exposed; raw database/provider errors are never stored.
	BillingStatus         string     `json:"billingStatus" gorm:"column:billing_status;not null;default:pending;index;comment:计费状态(pending/processing/succeeded/failed/unknown)"`
	BillingQuantity       int        `json:"billingQuantity" gorm:"column:billing_quantity;not null;default:0;comment:计费用量快照(图片张数)"`
	BillingIntendedPoints int        `json:"billingIntendedPoints" gorm:"column:billing_intended_points;not null;default:0;comment:供应商结果收口时的应扣积分快照"`
	ChargedPoints         int        `json:"chargedPoints" gorm:"column:charged_points;not null;default:0;comment:已确认扣除的积分"`
	BillingErrorCode      string     `json:"billingErrorCode" gorm:"column:billing_error_code;size:64;comment:稳定计费错误码"`
	BillingAttemptedAt    *time.Time `json:"billingAttemptedAt" gorm:"column:billing_attempted_at;comment:计费尝试时间"`
	BilledAt              *time.Time `json:"billedAt" gorm:"column:billed_at;comment:扣费确认时间"`
}

func (AiImage) TableName() string {
	return "xhs_ai_images"
}

// 任务状态常量
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
	// StatusUnknown means the paid provider-call boundary was crossed but the
	// process lost the definitive outcome. It is terminal for automatic replay.
	StatusUnknown = "unknown"
)

// Billing status constants intentionally do not imply that a failed/unknown charge may be
// retried. Reconciliation is read-only against the immutable related-order ledger.
const (
	BillingPending    = "pending"
	BillingProcessing = "processing"
	BillingSucceeded  = "succeeded"
	BillingFailed     = "failed"
	BillingUnknown    = "unknown"
)

// 操作类型常量
const (
	ActionGenerate = "generate"
	ActionEdit     = "edit"
)

// 宽高比常量
const (
	AspectRatio1_1  = "1:1"
	AspectRatio16_9 = "16:9"
	AspectRatio9_16 = "9:16"
	AspectRatio4_3  = "4:3"
	AspectRatio3_4  = "3:4"
	AspectRatio21_9 = "21:9"
	AspectRatio9_21 = "9:21"
)
