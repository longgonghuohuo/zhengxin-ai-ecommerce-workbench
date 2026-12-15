package service

import (
	"math"
	"testing"
)

// 合成样本覆盖校正后显著提升、仅校正前显著提升和显著下降。
func TestCompareProportionsSyntheticBenchmarks(t *testing.T) {
	cases := []struct {
		name       string
		treatment  Proportion
		control    Proportion
		wantZ      float64
		wantP      float64
		wantLiftPt float64
	}{
		{
			name:       "显著提升",
			treatment:  Proportion{Successes: 535.25, Trials: 2000.5},
			control:    Proportion{Successes: 400, Trials: 2000},
			wantZ:      5.048031989684504,
			wantP:      4.4638441603893274e-07,
			wantLiftPt: 6.755811047238192,
		},
		{
			name:       "校正前显著",
			treatment:  Proportion{Successes: 454, Trials: 2000},
			control:    Proportion{Successes: 400, Trials: 2000},
			wantZ:      2.0836053361543394,
			wantP:      0.03719608123141674,
			wantLiftPt: 2.6999999999999997,
		},
		{
			name:       "显著下降",
			treatment:  Proportion{Successes: 256.5, Trials: 2000.5},
			control:    Proportion{Successes: 400, Trials: 2000},
			wantZ:      -6.129242406156953,
			wantP:      8.829850839033894e-10,
			wantLiftPt: -7.178205448637842,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompareProportions(tc.treatment, tc.control)
			if !got.Valid {
				t.Fatalf("comparison should be valid, reason=%q", got.Reason)
			}
			assertClose(t, "z", got.ZScore, tc.wantZ, 1e-9)
			assertClose(t, "p", got.PValue, tc.wantP, 1e-12)
			assertClose(t, "liftPt", got.LiftPt, tc.wantLiftPt, 1e-9)
		})
	}
}

func TestCompareProportionsRejectsUnusableInput(t *testing.T) {
	cases := []struct {
		name      string
		treatment Proportion
		control   Proportion
	}{
		{"曝光为零", Proportion{Successes: 0, Trials: 0}, Proportion{Successes: 10, Trials: 100}},
		{"曝光为负", Proportion{Successes: 1, Trials: -5}, Proportion{Successes: 10, Trials: 100}},
		{"点击超过曝光", Proportion{Successes: 120, Trials: 100}, Proportion{Successes: 10, Trials: 100}},
		{"点击为负", Proportion{Successes: -1, Trials: 100}, Proportion{Successes: 10, Trials: 100}},
		{"两侧都无点击导致标准误为零", Proportion{Successes: 0, Trials: 100}, Proportion{Successes: 0, Trials: 100}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CompareProportions(tc.treatment, tc.control)
			if got.Valid {
				t.Fatalf("comparison should be invalid, got %+v", got)
			}
			if got.Reason == "" {
				t.Fatal("invalid comparison must carry a reason")
			}
		})
	}
}

func TestBonferroniAlpha(t *testing.T) {
	// 多次比较时按比较次数调整阈值。
	assertClose(t, "alpha", BonferroniAlpha(0.05, 128), 0.05/128, 1e-15)
	// 比较次数非法时退回未校正阈值，不能返回 0 把所有结论卡死。
	assertClose(t, "alpha", BonferroniAlpha(0.05, 0), 0.05, 1e-15)
	assertClose(t, "alpha", BonferroniAlpha(0.05, -3), 0.05, 1e-15)
}

func assertClose(t *testing.T, label string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s = %.17g, want %.17g (tol %g)", label, got, want, tol)
	}
}
