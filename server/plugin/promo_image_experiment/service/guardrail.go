package service

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"

// guardrailDropTolerance 是守门指标允许的相对下滑幅度。
// 超过这个幅度就算「明显恶化」，即使点击率涨了也不判赢。
//
// 取 10% 的理由：搜索主图吸引到错误人群时，加购与成交的下滑通常远超这个量级；
// 而正常波动一般在个位数百分比。这是个业务阈值，不做成用户可调项，避免被绕过。
const guardrailDropTolerance = 0.10

// GuardrailMetrics 是一个版本的守门指标。三项全为 0 视为未采集。
type GuardrailMetrics struct {
	AddToCartRate  float64
	ConversionRate float64
	GMV            float64
}

func (g GuardrailMetrics) collected() bool {
	return g.AddToCartRate > 0 || g.ConversionRate > 0 || g.GMV > 0
}

// EvaluateGuardrail 判断实验组的守门指标相对对照组有没有明显恶化。
//
// 三种结果：
//   - missing：任一侧没采集到，无法确认「点击涨了但成交没跌」，最高只能判到 no_conclusion
//   - fail：任一项相对下滑超过容忍度
//   - pass：都在容忍范围内
//
// 只比较对照组有值的项：对照组该项为 0 时无从算相对变化，跳过而不是当成恶化。
func EvaluateGuardrail(treatment, control GuardrailMetrics) string {
	if !treatment.collected() || !control.collected() {
		return model.GuardrailMissing
	}

	pairs := [][2]float64{
		{treatment.AddToCartRate, control.AddToCartRate},
		{treatment.ConversionRate, control.ConversionRate},
		{treatment.GMV, control.GMV},
	}
	for _, pair := range pairs {
		treated, baseline := pair[0], pair[1]
		if baseline <= 0 {
			continue
		}
		if (baseline-treated)/baseline > guardrailDropTolerance {
			return model.GuardrailFail
		}
	}
	return model.GuardrailPass
}
