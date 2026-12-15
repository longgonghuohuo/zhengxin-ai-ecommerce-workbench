package service

import "strings"

import "testing"

// 判定分支是把陪跑方法论的纪律写进代码的地方：
// 「AI 生成图只能记 pending」「不按单日峰值宣布胜负」「守门指标不得明显恶化」
// 「样本不足只记方向」「赢家必须过多重比较校正」。
// 每条纪律对应下面一个用例，任何一条被绕过都是回归。

func baseInput() VerdictInput {
	return VerdictInput{
		Comparison:    CompareProportions(Proportion{Successes: 535.25, Trials: 2000.5}, Proportion{Successes: 400, Trials: 2000}),
		Alpha:         BonferroniAlpha(0.05, 4),
		Guardrail:     GuardrailPass,
		UvPerArmMin:   2000,
		RequiredUV:    985,
		MinDaysMet:    true,
		DaysRemaining: 0,
		MetricsFilled: true,
	}
}

func TestDecideVerdictWinnerRequiresCorrectedSignificance(t *testing.T) {
	got := DecideVerdict(baseInput())
	if got.Verdict != VerdictWinner {
		t.Fatalf("verdict = %s (%s), want winner", got.Verdict, got.Reason)
	}
	if got.Reason == "" {
		t.Fatal("verdict must carry a human-readable reason")
	}
}

func TestDecideVerdictPendingBeforeMetricsFilled(t *testing.T) {
	in := baseInput()
	in.MetricsFilled = false
	got := DecideVerdict(in)
	if got.Verdict != VerdictPending {
		t.Fatalf("verdict = %s, want pending when no real metrics have been filled", got.Verdict)
	}
}

func TestDecideVerdictPendingBeforeMinDaysMet(t *testing.T) {
	in := baseInput()
	in.MinDaysMet = false
	in.DaysRemaining = 6
	got := DecideVerdict(in)
	if got.Verdict != VerdictPending {
		t.Fatalf("verdict = %s, want pending before the minimum observation window closes", got.Verdict)
	}
	if !strings.Contains(got.Reason, "6") {
		t.Fatalf("reason %q should tell the user how many days remain", got.Reason)
	}
}

func TestDecideVerdictNeverPromotesWinnerWhenGuardrailDegrades(t *testing.T) {
	in := baseInput()
	in.Guardrail = GuardrailFail
	got := DecideVerdict(in)
	if got.Verdict == VerdictWinner {
		t.Fatal("UCTR gain must not win while guardrail metrics degrade")
	}
	if got.Verdict != VerdictNoConclusion {
		t.Fatalf("verdict = %s, want no_conclusion", got.Verdict)
	}
}

func TestDecideVerdictCapsAtNoConclusionWhenGuardrailMissing(t *testing.T) {
	in := baseInput()
	in.Guardrail = GuardrailMissing
	got := DecideVerdict(in)
	if got.Verdict != VerdictNoConclusion {
		t.Fatalf("verdict = %s, want no_conclusion when guardrail metrics were never collected", got.Verdict)
	}
}

func TestDecideVerdictLoserOnSignificantDrop(t *testing.T) {
	in := baseInput()
	in.Comparison = CompareProportions(Proportion{Successes: 256.5, Trials: 2000.5}, Proportion{Successes: 400, Trials: 2000})
	in.Alpha = BonferroniAlpha(0.05, 2)
	in.UvPerArmMin = 2000
	got := DecideVerdict(in)
	if got.Verdict != VerdictLoser {
		t.Fatalf("verdict = %s (%s), want loser", got.Verdict, got.Reason)
	}
}

func TestDecideVerdictUncorrectedSignificanceIsNotAWinner(t *testing.T) {
	in := baseInput()
	// 单独比较时显著，多重比较校正后不显著。
	in.Comparison = CompareProportions(Proportion{Successes: 454, Trials: 2000}, Proportion{Successes: 400, Trials: 2000})
	in.UvPerArmMin = 2000
	got := DecideVerdict(in)
	if got.Verdict != VerdictNoConclusion {
		t.Fatalf("verdict = %s, want no_conclusion", got.Verdict)
	}
	if !strings.Contains(got.Reason, "校正") {
		t.Fatalf("reason %q should say it failed multiple-comparison correction", got.Reason)
	}
}

func TestDecideVerdictFlagsUnderpoweredExperiment(t *testing.T) {
	in := baseInput()
	// 模拟每组只有 200 次曝光的情况。
	in.Comparison = CompareProportions(Proportion{Successes: 41, Trials: 200}, Proportion{Successes: 40, Trials: 200})
	in.UvPerArmMin = 200
	in.RequiredUV = 985
	got := DecideVerdict(in)
	if got.Verdict != VerdictNoConclusion {
		t.Fatalf("verdict = %s, want no_conclusion", got.Verdict)
	}
	if !strings.Contains(got.Reason, "样本") {
		t.Fatalf("reason %q should say the sample was too small", got.Reason)
	}
}

func TestDecideVerdictInvalidWhenComparisonUnusable(t *testing.T) {
	in := baseInput()
	in.Comparison = CompareProportions(Proportion{Successes: 5, Trials: 0}, Proportion{Successes: 10, Trials: 100})
	got := DecideVerdict(in)
	if got.Verdict != VerdictInvalidTest {
		t.Fatalf("verdict = %s, want invalid_test", got.Verdict)
	}
}
