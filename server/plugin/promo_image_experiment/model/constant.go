package model

// 判定五态。只追加不删除：loser 与 no_conclusion 同样是证据资产。
const (
	VerdictPending      = "pending"
	VerdictWinner       = "winner"
	VerdictLoser        = "loser"
	VerdictNoConclusion = "no_conclusion"
	VerdictInvalidTest  = "invalid_test"
)

// 守门指标（加购率 / 成交转化率 / GMV）检查结果。
const (
	GuardrailPass    = "pass"
	GuardrailFail    = "fail"
	GuardrailMissing = "missing"
)

// 实验状态。
const (
	ExperimentStatusDraft   = "draft"
	ExperimentStatusRunning = "running"
	ExperimentStatusSettled = "settled"
	ExperimentStatusInvalid = "invalid"
)

// 版本状态。
//
// 本插件不自己生成图片——候选图由「爆款主图裂变」(main_image_fission) 产出，
// 这里只负责把它拉上测试台、跑完、判定。所以没有 generating 这类中间态。
const (
	VariantStatusDraft   = "draft"   // 刚登记，还没有真实数据
	VariantStatusInTest  = "in_test" // 已回填真实数据，等待结单
	VariantStatusSettled = "settled" // 已判定
)

// 版本角色：每个实验恰好一个 control。
const (
	VariantRoleControl    = "control"
	VariantRoleChallenger = "challenger"
)

// ChangedElement 单变量枚举：一张候选图只承担一个主假设。
// 复合变化只能得到「复合结构方向」，不能把胜负归因到单一元素。
const (
	ChangedAudience       = "audience"         // 人群
	ChangedScenePainPoint = "scene_painpoint"  // 痛点与场景
	ChangedSellingPoint   = "selling_point"    // 卖点
	ChangedProof          = "proof"            // 证明方式
	ChangedVisualH        = "visual_hierarchy" // 视觉层级
	ChangedCopy           = "copy"             // 文案表述
	ChangedPromoPosition  = "promo_position"   // 促销信息位置
)

// AllowedChangedElements 用于创建版本时校验，禁止自由填写。
var AllowedChangedElements = map[string]string{
	ChangedAudience:       "人群",
	ChangedScenePainPoint: "痛点与场景",
	ChangedSellingPoint:   "卖点",
	ChangedProof:          "证明方式",
	ChangedVisualH:        "视觉层级",
	ChangedCopy:           "文案表述",
	ChangedPromoPosition:  "促销信息位置",
}

// 进料类型与状态。
const (
	IntakeKindExcel   = "excel"
	IntakeKindImages  = "images"
	IntakeKindText    = "text"
	IntakeKindMetrics = "metrics"

	IntakeStatusParsing        = "parsing"
	IntakeStatusAwaitingConfim = "awaiting_confirm"
	IntakeStatusConfirmed      = "confirmed"
	IntakeStatusRejected       = "rejected"
	IntakeStatusFailed         = "failed"
)

// 拆解证据等级：compound 表示同时改了多项，结论不得绑定单一元素。
const (
	EvidenceLevelSingle   = "single"
	EvidenceLevelCompound = "compound"
)

const (
	// PlatformJD 本期仅支持京东搜索主图。
	PlatformJD = "jd"

	// MinDaysDefault 最短观察期。不按单日或短期峰值宣布胜负。
	MinDaysDefault = 14

	// AlphaBase 未校正的显著性阈值，实际判定用 Bonferroni 校正后的值。
	AlphaBase = 0.05

	// DefaultMdePt 功效预检的默认期望最小可检出提升（百分点）。
	DefaultMdePt = 3.0

	// PromptVersion 拆解与质检提示词版本，便于回溯结论是哪一版提示词产出的。
	PromptVersion = "promo-image-experiment-v1"
)
