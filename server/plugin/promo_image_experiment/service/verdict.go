package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/promo_image_experiment/model"
)

// 五态与守门指标取值的唯一定义在 model 包，这里只做别名，避免两处漂移。
// 只追加不删除：loser 与 no_conclusion 同样是资产，反例能挡住下一轮重复踩坑。
const (
	VerdictPending      = model.VerdictPending
	VerdictWinner       = model.VerdictWinner
	VerdictLoser        = model.VerdictLoser
	VerdictNoConclusion = model.VerdictNoConclusion
	VerdictInvalidTest  = model.VerdictInvalidTest

	GuardrailPass    = model.GuardrailPass
	GuardrailFail    = model.GuardrailFail
	GuardrailMissing = model.GuardrailMissing
)

// VerdictInput 汇集判定一个实验组所需的全部事实。
// 调用方负责把真实回填数据、功效门槛和观察期状态填好，本函数不查库。
type VerdictInput struct {
	Comparison    ComparisonResult
	Alpha         float64 // 已做多重比较校正的显著性阈值
	Guardrail     string
	UvPerArmMin   float64 // 实验组与对照组中较小一侧的曝光 UV
	RequiredUV    int     // 达到本轮期望提升所需的每组曝光 UV
	MinDaysMet    bool
	DaysRemaining int
	MetricsFilled bool
}

// VerdictOutput 是判定结论与给人看的中文理由。
type VerdictOutput struct {
	Verdict string
	Reason  string
}

// DecideVerdict 把陪跑方法论的纪律固化成判定顺序。
//
// 顺序本身就是纪律，不能重排：
//  1. 没有真实数据 → pending。AI 生成的候选图永远停在这里，拿不到 winner。
//  2. 没跑满最短观察期 → pending。不按单日峰值宣布胜负。
//  3. 数据不可比 → invalid_test。
//  4. 过了校正阈值：跌了记 loser；涨了但守门指标缺失或恶化，最高只到 no_conclusion。
//  5. 只过了未校正的 0.05 → no_conclusion，并说明差在多重比较校正。
//  6. 不显著且样本不足 → no_conclusion，并说明需要增加曝光。
func DecideVerdict(in VerdictInput) VerdictOutput {
	if !in.MetricsFilled {
		return VerdictOutput{VerdictPending, "尚未回填平台真实数据，生成的候选图不能作为胜负依据"}
	}
	if !in.MinDaysMet {
		return VerdictOutput{VerdictPending, fmt.Sprintf("还差 %d 天到最短观察期，不按单日或短期峰值宣布胜负", in.DaysRemaining)}
	}
	if !in.Comparison.Valid {
		return VerdictOutput{VerdictInvalidTest, "实验数据不可比：" + in.Comparison.Reason}
	}

	c := in.Comparison
	base := fmt.Sprintf("UCTR %.2f%% 对照 %.2f%%（%+.2fpt），p=%.6f，校正后阈值 %.2e",
		c.UctrTreatment*100, c.UctrControl*100, c.LiftPt, c.PValue, in.Alpha)

	if c.PValue < in.Alpha {
		switch {
		case c.LiftPt < 0:
			return VerdictOutput{VerdictLoser, base + "；显著低于对照组，保留为反例"}
		case c.LiftPt == 0:
			return VerdictOutput{VerdictNoConclusion, base + "；与对照组无差异"}
		case in.Guardrail == GuardrailMissing:
			return VerdictOutput{VerdictNoConclusion, base + "；点击率提升显著，但守门指标（加购 / 成交 / GMV）缺失，无法确认没有吸引错误人群"}
		case in.Guardrail == GuardrailFail:
			return VerdictOutput{VerdictNoConclusion, base + "；点击率提升显著，但守门指标明显恶化，不予采纳"}
		default:
			return VerdictOutput{VerdictWinner, base + "；已过多重比较校正且守门指标通过"}
		}
	}

	if c.PValue < 0.05 {
		return VerdictOutput{VerdictNoConclusion, base + "；仅在未校正口径下显著，未过多重比较校正，只能记为方向"}
	}

	if in.RequiredUV > 0 && in.UvPerArmMin < float64(in.RequiredUV) {
		return VerdictOutput{VerdictNoConclusion, fmt.Sprintf(
			"%s；差异不显著，且每组曝光 UV 仅 %.0f，低于检出本轮期望提升所需的 %d，样本不足需增加曝光或减少版本数",
			base, in.UvPerArmMin, in.RequiredUV)}
	}

	return VerdictOutput{VerdictNoConclusion, base + "；差异不显著"}
}
