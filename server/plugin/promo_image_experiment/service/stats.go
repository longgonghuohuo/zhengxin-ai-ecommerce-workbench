package service

import (
	"fmt"
	"math"
)

// Proportion 是一次投放的分子分母：Successes = 点击 UV，Trials = 曝光 UV。
// 平台导出的实验组数据带小数（疑似指数换算），因此用 float64 而不是整数计数。
type Proportion struct {
	Successes float64
	Trials    float64
}

// Rate 返回 UCTR；调用前应先确认 Trials > 0。
func (p Proportion) Rate() float64 {
	if p.Trials <= 0 {
		return 0
	}
	return p.Successes / p.Trials
}

// ComparisonResult 是实验组对对照组的一次两比例比较。
// Valid 为 false 时 ZScore / PValue 无意义，Reason 说明为什么不可比。
type ComparisonResult struct {
	UctrTreatment float64
	UctrControl   float64
	LiftPt        float64 // 提升的百分点数，例如 +5.25 表示 5.25pt
	ZScore        float64
	PValue        float64
	Valid         bool
	Reason        string
}

// CompareProportions 做双尾两比例 z 检验。
//
// 注意：平台导出的点击 / 曝光带小数，严格来说 z 检验假设的是整数计数，
// 这里按连续近似处理，判定理由中会注明。
func CompareProportions(treatment, control Proportion) ComparisonResult {
	result := ComparisonResult{}

	if reason := validateProportion("实验组", treatment); reason != "" {
		result.Reason = reason
		return result
	}
	if reason := validateProportion("对照组", control); reason != "" {
		result.Reason = reason
		return result
	}

	result.UctrTreatment = treatment.Rate()
	result.UctrControl = control.Rate()
	result.LiftPt = (result.UctrTreatment - result.UctrControl) * 100

	pooled := (treatment.Successes + control.Successes) / (treatment.Trials + control.Trials)
	se := math.Sqrt(pooled * (1 - pooled) * (1/treatment.Trials + 1/control.Trials))
	if se <= 0 || math.IsNaN(se) || math.IsInf(se, 0) {
		result.Reason = "两组点击率完全相同或数据退化，标准误为零，无法做显著性检验"
		return result
	}

	result.ZScore = (result.UctrTreatment - result.UctrControl) / se
	result.PValue = twoSidedPValue(result.ZScore)
	result.Valid = true
	return result
}

func validateProportion(label string, p Proportion) string {
	switch {
	case p.Trials <= 0:
		return fmt.Sprintf("%s曝光 UV 必须大于 0，当前为 %g", label, p.Trials)
	case p.Successes < 0:
		return fmt.Sprintf("%s点击 UV 不能为负，当前为 %g", label, p.Successes)
	case p.Successes > p.Trials:
		return fmt.Sprintf("%s点击 UV(%g) 超过曝光 UV(%g)，数据口径有误", label, p.Successes, p.Trials)
	}
	return ""
}

// twoSidedPValue 由标准正态分布的互补误差函数得到双尾 p 值。
func twoSidedPValue(z float64) float64 {
	return math.Erfc(math.Abs(z) / math.Sqrt2)
}

// BonferroniAlpha 按本次纳入判定的比较次数做多重比较校正。
//
// 同一轮比较的版本越多，越需要控制假阳性率。
// comparisons 非法时退回未校正阈值，避免把所有结论卡死在无法判定。
func BonferroniAlpha(base float64, comparisons int) float64 {
	if comparisons <= 0 {
		return base
	}
	return base / float64(comparisons)
}
