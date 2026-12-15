package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AigSchemePlan 一次「策划批次」：一组素材 + 一个场景 → LLM 产出 N 条可执行方案。
// 拆成 plan/scheme 两张表的原因：策划是一次 LLM 调用产出多条结果，用户要能逐条勾选后再决定生图，
// 中间态必须落库，否则刷新就丢，也没法「先出方案、隔天再生图」。
type AigSchemePlan struct {
	global.GVA_MODEL
	Scene       string `json:"scene" gorm:"column:scene;comment:场景(main_image/detail/sku/buyer_show/storyboard);not null;index"`
	Title       string `json:"title" gorm:"column:title;comment:批次标题"`
	ProductInfo string `json:"productInfo" gorm:"column:product_info;type:text;comment:产品信息与卖点"`
	Demand      string `json:"demand" gorm:"column:demand;type:text;comment:本次画面要求"`
	// Materials 按角色分槽的素材(JSON, []request.MaterialSlot)；生图时原样复用，保证策划与生图看到同一批素材
	Materials string `json:"-" gorm:"column:materials;type:text;comment:素材角色槽(JSON)"`
	// Vars 模板占位符取值(JSON, map[string]string)
	Vars string `json:"-" gorm:"column:vars;type:text;comment:模板变量(JSON)"`

	TemplateID  uint   `json:"templateId" gorm:"column:template_id;comment:生图使用的提示词模板ID"`
	ModelID     uint   `json:"modelId" gorm:"column:model_id;comment:model_manager图片模型ID;index"`
	Model       string `json:"model" gorm:"column:model;comment:生图模型"`
	AspectRatio string `json:"aspectRatio" gorm:"column:aspect_ratio;comment:画面比例"`
	Count       int    `json:"count" gorm:"column:count;comment:策划方案条数;default:4"`

	Status       string     `json:"status" gorm:"column:status;comment:状态(planning/ready/failed);not null;default:planning;index"`
	ErrorMessage string     `json:"errorMessage" gorm:"column:error_message;type:text;comment:错误信息"`
	CompletedAt  *time.Time `json:"completedAt" gorm:"column:completed_at;comment:策划完成时间"`

	OrgID     *uint `json:"orgId" gorm:"column:org_id;comment:组织ID(组织级隔离);index"`
	CreatedBy *uint `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`

	Schemes []AigScheme `json:"schemes" gorm:"-"`
}

func (AigSchemePlan) TableName() string {
	return "aig_scheme_plans"
}

// AigScheme 单条可执行方案。Content 是最终要喂给生图模型的方案正文。
type AigScheme struct {
	global.GVA_MODEL
	PlanID  uint   `json:"planId" gorm:"column:plan_id;comment:所属策划批次;not null;index"`
	Seq     int    `json:"seq" gorm:"column:seq;comment:批次内序号;default:0"`
	Title   string `json:"title" gorm:"column:title;comment:方案标题"`
	Intent  string `json:"intent" gorm:"column:intent;type:text;comment:设计意图(给人看)"`
	Content string `json:"content" gorm:"column:content;type:text;comment:方案正文(拼进生图提示词)"`
	Copy    string `json:"copy" gorm:"column:copy_text;type:text;comment:画面文案与排版"`

	Selected bool   `json:"selected" gorm:"column:selected;comment:是否勾选生图;default:false"`
	Status   string `json:"status" gorm:"column:status;comment:状态(draft/generating/completed/failed);not null;default:draft;index"`
	// ImageID 生成任务 ai_images 主键；一条方案对应一次生图任务
	ImageID      *uint  `json:"imageId" gorm:"column:image_id;comment:生成任务ID"`
	ResultImage  string `json:"resultImage" gorm:"column:result_image;type:text;comment:生成结果图URL(冗余,便于列表直出)"`
	ErrorMessage string `json:"errorMessage" gorm:"column:error_message;type:text;comment:错误信息"`

	OrgID     *uint `json:"orgId" gorm:"column:org_id;comment:组织ID(组织级隔离);index"`
	CreatedBy *uint `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (AigScheme) TableName() string {
	return "aig_schemes"
}

// 策划批次状态
const (
	SchemePlanPlanning = "planning"
	SchemePlanReady    = "ready"
	SchemePlanFailed   = "failed"
)

// 方案状态
const (
	SchemeDraft      = "draft"
	SchemeGenerating = "generating"
	SchemeCompleted  = "completed"
	SchemeFailed     = "failed"
)
