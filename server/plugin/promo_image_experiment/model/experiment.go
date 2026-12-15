package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

// ExperimentConditions 经营条件表：图以外的混杂变量。
// 记录它们的目的是在解释结果时能识别「点击变化是否可能来自图外因素」。
type ExperimentConditions struct {
	Keywords    string `json:"keywords"`    // 词包
	TrafficFrom string `json:"trafficFrom"` // 流量来源
	Placement   string `json:"placement"`   // 位置
	Audience    string `json:"audience"`    // 受众
	Price       string `json:"price"`       // 价格
	Promotion   string `json:"promotion"`   // 促销
	Stock       string `json:"stock"`       // 库存
	Competition string `json:"competition"` // 竞争环境
}

// ExperimentJudgement 运营判断表：每轮只确认一个主假设。
type ExperimentJudgement struct {
	TargetAudience string `json:"targetAudience"` // 目标人群
	Buyer          string `json:"buyer"`          // 购买者
	User           string `json:"user"`           // 使用者
	CoreScene      string `json:"coreScene"`      // 核心场景
	PainPoint      string `json:"painPoint"`      // 痛点
	SellingPoint   string `json:"sellingPoint"`   // 主卖点
}

// ExperimentPowerCheck 功效预检结果。
// Verdict 为 underpowered 时，说明这一轮从设计上就判不出输赢。
type ExperimentPowerCheck struct {
	BaselineUctr      float64 `json:"baselineUctr"`
	MdePt             float64 `json:"mdePt"`             // 期望检出的最小提升（百分点）
	RequiredUVPerArm  int     `json:"requiredUvPerArm"`  // 达到该提升所需的每组曝光UV
	ProjectedUVPerArm float64 `json:"projectedUvPerArm"` // 按预计总流量与版本数推算的每组曝光UV
	DetectableLiftPt  float64 `json:"detectableLiftPt"`  // 当前设计实际能检出的最小提升
	ArmCount          int     `json:"armCount"`
	Verdict           string  `json:"verdict"` // ok / underpowered
	Note              string  `json:"note"`
}

// 功效预检结论取值。
const (
	PowerVerdictOK           = "ok"
	PowerVerdictUnderpowered = "underpowered"
)

// Experiment 一轮 A/B 实验。判定只在单个实验内做，不跨实验比较——
// 这是「只在同 SKU、同时间窗、同实验内比较」的结构性保证。
type Experiment struct {
	global.GVA_MODEL
	OrgID           *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	OwnerID         uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:创建人用户ID"`
	ProductID       *uint          `json:"productId" gorm:"column:product_id;not null;index;comment:产品事实ID"`
	Name            string         `json:"name" gorm:"column:name;size:255;not null;comment:实验名称"`
	Hypothesis      string         `json:"hypothesis" gorm:"column:hypothesis;type:text;not null;comment:本轮唯一主假设"`
	WindowStart     *time.Time     `json:"windowStart" gorm:"column:window_start;comment:实验开始时间"`
	WindowEnd       *time.Time     `json:"windowEnd" gorm:"column:window_end;comment:实验结束时间"`
	MinDays         int            `json:"minDays" gorm:"column:min_days;not null;default:14;comment:最短观察天数"`
	TrafficSplit    datatypes.JSON `json:"trafficSplit" swaggertype:"object" gorm:"column:traffic_split;type:jsonb;not null;default:'{}';comment:各版本流量配比"`
	Conditions      datatypes.JSON `json:"conditions" swaggertype:"object" gorm:"column:conditions;type:jsonb;not null;default:'{}';comment:经营条件表"`
	Judgement       datatypes.JSON `json:"judgement" swaggertype:"object" gorm:"column:judgement;type:jsonb;not null;default:'{}';comment:运营判断表"`
	PowerCheck      datatypes.JSON `json:"powerCheck" swaggertype:"object" gorm:"column:power_check;type:jsonb;not null;default:'{}';comment:功效预检结果"`
	ComparisonCount int            `json:"comparisonCount" gorm:"column:comparison_count;not null;default:0;comment:纳入判定的比较次数，Bonferroni分母"`
	Status          string         `json:"status" gorm:"column:status;size:32;not null;index;comment:draft running settled invalid"`
	SettledAt       *time.Time     `json:"settledAt" gorm:"column:settled_at;comment:结单时间"`
}

func (Experiment) TableName() string { return "promo_image_experiments" }
