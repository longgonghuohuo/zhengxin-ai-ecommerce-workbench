package service

import (
	"errors"
	"fmt"
	"math"
)

const (
	// 双尾 α=0.05 与 80% 功效对应的标准正态分位数。
	zAlphaTwoSided = 1.959963984540054
	zPower80       = 0.8416212335729143
)

// RequiredUVPerArm 反算：要在基线 UCTR 上稳定检出 mdePt 个百分点的提升，
// 每个版本至少需要多少曝光 UV（双尾 α=0.05、80% 功效）。
//
// 用于提前判断预算内的曝光量能否检出目标差异。
func RequiredUVPerArm(baselineUctr, mdePt float64) (int, error) {
	if err := validatePowerInput(baselineUctr, mdePt); err != nil {
		return 0, err
	}

	p1 := baselineUctr
	p2 := baselineUctr + mdePt/100
	pooled := (p1 + p2) / 2

	numerator := zAlphaTwoSided*math.Sqrt(2*pooled*(1-pooled)) +
		zPower80*math.Sqrt(p1*(1-p1)+p2*(1-p2))
	n := (numerator * numerator) / ((p2 - p1) * (p2 - p1))
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, errors.New("样本量反算结果无效，请检查基线点击率与期望提升")
	}
	return int(math.Ceil(n)), nil
}

// DetectableLiftPt 是 RequiredUVPerArm 的反函数：给定每组实际能拿到的曝光 UV，
// 算出这一轮最小能检出多少个百分点的提升。
//
// 前端在实验列表常驻展示这个值，让「这轮能测出什么」在开测前就是明确的。
func DetectableLiftPt(baselineUctr, uvPerArm float64) (float64, error) {
	if baselineUctr <= 0 || baselineUctr >= 1 {
		return 0, fmt.Errorf("基线点击率必须在 0 到 1 之间，当前为 %g", baselineUctr)
	}
	if uvPerArm < 1 {
		return 0, fmt.Errorf("每组曝光 UV 必须至少为 1，当前为 %g", uvPerArm)
	}

	// 所需样本量随提升单调递减，二分即可。上界取到基线之上剩余的全部空间。
	low, high := 0.0001, (1-baselineUctr)*100-0.0001
	if high <= low {
		return 0, errors.New("基线点击率过高，没有可检验的提升空间")
	}
	if required, err := RequiredUVPerArm(baselineUctr, high); err == nil && float64(required) > uvPerArm {
		return high, nil
	}

	for i := 0; i < 200; i++ {
		mid := (low + high) / 2
		required, err := RequiredUVPerArm(baselineUctr, mid)
		if err != nil {
			return 0, err
		}
		if float64(required) > uvPerArm {
			low = mid
		} else {
			high = mid
		}
	}
	return high, nil
}

func validatePowerInput(baselineUctr, mdePt float64) error {
	if baselineUctr <= 0 || baselineUctr >= 1 {
		return fmt.Errorf("基线点击率必须在 0 到 1 之间，当前为 %g", baselineUctr)
	}
	if mdePt <= 0 {
		return fmt.Errorf("期望检出的提升必须大于 0 个百分点，当前为 %g", mdePt)
	}
	if baselineUctr+mdePt/100 >= 1 {
		return fmt.Errorf("基线 %g 加上提升 %gpt 已超过 100%%，无法计算样本量", baselineUctr, mdePt)
	}
	return nil
}
