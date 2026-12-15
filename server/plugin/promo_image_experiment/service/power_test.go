package service

import "testing"

// 功效反算是本插件拦截「注定白测」实验的依据。
// 以基线 17%、80% 功效和双尾 α=0.05 验证样本量公式。
func TestRequiredUVPerArmSyntheticBenchmarks(t *testing.T) {
	cases := []struct {
		mdePt float64
		want  int
	}{
		{2, 5792},
		{3, 2629},
		{5, 985},
		{8, 406},
	}

	for _, tc := range cases {
		got, err := RequiredUVPerArm(0.17, tc.mdePt)
		if err != nil {
			t.Fatalf("mde %.0fpt: unexpected error: %v", tc.mdePt, err)
		}
		if diff := got - tc.want; diff > 1 || diff < -1 {
			t.Fatalf("mde %.0fpt: required uv = %d, want %d (±1)", tc.mdePt, got, tc.want)
		}
	}
}

func TestRequiredUVPerArmRejectsBadInput(t *testing.T) {
	cases := []struct {
		name     string
		baseline float64
		mdePt    float64
	}{
		{"基线为零", 0, 3},
		{"基线为一", 1, 3},
		{"基线越界", 1.2, 3},
		{"提升为零", 0.17, 0},
		{"提升为负", 0.17, -2},
		{"提升后越界", 0.17, 90},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := RequiredUVPerArm(tc.baseline, tc.mdePt); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

// 反向：给定实际能拿到的曝光，算出这轮最小能检出多少提升。
// 这是前端常驻提示「本轮可检出的最小提升」的数据来源。
func TestDetectableLiftPtIsInverseOfRequiredUV(t *testing.T) {
	for _, mdePt := range []float64{2, 3, 5, 8} {
		uv, err := RequiredUVPerArm(0.17, mdePt)
		if err != nil {
			t.Fatalf("mde %.0fpt: %v", mdePt, err)
		}
		got, err := DetectableLiftPt(0.17, float64(uv))
		if err != nil {
			t.Fatalf("mde %.0fpt: %v", mdePt, err)
		}
		if diff := got - mdePt; diff > 0.05 || diff < -0.05 {
			t.Fatalf("uv %d: detectable lift = %.4fpt, want ≈%.0fpt", uv, got, mdePt)
		}
	}
}

// 小样本不足以检出 5pt 的差异。
func TestDetectableLiftPtOnTypicalUnderpoweredExperiment(t *testing.T) {
	got, err := DetectableLiftPt(0.17, 200)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got <= 5 {
		t.Fatalf("detectable lift at 200 uv = %.2fpt, expected worse than 5pt", got)
	}
}

func TestDetectableLiftPtRejectsBadInput(t *testing.T) {
	if _, err := DetectableLiftPt(0.17, 0); err == nil {
		t.Fatal("expected error for zero uv")
	}
	if _, err := DetectableLiftPt(0, 1000); err == nil {
		t.Fatal("expected error for zero baseline")
	}
}
