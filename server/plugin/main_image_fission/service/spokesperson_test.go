package service

import "testing"

func TestSpokespersonAssetsMustBeCompleteDistinctAndPositive(t *testing.T) {
	three, four, zero, one := uint(3), uint(4), uint(0), uint(1)
	for _, tc := range []struct {
		portrait, signature *uint
		valid               bool
	}{
		{nil, nil, true}, {&three, &four, true}, {&three, nil, false}, {nil, &four, false},
		{&three, &three, false}, {&zero, &four, false}, {&one, &four, false},
	} {
		err := validateTaskAssets(1, 2, tc.portrait, tc.signature)
		if (err == nil) != tc.valid {
			t.Fatalf("portrait=%v signature=%v valid=%v err=%v", tc.portrait, tc.signature, tc.valid, err)
		}
	}
}
