package request

import (
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
)

// ---- 产品事实 ----

type CreateProductRequest struct {
	Platform string             `json:"platform" binding:"required,oneof=jd"`
	SKU      string             `json:"sku" binding:"required,max=64"`
	Name     string             `json:"name" binding:"required,max=255"`
	Category string             `json:"category" binding:"max=128"`
	Facts    model.ProductFacts `json:"facts"`
}

type UpdateProductRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
	CreateProductRequest
}

type ProductListSearch struct {
	commonRequest.PageInfo
	Keyword string `json:"keyword" form:"keyword" binding:"max=128"`
}

// ---- 进料 ----

type CreateIntakeRequest struct {
	ProductID *uint  `json:"productId" form:"productId" binding:"omitempty,gt=0"`
	Kind      string `json:"kind" form:"kind" binding:"required,oneof=excel images text metrics"`
	RawText   string `json:"rawText" form:"rawText" binding:"max=200000"`
}

type IntakeListSearch struct {
	commonRequest.PageInfo
	Status string `json:"status" form:"status" binding:"omitempty,oneof=parsing awaiting_confirm confirmed rejected failed"`
}

// ConfirmIntakeRequest 确认解析结果。
// ProductID 必填：进料时可以还没选 SKU，但入库前必须归属到一个产品事实，
// 否则实验就失去了「什么能改、什么不能改」的基准。
type ConfirmIntakeRequest struct {
	ID        uint `json:"id" binding:"required,gt=0"`
	ProductID uint `json:"productId" binding:"required,gt=0"`
}

// ---- 实验 ----

type CreateExperimentRequest struct {
	ProductID   uint                       `json:"productId" binding:"required,gt=0"`
	Name        string                     `json:"name" binding:"required,max=255"`
	Hypothesis  string                     `json:"hypothesis" binding:"required,max=2000"`
	WindowStart string                     `json:"windowStart" binding:"omitempty"`
	WindowEnd   string                     `json:"windowEnd" binding:"omitempty"`
	MinDays     int                        `json:"minDays" binding:"omitempty,min=1,max=180"`
	Conditions  model.ExperimentConditions `json:"conditions"`
	Judgement   model.ExperimentJudgement  `json:"judgement"`
}

type UpdateExperimentRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
	CreateExperimentRequest
}

type ExperimentListSearch struct {
	commonRequest.PageInfo
	ProductID uint   `json:"productId" form:"productId" binding:"omitempty,gt=0"`
	Status    string `json:"status" form:"status" binding:"omitempty,oneof=draft running settled invalid"`
	Verdict   string `json:"verdict" form:"verdict" binding:"omitempty,oneof=pending winner loser no_conclusion invalid_test"`
}

// CheckExperimentPowerRequest 开测前的功效预检。
// ProjectedTotalUV 是这轮预计能拿到的总曝光 UV，会按版本数平分。
type CheckExperimentPowerRequest struct {
	BaselineUctr     float64 `json:"baselineUctr" binding:"required,gt=0,lt=1"`
	MdePt            float64 `json:"mdePt" binding:"required,gt=0,lt=100"`
	ArmCount         int     `json:"armCount" binding:"required,min=2,max=10"`
	ProjectedTotalUV float64 `json:"projectedTotalUv" binding:"required,gt=0"`
}

type ExperimentIDRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
}

// ---- 版本 ----

// CreateVariantRequest 登记一个已有素材作为版本。
// 对照组不填 ChangedElement；实验组必须填，且 FixedElements 不能为空——
// 一张候选图只承担一个主假设，其余项必须明确保持不变。
type CreateVariantRequest struct {
	ExperimentID   uint     `json:"experimentId" binding:"required,gt=0"`
	AssetID        uint     `json:"assetId" binding:"required,gt=0"`
	Label          string   `json:"label" binding:"required,max=64"`
	Role           string   `json:"role" binding:"required,oneof=control challenger"`
	ChangedElement string   `json:"changedElement" binding:"omitempty,oneof=audience scene_painpoint selling_point proof visual_hierarchy copy promo_position"`
	ChangedDetail  string   `json:"changedDetail" binding:"max=2000"`
	FixedElements  []string `json:"fixedElements" binding:"omitempty,dive,max=200"`
	// SingleVariable 由使用者确认「这一版相对对照组只改了这一项」。
	// 不勾就记 compound，结论只能说复合结构方向。
	SingleVariable bool `json:"singleVariable"`
}

// ImportFissionPlansRequest 把「爆款主图裂变」产出的方案拉上测试台。
//
// 单变量的收敛发生在这一步：裂变负责发散出多个方向，
// 上测试台之前必须说清这一版在测哪一项，否则结论无法归因。
type ImportFissionPlansRequest struct {
	ExperimentID uint                    `json:"experimentId" binding:"required,gt=0"`
	Plans        []ImportFissionPlanItem `json:"plans" binding:"required,min=1,max=10,dive"`
}

type ImportFissionPlanItem struct {
	PlanID         uint     `json:"planId" binding:"required,gt=0"`
	Label          string   `json:"label" binding:"required,max=64"`
	Role           string   `json:"role" binding:"required,oneof=control challenger"`
	ChangedElement string   `json:"changedElement" binding:"omitempty,oneof=audience scene_painpoint selling_point proof visual_hierarchy copy promo_position"`
	ChangedDetail  string   `json:"changedDetail" binding:"max=2000"`
	FixedElements  []string `json:"fixedElements" binding:"omitempty,dive,max=200"`
	SingleVariable bool     `json:"singleVariable"`
}

type FissionTaskListSearch struct {
	Limit int `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
}

type FissionPlanListSearch struct {
	TaskID uint `json:"taskId" form:"taskId" binding:"required,gt=0"`
}

type VariantIDRequest struct {
	ID uint `json:"id" binding:"required,gt=0"`
}

type VariantListSearch struct {
	ExperimentID uint `json:"experimentId" form:"experimentId" binding:"required,gt=0"`
}

// FillVariantMetricsRequest 回填平台真实数据。
// 守门指标可以留空，但留空的后果是这一版最高只能判到 no_conclusion。
type FillVariantMetricsRequest struct {
	ID             uint    `json:"id" binding:"required,gt=0"`
	ImpressionPV   float64 `json:"impressionPv" binding:"omitempty,gte=0"`
	ImpressionUV   float64 `json:"impressionUv" binding:"required,gt=0"`
	ClickPV        float64 `json:"clickPv" binding:"omitempty,gte=0"`
	ClickUV        float64 `json:"clickUv" binding:"omitempty,gte=0"`
	AddToCartRate  float64 `json:"addToCartRate" binding:"omitempty,gte=0"`
	ConversionRate float64 `json:"conversionRate" binding:"omitempty,gte=0"`
	GMV            float64 `json:"gmv" binding:"omitempty,gte=0"`
}
