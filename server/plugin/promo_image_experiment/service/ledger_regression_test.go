package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata/ledger.json 是合成台账，每组有 1、2、4 或 5 个挑战版本。
// 覆盖 4 个显著提升、8 个显著下降、12 个仅在校正前显著的案例以及不同样本量的对照。
type ledgerVariant struct {
	Role         string  `json:"role"`
	ImpressionUV float64 `json:"impressionUv"`
	ClickUV      float64 `json:"clickUv"`
}

type ledgerExperiment struct {
	Index    int             `json:"index"`
	Variants []ledgerVariant `json:"variants"`
}

func loadLedger(t *testing.T) []ledgerExperiment {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "ledger.json"))
	if err != nil {
		t.Fatalf("读取回归基准数据失败: %v", err)
	}
	var experiments []ledgerExperiment
	if err := json.Unmarshal(raw, &experiments); err != nil {
		t.Fatalf("解析回归基准数据失败: %v", err)
	}
	return experiments
}

func TestLedgerSyntheticShape(t *testing.T) {
	experiments := loadLedger(t)

	if len(experiments) != 128 {
		t.Fatalf("实验组数 = %d，want 128", len(experiments))
	}
	total := 0
	for _, experiment := range experiments {
		total += len(experiment.Variants)
	}
	if total != 512 {
		t.Fatalf("去重后的记录数 = %d，want 512", total)
	}
}

// 缺少守门数据时，显著提升也不能判胜。
func TestLedgerVerdictDistributionMatchesSyntheticCases(t *testing.T) {
	experiments := loadLedger(t)
	counts := map[string]int{}
	uncorrectedSignificant := 0

	for _, experiment := range experiments {
		var control *ledgerVariant
		challengers := make([]ledgerVariant, 0, len(experiment.Variants))
		for i := range experiment.Variants {
			variant := experiment.Variants[i]
			if variant.Role == "control" {
				control = &experiment.Variants[i]
				continue
			}
			if variant.ImpressionUV > 0 {
				challengers = append(challengers, variant)
			}
		}
		if control == nil || control.ImpressionUV <= 0 || len(challengers) == 0 {
			continue
		}

		// 结单是按实验做的决策，所以比较族就是这一轮的挑战者。
		alpha := BonferroniAlpha(0.05, len(challengers))
		for _, challenger := range challengers {
			comparison := CompareProportions(
				Proportion{Successes: challenger.ClickUV, Trials: challenger.ImpressionUV},
				Proportion{Successes: control.ClickUV, Trials: control.ImpressionUV},
			)
			outcome := DecideVerdict(VerdictInput{
				Comparison: comparison, Alpha: alpha,
				// 模拟导入缺少加购和成交字段的工作簿。
				Guardrail:   GuardrailMissing,
				UvPerArmMin: minFloat(challenger.ImpressionUV, control.ImpressionUV),
				RequiredUV:  985, // 基线 17% 时检出 +5pt 所需
				MinDaysMet:  true, MetricsFilled: true,
			})
			counts[outcome.Verdict]++
			if comparison.Valid && comparison.PValue < 0.05 && comparison.PValue >= alpha {
				uncorrectedSignificant++
			}
		}
	}

	// 守门指标全缺失，所以显著提升最高只能到 no_conclusion —— winner 必然为 0。
	// 这本身就是一条重要断言：没有守门数据就拿不到赢家。
	if counts[VerdictWinner] != 0 {
		t.Fatalf("守门指标缺失时不得产生 winner，实际 = %d", counts[VerdictWinner])
	}
	if counts[VerdictLoser] != 8 {
		t.Fatalf("loser = %d，want 8", counts[VerdictLoser])
	}
	if uncorrectedSignificant != 12 {
		t.Fatalf("未过多重比较校正的显著项 = %d，want 12", uncorrectedSignificant)
	}
}

// 补齐守门指标后，只有显著提升且通过校正的版本可以判胜。
func TestLedgerProducesExpectedWinnersWhenGuardrailPasses(t *testing.T) {
	experiments := loadLedger(t)
	winners := 0

	for _, experiment := range experiments {
		var control *ledgerVariant
		challengers := make([]ledgerVariant, 0, len(experiment.Variants))
		for i := range experiment.Variants {
			if experiment.Variants[i].Role == "control" {
				control = &experiment.Variants[i]
				continue
			}
			if experiment.Variants[i].ImpressionUV > 0 {
				challengers = append(challengers, experiment.Variants[i])
			}
		}
		if control == nil || control.ImpressionUV <= 0 || len(challengers) == 0 {
			continue
		}

		alpha := BonferroniAlpha(0.05, len(challengers))
		for _, challenger := range challengers {
			outcome := DecideVerdict(VerdictInput{
				Comparison: CompareProportions(
					Proportion{Successes: challenger.ClickUV, Trials: challenger.ImpressionUV},
					Proportion{Successes: control.ClickUV, Trials: control.ImpressionUV},
				),
				Alpha: alpha, Guardrail: GuardrailPass,
				UvPerArmMin: minFloat(challenger.ImpressionUV, control.ImpressionUV),
				RequiredUV:  985, MinDaysMet: true, MetricsFilled: true,
			})
			if outcome.Verdict == VerdictWinner {
				winners++
				if !strings.Contains(outcome.Reason, "校正") {
					t.Errorf("winner 的理由必须写明过了多重比较校正，实际: %s", outcome.Reason)
				}
			}
		}
	}

	if winners != 4 {
		t.Fatalf("winner = %d，want 4", winners)
	}
}
