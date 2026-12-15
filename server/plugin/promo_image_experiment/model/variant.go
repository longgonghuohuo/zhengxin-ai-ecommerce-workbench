package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// Variant 一个实验版本，即上测试台的一张主图。
//
// 图不是这里生成的：候选图由「爆款主图裂变」(main_image_fission) 产出，
// 本插件通过 SourcePlanID 把它拉进实验。这样归因信息来自生成时的设计意图
// （裂变方案自己就知道继承了什么、改了什么），而不是事后再让模型看图去猜。
//
// 两条硬约束体现在字段上：
//  1. 挑战者必须声明 ChangedElement 与 FixedElements —— 一张候选图只承担一个主假设；
//  2. Verdict 默认 pending，只能由结单流程基于已回填的真实数据写入 ——
//     裂变生成的图永远无法自己变成 winner。
type Variant struct {
	global.GVA_MODEL
	OrgID        *uint  `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	OwnerID      uint   `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建人用户ID"`
	ExperimentID uint   `json:"experimentId" gorm:"column:experiment_id;not null;index;uniqueIndex:idx_pie_variant_position;comment:所属实验ID"`
	Position     int    `json:"position" gorm:"column:position;not null;uniqueIndex:idx_pie_variant_position;comment:版本顺序"`
	Label        string `json:"label" gorm:"column:label;size:64;not null;comment:对照组 实验组1 等"`
	Role         string `json:"role" gorm:"column:role;size:16;not null;index;comment:control challenger"`
	AssetID      uint   `json:"assetId" gorm:"column:asset_id;not null;index;comment:媒体库素材ID"`

	// 与裂变插件的衔接点。SourcePlanID 指向 main_image_fission_plans，
	// 后面三个字段是从该方案带过来的设计意图快照——裂变任务日后被删也不影响证据完整性。
	SourcePlanID      *uint  `json:"sourcePlanId" gorm:"column:source_plan_id;index;comment:来源裂变方案ID"`
	SourceTaskID      *uint  `json:"sourceTaskId" gorm:"column:source_task_id;index;comment:来源裂变任务ID"`
	InheritedFromRef  string `json:"inheritedFromRef" gorm:"column:inherited_from_ref;type:text;comment:该方案从参考图继承的内容"`
	ChangedFromRef    string `json:"changedFromRef" gorm:"column:changed_from_ref;type:text;comment:该方案相对参考图变化的内容"`
	SourceImagePrompt string `json:"sourceImagePrompt" gorm:"column:source_image_prompt;type:text;comment:生成该图时实际使用的提示词"`

	ChangedElement string         `json:"changedElement" gorm:"column:changed_element;size:32;index;comment:本轮测的唯一变量，control为空"`
	ChangedDetail  string         `json:"changedDetail" gorm:"column:changed_detail;type:text;comment:具体测什么"`
	FixedElements  datatypes.JSON `json:"fixedElements" swaggertype:"array,string" gorm:"column:fixed_elements;type:jsonb;not null;default:'[]';comment:明确保持不变的项"`
	// EvidenceLevel 由导入时人工声明：裂变方案天然是多点变化，
	// 只有使用者明确确认「这一版相对对照组只改了这一项」才记 single。
	// compound 时结论不得归因到单一元素，只能说复合结构方向。
	EvidenceLevel string `json:"evidenceLevel" gorm:"column:evidence_level;size:16;not null;default:compound;comment:single compound"`

	// 真实回填数据。平台导出的实验组数值带小数，故一律用 float64。
	ImpressionPV   float64    `json:"impressionPv" gorm:"column:impression_pv;not null;default:0;comment:曝光PV"`
	ImpressionUV   float64    `json:"impressionUv" gorm:"column:impression_uv;not null;default:0;comment:曝光UV"`
	ClickPV        float64    `json:"clickPv" gorm:"column:click_pv;not null;default:0;comment:点击PV"`
	ClickUV        float64    `json:"clickUv" gorm:"column:click_uv;not null;default:0;comment:点击UV"`
	AddToCartRate  float64    `json:"addToCartRate" gorm:"column:add_to_cart_rate;not null;default:0;comment:守门指标 加购率"`
	ConversionRate float64    `json:"conversionRate" gorm:"column:conversion_rate;not null;default:0;comment:守门指标 成交转化率"`
	GMV            float64    `json:"gmv" gorm:"column:gmv;not null;default:0;comment:守门指标 GMV"`
	MetricSource   string     `json:"metricSource" gorm:"column:metric_source;size:16;comment:manual import"`
	MetricFilledAt *time.Time `json:"metricFilledAt" gorm:"column:metric_filled_at;comment:回填时间"`

	// 以下全部由服务端计算，不接受前端传入。
	Uctr            float64 `json:"uctr" gorm:"column:uctr;not null;default:0;comment:点击UV除以曝光UV"`
	LiftPt          float64 `json:"liftPt" gorm:"column:lift_pt;not null;default:0;comment:相对对照组的提升百分点"`
	ZScore          float64 `json:"zScore" gorm:"column:z_score;not null;default:0;comment:两比例z检验统计量"`
	PValue          float64 `json:"pValue" gorm:"column:p_value;not null;default:0;comment:双尾p值"`
	GuardrailResult string  `json:"guardrailResult" gorm:"column:guardrail_result;size:16;not null;default:missing;comment:pass fail missing"`
	Verdict         string  `json:"verdict" gorm:"column:verdict;size:32;not null;default:pending;index;comment:pending winner loser no_conclusion invalid_test"`
	VerdictReason   string  `json:"verdictReason" gorm:"column:verdict_reason;size:500;comment:中文可读判定理由"`

	Status string `json:"status" gorm:"column:status;size:32;not null;index;comment:draft in_test settled"`
}

func (Variant) TableName() string { return "promo_image_variants" }
